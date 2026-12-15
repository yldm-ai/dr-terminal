package state

import "testing"

func TestTerminalFont(t *testing.T) {
	cases := []struct{ en, zh, want string }{
		{"", "", ""},
		{"JetBrains Mono", "", `"JetBrains Mono"`},
		{"", "Microsoft YaHei", `monospace, "Microsoft YaHei"`},
		{"Cascadia Mono", "Sarasa Mono SC", `"Cascadia Mono", "Sarasa Mono SC"`},
	}
	for _, tc := range cases {
		st := Settings{FontFamily: tc.en, CJKFontFamily: tc.zh}
		if got := st.TerminalFont(); got != tc.want {
			t.Errorf("TerminalFont(%q, %q) = %q, want %q", tc.en, tc.zh, got, tc.want)
		}
	}
}

func TestFontAndCursorSettingsPersist(t *testing.T) {
	st := DefaultSettings()
	st.FontFamily = "Cascadia Mono"
	st.CJKFontFamily = "Microsoft YaHei"
	st.Cursor.VfxMode = "pixiedust"
	st.Cursor.Animation = false
	st.Cursor.SmoothBlink = true
	st.Cursor.ParticleDensity = 2.5

	got, _ := ApplyPersisted(st.ToPersisted(DefaultSidebarWidth))
	if got.FontFamily != "Cascadia Mono" || got.CJKFontFamily != "Microsoft YaHei" {
		t.Fatalf("fonts = %q, %q", got.FontFamily, got.CJKFontFamily)
	}
	if got.Cursor != st.Cursor {
		t.Fatalf("cursor = %+v, want %+v", got.Cursor, st.Cursor)
	}

	// Settings saved before the cursor options existed get the defaults.
	old, _ := ApplyPersisted(PersistedSettings{FontFamily: "Consolas"})
	if old.Cursor != DefaultCursorFX() || old.CJKFontFamily != "" {
		t.Fatalf("old settings cursor = %+v, cjk = %q", old.Cursor, old.CJKFontFamily)
	}

	// Out-of-range values are clamped and unknown effects turned off.
	bad := st
	bad.Cursor.VfxMode = "fireworks"
	bad.Cursor.VfxOpacity = 9000
	bad.Cursor.TrailSize = -3
	clamped, _ := ApplyPersisted(bad.ToPersisted(DefaultSidebarWidth))
	if clamped.Cursor.VfxMode != "" || clamped.Cursor.VfxOpacity != 255 || clamped.Cursor.TrailSize != 0 {
		t.Fatalf("clamped cursor = %+v", clamped.Cursor)
	}
}

func TestLuaFontAndCursorSettings(t *testing.T) {
	st := DefaultSettings()
	st.ApplyLuaSettings(map[string]any{
		"font_family":                 "JetBrains Mono",
		"cjk_font":                    "Sarasa Mono SC",
		"cursor_animation":            false,
		"cursor_vfx_mode":             "torpedo",
		"cursor_animation_length":     0.3,
		"cursor_vfx_particle_density": 3,
	})
	if st.FontFamily != "JetBrains Mono" || st.CJKFontFamily != "Sarasa Mono SC" {
		t.Fatalf("fonts = %q, %q", st.FontFamily, st.CJKFontFamily)
	}
	c := st.Cursor
	if c.Animation || c.VfxMode != "torpedo" || c.AnimationLength != 0.3 || c.ParticleDensity != 3 {
		t.Fatalf("cursor = %+v", c)
	}
}

package settings

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/fonts"
	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/state"
)

// fontPickerRow is a font setting: a text field taking any family name, and a
// menu of the recommended installed fonts, the monospaced ones when mono,
// and every installed font. The families are DirectWrite's, one per family
// whatever its weights, so a Nerd Font is "CaskaydiaCove Nerd Font".
func fontPickerRow(cx *core.Scope, store *state.Store, label, testID, emptyLabel string,
	get func() string, set func(string), recommended []string, mono bool) core.Node {
	fonts.Preload()
	buf := core.NewSignal(cx, core.Untracked(cx, get))
	cx.Effect(func() { buf.Set(get()) })
	commit := func() {
		v := strings.TrimSpace(buf.Get())
		// An installed family typed in another case is spelled as installed.
		if name, ok := fonts.Lookup(v); ok {
			v = name
		}
		if v != core.Untracked(cx, get) {
			set(v)
		} else {
			buf.Set(v)
		}
	}

	openMenu := func(pos core.Point) {
		if !desktop.IsAvailable(cx) {
			return
		}
		tr := store.Strings()
		cur := core.Untracked(cx, get)
		pick := func(name string) desktop.MenuItem {
			return desktop.MenuItem{Label: name, Checked: strings.EqualFold(cur, name), OnSelect: func() { set(name) }}
		}
		var items []desktop.MenuItem
		submenu := func(title string, names []string) {
			if len(names) == 0 {
				return
			}
			sub := make([]desktop.MenuItem, len(names))
			for i, name := range names {
				sub[i] = pick(name)
			}
			items = append(items, desktop.MenuItem{Label: title, Items: sub})
		}
		items = []desktop.MenuItem{
			{Label: emptyLabel, Checked: cur == "", OnSelect: func() { set("") }},
			{Separator: true},
		}
		if rec := fonts.Available(recommended); len(rec) > 0 {
			items = append(items, desktop.MenuItem{Label: tr.FontRecommended, Disabled: true})
			for _, name := range rec {
				items = append(items, pick(name))
			}
			items = append(items, desktop.MenuItem{Separator: true})
		}
		if mono {
			submenu(tr.FontMonospaced, fonts.Monospaced())
		}
		submenu(tr.FontAllInstalled, fonts.Installed())
		desktop.PopupMenu(cx, items, pos, nil)
	}

	missing := func() string {
		name := strings.TrimSpace(get())
		if name == "" {
			return ""
		}
		if len(fonts.Families()) == 0 { // the list is unknown
			return ""
		}
		if _, ok := fonts.Lookup(name); ok {
			return ""
		}
		return fmt.Sprintf(store.Strings().FontNotInstalled, name)
	}

	row := settingRow(store, label, core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
		Children: []core.Node{
			core.Input{
				TestID:      testID,
				Placeholder: emptyLabel,
				Value:       buf.Get,
				OnChange:    buf.Set,
				OnSubmit:    func(string) { commit() },
				OnBlur:      commit,
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Width:            core.Pt(190),
						Height:           core.Pt(26),
						Padding:          core.Symmetric(0, 8),
						FontSize:         12,
						CornerRadius:     6,
						Background:       p.InputBG,
						BorderWidth:      1,
						BorderColor:      p.Hairline,
						Color:            p.Text,
						PlaceholderColor: p.TextFaint,
					}
				},
			},
			core.View{
				TestID: testID + "-menu",
				Label:  label,
				OnPress: func(ev core.PressEvent) {
					openMenu(ev.PagePosition)
				},
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Width:          core.Pt(26),
						Height:         core.Pt(26),
						CornerRadius:   6,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Background:     p.InputBG,
						BorderWidth:    1,
						BorderColor:    p.Hairline,
						Cursor:         core.CursorPointer,
						Hover:          &core.Style{Background: p.HoverBG},
					}
				},
				Children: []core.Node{
					core.Icon{SVGFunc: lucide.ChevronDown, Style: core.Style{Width: core.Pt(13), Height: core.Pt(13)}, StyleFunc: func() core.Style { return core.Style{Color: store.Palette().TextMuted} }},
				},
			},
		},
	})
	return core.View{
		Style: core.Style{Gap: 4},
		Children: []core.Node{
			row,
			core.Show{
				When: func() bool { return missing() != "" },
				Then: func(*core.Scope) core.Node {
					return core.View{
						TestID: testID + "-missing",
						Style:  core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd},
						Children: []core.Node{
							core.Text{ContentFunc: missing, Style: core.Style{FontSize: 11, FontWeight: ui.Medium}, StyleFunc: func() core.Style { return core.Style{Color: store.Palette().StatusError} }},
						},
					}
				},
			},
		},
	}
}

// fontPreview shows mixed English and Chinese text in the terminal's font.
func fontPreview(store *state.Store) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Padding:      core.Symmetric(10, 12),
				CornerRadius: 8,
				Background:   p.TermBG,
				BorderWidth:  1,
				BorderColor:  p.Hairline,
				Gap:          4,
			}
		},
		Children: []core.Node{
			core.Text{
				Content: "The quick brown fox 0O1lI {}[]() => !=",
				StyleFunc: func() core.Style {
					st := store.Settings.Get()
					return core.Style{FontFamily: st.TerminalFont(), FontSize: core.Points(st.FontSize), Color: store.Palette().Text}
				},
			},
			core.Text{
				Content: "敏捷的棕色狐狸 ls -la ~/项目 # 中英混排",
				StyleFunc: func() core.Style {
					st := store.Settings.Get()
					return core.Style{FontFamily: st.TerminalFont(), FontSize: core.Points(st.FontSize), Color: store.Palette().Text}
				},
			},
		},
	}
}

func (v View) renderCursor(cx *core.Scope) core.Node {
	store := v.Store
	tr := store.Strings()
	cur := func() state.CursorFX { return store.Settings.Get().Cursor }
	update := func(fn func(c *state.CursorFX)) {
		store.UpdateSettings(func(st *state.Settings) {
			fn(&st.Cursor)
			st.Cursor = st.Cursor.Clamped()
		})
	}
	vfxLabels := map[string]string{
		"": tr.VfxNone, "railgun": tr.VfxRailgun, "torpedo": tr.VfxTorpedo, "pixiedust": tr.VfxPixieDust,
		"sonicboom": tr.VfxSonicBoom, "ripple": tr.VfxRipple, "wireframe": tr.VfxWireframe,
	}

	vfxMenu := func(pos core.Point) {
		if !desktop.IsAvailable(cx) {
			return
		}
		mode := core.Untracked(cx, cur).VfxMode
		var items []desktop.MenuItem
		for _, m := range state.CursorVfxModes {
			m := m
			items = append(items, desktop.MenuItem{Label: vfxLabels[m], Checked: mode == m, OnSelect: func() {
				update(func(c *state.CursorFX) { c.VfxMode = m })
			}})
		}
		desktop.PopupMenu(cx, items, pos, nil)
	}

	return core.View{
		Style: core.Style{Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   tr.CursorFXHint,
				Style:     core.Style{FontSize: 11.5},
				StyleFunc: func() core.Style { return core.Style{Color: store.Palette().TextMuted} },
			},
			toggleRow(store, tr.CursorAnimation, "setting-cursor-animation",
				func() bool { return cur().Animation },
				func(on bool) { update(func(c *state.CursorFX) { c.Animation = on }) }),
			stepperRow(store, tr.CursorAnimationLength,
				func() string { return fmt.Sprintf("%.0f ms", cur().AnimationLength*1000) },
				func() { update(func(c *state.CursorFX) { c.AnimationLength -= 0.01 }) },
				func() { update(func(c *state.CursorFX) { c.AnimationLength += 0.01 }) }),
			stepperRow(store, tr.CursorTrailSize,
				func() string { return fmt.Sprintf("%.1f", cur().TrailSize) },
				func() { update(func(c *state.CursorFX) { c.TrailSize -= 0.1 }) },
				func() { update(func(c *state.CursorFX) { c.TrailSize += 0.1 }) }),
			toggleRow(store, tr.CursorSmoothBlink, "setting-cursor-smooth-blink",
				func() bool { return cur().SmoothBlink },
				func(on bool) { update(func(c *state.CursorFX) { c.SmoothBlink = on }) }),
			settingRow(store, tr.CursorVfxMode, core.View{
				TestID:  "setting-cursor-vfx",
				OnPress: func(ev core.PressEvent) { vfxMenu(ev.PagePosition) },
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          6,
						Padding:      core.Symmetric(4, 10),
						CornerRadius: 6,
						Background:   p.InputBG,
						BorderWidth:  1,
						BorderColor:  p.Hairline,
						Cursor:       core.CursorPointer,
						Hover:        &core.Style{Background: p.HoverBG},
					}
				},
				Children: []core.Node{
					core.Text{ContentFunc: func() string { return vfxLabels[cur().VfxMode] }, Style: core.Style{FontSize: 11.5, FontWeight: ui.Medium}, StyleFunc: func() core.Style { return core.Style{Color: store.Palette().Text} }},
					core.Icon{SVGFunc: lucide.ChevronDown, Style: core.Style{Width: core.Pt(12), Height: core.Pt(12)}, StyleFunc: func() core.Style { return core.Style{Color: store.Palette().TextMuted} }},
				},
			}),
			stepperRow(store, tr.CursorVfxOpacity,
				func() string { return fmt.Sprintf("%.0f%%", cur().VfxOpacity/255*100) },
				func() { update(func(c *state.CursorFX) { c.VfxOpacity -= 25.5 }) },
				func() { update(func(c *state.CursorFX) { c.VfxOpacity += 25.5 }) }),
			stepperRow(store, tr.ParticleLifetime,
				func() string { return fmt.Sprintf("%.1f s", cur().ParticleLifetime) },
				func() { update(func(c *state.CursorFX) { c.ParticleLifetime -= 0.1 }) },
				func() { update(func(c *state.CursorFX) { c.ParticleLifetime += 0.1 }) }),
			stepperRow(store, tr.ParticleDensity,
				func() string { return fmt.Sprintf("%.1f", cur().ParticleDensity) },
				func() { update(func(c *state.CursorFX) { c.ParticleDensity -= 0.1 }) },
				func() { update(func(c *state.CursorFX) { c.ParticleDensity += 0.1 }) }),
			stepperRow(store, tr.ParticleSpeed,
				func() string { return fmt.Sprintf("%.0f", cur().ParticleSpeed) },
				func() { update(func(c *state.CursorFX) { c.ParticleSpeed -= 1 }) },
				func() { update(func(c *state.CursorFX) { c.ParticleSpeed += 1 }) }),
			core.View{
				Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd},
				Children: []core.Node{
					ui.Button{
						TestID:  "setting-cursor-reset",
						Text:    tr.ResetDefaults,
						Variant: ui.ButtonSecondary,
						Icon:    lucide.RotateCcw,
						OnPress: func() { update(func(c *state.CursorFX) { *c = state.DefaultCursorFX() }) },
					},
				},
			},
		},
	}
}

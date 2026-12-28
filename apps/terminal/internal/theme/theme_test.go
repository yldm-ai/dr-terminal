package theme

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestResolveTerminalThemeCache(t *testing.T) {
	a := ResolveTerminalTheme("GitHub Dark Default", true)
	b := ResolveTerminalTheme("GitHub Dark Default", true)
	if a == nil || b == nil {
		t.Fatal("expected non-nil resolved terminal theme")
	}
	if a != b {
		t.Fatalf("expected cached *terminal.Theme pointer reuse, got %p != %p", a, b)
	}
	if len(GhosttyThemes()) == 0 {
		t.Fatal("expected non-empty GhosttyThemes catalog")
	}
}

// A color of the theme is a token, not channels: changing its alpha must keep the token.
func TestWithAlpha(t *testing.T) {
	if got, want := WithAlpha(core.RGB(0x3b82f6), 0.5), core.RGBA(0x3b82f6, 0.5); got != want {
		t.Errorf("WithAlpha of a literal = %#x, want %#x", uint64(got), uint64(want))
	}
	if got := WithAlpha(core.ColorAccent, 0.5); !got.IsDeferred() || got == core.ColorAccent {
		t.Errorf("WithAlpha of a theme color = %#x, want a translucent theme color", uint64(got))
	}
}

func BenchmarkResolveTerminalThemeCached(b *testing.B) {
	_ = ResolveTerminalTheme("GitHub Dark Default", true)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ResolveTerminalTheme("GitHub Dark Default", true)
	}
}

func BenchmarkComputePalette(b *testing.B) {
	_ = ResolveTerminalTheme("GitHub Dark Default", true)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Compute(nil, true, "GitHub Dark Default", true)
	}
}

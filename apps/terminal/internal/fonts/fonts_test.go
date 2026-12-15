package fonts

import (
	"slices"
	"strings"
	"testing"
)

func TestInstalledFamiliesAreWholeFamilies(t *testing.T) {
	list := Installed()
	if len(list) == 0 {
		t.Skip("no DirectWrite")
	}
	seen := map[string]bool{}
	for _, f := range list {
		if seen[strings.ToLower(f)] {
			t.Fatalf("duplicate family %q", f)
		}
		seen[strings.ToLower(f)] = true
	}
	if !slices.IsSortedFunc(list, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }) {
		t.Fatal("families are not sorted")
	}
	// Weights are no families of their own, and symbol fonts are left out.
	for _, bad := range []string{"Segoe UI Semibold", "Segoe UI Light", "Consolas Bold", "Wingdings"} {
		if seen[strings.ToLower(bad)] {
			t.Errorf("%q is listed as a family", bad)
		}
	}
	if name, ok := Lookup("consolas"); !ok || name != "Consolas" {
		t.Fatalf("Lookup(consolas) = %q, %v", name, ok)
	}
	if !slices.Contains(Monospaced(), "Consolas") {
		t.Error("Consolas is not listed as monospaced")
	}
	if slices.Contains(Monospaced(), "Segoe UI") {
		t.Error("Segoe UI is listed as monospaced")
	}
	if got := Available([]string{"Consolas", "No Such Font 123"}); !slices.Equal(got, []string{"Consolas"}) {
		t.Fatalf("Available = %q", got)
	}
	// Fonts installed for the current user only are listed by family.
	if _, ok := Lookup("CaskaydiaCove Nerd Font"); ok {
		for _, f := range list {
			if strings.HasPrefix(f, "CaskaydiaCoveNerdFont") {
				t.Errorf("file name %q is listed as a family", f)
			}
		}
	}
}

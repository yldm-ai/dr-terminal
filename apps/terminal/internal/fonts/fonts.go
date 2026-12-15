// Package fonts lists the font families installed on the system, for the
// Settings' English and Chinese terminal font pickers.
//
// The families are DirectWrite's, the names the terminal's text is looked up
// by: each family once, whatever weights and styles it has, and fonts
// installed for the current user only, such as Nerd Fonts, among them.
package fonts

import (
	"slices"
	"strings"
	"sync"
)

// RecommendedLatin are monospaced fonts suited to the terminal's English text, in preference order.
var RecommendedLatin = []string{
	"Cascadia Mono", "Cascadia Code", "CaskaydiaCove Nerd Font", "CaskaydiaMono Nerd Font", "JetBrains Mono",
	"JetBrainsMono Nerd Font", "Fira Code", "FiraCode Nerd Font", "Consolas", "Source Code Pro", "Hack",
	"Hack Nerd Font", "Iosevka", "Maple Mono", "Maple Mono NF", "Sarasa Mono SC", "Lucida Console", "Courier New",
}

// RecommendedCJK are fonts suited to the terminal's Chinese text, in preference order.
var RecommendedCJK = []string{
	"Sarasa Mono SC", "Maple Mono NF CN", "LXGW WenKai Mono", "Noto Sans Mono CJK SC", "Source Han Sans SC",
	"Noto Sans SC", "Microsoft YaHei", "Microsoft YaHei UI", "DengXian", "SimHei", "SimSun", "NSimSun", "KaiTi", "FangSong",
}

// Family is an installed font family.
type Family struct {
	Name string
	// Mono reports a monospaced family, one suited to the terminal's English text.
	Mono bool
}

var (
	once     sync.Once
	families []Family
)

// Families returns the installed font families, sorted by name, read once.
func Families() []Family {
	once.Do(func() {
		seen := map[string]bool{}
		for _, f := range systemFamilies() {
			key := strings.ToLower(f.Name)
			if f.Name == "" || seen[key] {
				continue
			}
			seen[key] = true
			families = append(families, f)
		}
		slices.SortFunc(families, func(a, b Family) int {
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
	})
	return families
}

// Preload reads the installed families in the background, so a menu that lists them opens at once.
func Preload() { go Families() }

// Installed returns the names of the installed font families, sorted.
func Installed() []string {
	fams := Families()
	out := make([]string, len(fams))
	for i, f := range fams {
		out[i] = f.Name
	}
	return out
}

// Monospaced returns the names of the installed monospaced families, sorted.
func Monospaced() []string {
	var out []string
	for _, f := range Families() {
		if f.Mono {
			out = append(out, f.Name)
		}
	}
	return out
}

// Lookup returns the installed family named name, ignoring case, spelled as installed.
func Lookup(name string) (string, bool) {
	name = strings.TrimSpace(name)
	for _, f := range Families() {
		if strings.EqualFold(f.Name, name) {
			return f.Name, true
		}
	}
	return "", false
}

// Available returns the names of list that are installed, in list's order.
func Available(list []string) []string {
	var out []string
	for _, f := range list {
		if name, ok := Lookup(f); ok {
			out = append(out, name)
		}
	}
	return out
}

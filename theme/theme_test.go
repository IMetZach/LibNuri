// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestDefaultIsTokyoNight(t *testing.T) {
	if Default != "tokyo-night" {
		t.Fatalf("Default = %q", Default)
	}
	n := TokyoNight()
	if n.Name != Default {
		t.Fatalf("name %q", n.Name)
	}
	want := map[string][2]daifuku.Color{
		"background": {n.Background, rgb(0x1a, 0x1b, 0x26)},
		"foreground": {n.Foreground, rgb(0xa9, 0xb1, 0xd6)},
		"border":     {n.Border, rgb(0x3d, 0x59, 0xa1)},
		"red":        {n.Red, rgb(0xf7, 0x76, 0x8e)},
		"blue":       {n.Blue, rgb(0x7a, 0xa2, 0xf7)},
	}
	for key, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %#v, want %#v", key, pair[0], pair[1])
		}
	}
}

func TestStormAndLightTokens(t *testing.T) {
	storm, ok := Builtin("tokyo-night-storm")
	if !ok {
		t.Fatal("storm is built in")
	}
	night := TokyoNight()
	if storm.Background != rgb(0x24, 0x28, 0x3b) {
		t.Fatalf("storm background %#v", storm.Background)
	}
	if storm.Red != night.Red || storm.Blue != night.Blue {
		t.Fatalf("storm accents drifted: red %#v blue %#v", storm.Red, storm.Blue)
	}

	light, ok := Builtin("tokyo-night-light")
	if !ok {
		t.Fatal("light is built in")
	}
	if light.Background != rgb(0xe6, 0xe7, 0xed) {
		t.Fatalf("light background %#v", light.Background)
	}
	if light.Foreground != rgb(0x34, 0x3b, 0x58) {
		t.Fatalf("light foreground %#v", light.Foreground)
	}
	if light.Red != rgb(0x8c, 0x43, 0x51) {
		t.Fatalf("light red %#v", light.Red)
	}
	if light.Blue != rgb(0x29, 0x59, 0xaa) {
		t.Fatalf("light blue %#v", light.Blue)
	}
	if light.Muted != rgb(0x6c, 0x6e, 0x75) {
		t.Fatalf("light muted %#v", light.Muted)
	}
}

func TestCanonicalPalettes(t *testing.T) {
	night := canonicalNight()
	storm := canonicalNight()
	storm.Background = rgb(0x24, 0x28, 0x3b)
	cases := []struct {
		name string
		want palette
	}{
		{"tokyo-night", night},
		{"tokyo-night-storm", storm},
		{"tokyo-night-light", canonicalLight()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Builtin(tc.name)
			if !ok {
				t.Fatalf("missing built-in %s", tc.name)
			}
			if got.Name != tc.name {
				t.Errorf("name %q", got.Name)
			}
			assertPalette(t, got, tc.want)
			assertRGB(t, got)
		})
	}
}

func TestStylesNormalMatchesTokens(t *testing.T) {
	for _, name := range []string{Default, "tokyo-night-storm", "tokyo-night-light"} {
		th, ok := Builtin(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		st := th.Styles()
		if st.Normal.FG != th.Foreground || st.Normal.BG != th.Background {
			t.Errorf("%s Normal fg %#v bg %#v", name, st.Normal.FG, st.Normal.BG)
		}
		if st.Bright.Attr&daifuku.Bold == 0 {
			t.Errorf("%s Bright is not bold", name)
		}
		if st.PaletteSelected != st.Selected {
			t.Errorf("%s PaletteSelected differs from Selected", name)
		}
	}

	night := TokyoNight().Styles()
	if night.Selected.FG != rgb(0xc0, 0xca, 0xf5) || night.Selected.BG != rgb(0x28, 0x34, 0x4a) {
		t.Errorf("night Selected fg %#v bg %#v", night.Selected.FG, night.Selected.BG)
	}
	light, _ := Builtin("tokyo-night-light")
	ls := light.Styles()
	if ls.Selected.FG != light.Foreground || ls.Selected.BG != light.Blue {
		t.Errorf("light Selected fg %#v bg %#v", ls.Selected.FG, ls.Selected.BG)
	}
	if night.Border.FG != TokyoNight().Border || night.Border.BG != (daifuku.Color{}) {
		t.Errorf("Border should set foreground only: %#v", night.Border)
	}
}

func TestLoadDefaultWithoutFiles(t *testing.T) {
	for _, name := range []string{"", Default} {
		got, err := Load(name, []string{t.TempDir(), ""})
		if err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		if got != TokyoNight() {
			t.Fatalf("%q: %+v", name, got)
		}
	}
	got, ok := Builtin("")
	if !ok || got != TokyoNight() {
		t.Fatal("empty name is the default built-in")
	}
}

func TestLoadFileOverridesAndKeepsMissingColors(t *testing.T) {
	user, shared := t.TempDir(), t.TempDir()
	write(t, shared, "dusk.toml", "name = \"dusk-shared\"\n[colors]\ncyan = \"#000001\"\n")
	write(t, user, "dusk.toml", "name = \"dusk\"\n[colors]\ncyan = \"#123456\"\n")
	got, err := Load("dusk", []string{user, shared})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "dusk" || got.Cyan != rgb(0x12, 0x34, 0x56) {
		t.Fatalf("first directory wins: %+v", got)
	}
	if got.Background != TokyoNight().Background {
		t.Fatalf("missing color keeps tokyo-night: %#v", got.Background)
	}
}

func TestLoadFileReplacesBuiltin(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, Default+".toml", "[colors]\naccent = \"#ABCDEF\"\n")
	got, err := Load(Default, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if got.Accent != rgb(0xab, 0xcd, 0xef) || got.Name != Default {
		t.Fatalf("%+v", got)
	}
	if got.Background != TokyoNight().Background {
		t.Fatalf("omitted background: %#v", got.Background)
	}
}

func TestStormFileKeepsStormBase(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "tokyo-night-storm.toml", "[colors]\nbackground = \"#24283b\"\n")
	got, err := Load("tokyo-night-storm", []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	storm, _ := Builtin("tokyo-night-storm")
	if got.Background != storm.Background {
		t.Fatalf("background %#v", got.Background)
	}
	if got.Red != storm.Red || got.Blue != storm.Blue || got.Accent != storm.Accent {
		t.Fatalf("storm file reset accents: %+v", got)
	}

	write(t, dir, "tokyo-night-storm.toml", "[colors]\nred = \"#f7768e\"\n")
	got, err = Load("tokyo-night-storm", []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if got.Background != storm.Background {
		t.Fatalf("omitted storm background fell back to night: %#v", got.Background)
	}
}

func TestLoadUnknownFallsBack(t *testing.T) {
	got, err := Load("missing", []string{t.TempDir()})
	if err == nil {
		t.Fatal("want an error that names the theme")
	}
	if !strings.Contains(err.Error(), "missing") {
		t.Fatalf("error %q does not name the theme", err)
	}
	if got != TokyoNight() {
		t.Fatalf("fallback: %+v", got)
	}
	if _, ok := Builtin("monokai-neon"); ok {
		t.Fatal("monokai-neon is not embedded")
	}
}

func TestLoadBadFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "broken.toml", "[colors\n")
	if _, err := Load("broken", []string{dir}); err == nil {
		t.Fatal("want a parse error")
	}
}

func TestLoadBadHex(t *testing.T) {
	dir := t.TempDir()
	for _, hex := range []string{"1a1b26", "#1a1b2", "#1a1b26ff", "#gg0000", "blue"} {
		write(t, dir, "dusk.toml", "[colors]\nbackground = \""+hex+"\"\n")
		if _, err := Load("dusk", []string{dir}); err == nil {
			t.Fatalf("hex %q: want an error", hex)
		}
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func rgb(r, g, b uint8) daifuku.Color { return daifuku.RGB(r, g, b) }

type palette struct {
	Background, Foreground, Bright, Secondary daifuku.Color
	Muted, MutedStrong, Bar, BarDeep          daifuku.Color
	Selection, Border                         daifuku.Color
	Red, Orange, Yellow, Neutral, Green, Teal daifuku.Color
	CyanBright, Cyan, BlueBright, Blue        daifuku.Color
	Purple                                    daifuku.Color
	StatusBG, StatusFG                        daifuku.Color
	RosterActive, RosterAway, RosterOffline   daifuku.Color
	Accent, PaletteBG, PaletteSelected        daifuku.Color
	PaletteSelectedFG                         daifuku.Color
}

func canonicalNight() palette {
	return palette{
		Background:        rgb(0x1a, 0x1b, 0x26),
		Foreground:        rgb(0xa9, 0xb1, 0xd6),
		Bright:            rgb(0xc0, 0xca, 0xf5),
		Secondary:         rgb(0x9a, 0xa5, 0xce),
		Muted:             rgb(0x56, 0x5f, 0x89),
		MutedStrong:       rgb(0x41, 0x48, 0x68),
		Bar:               rgb(0x16, 0x16, 0x1e),
		BarDeep:           rgb(0x10, 0x10, 0x14),
		Selection:         rgb(0x28, 0x34, 0x4a),
		Border:            rgb(0x3d, 0x59, 0xa1),
		Red:               rgb(0xf7, 0x76, 0x8e),
		Orange:            rgb(0xff, 0x9e, 0x64),
		Yellow:            rgb(0xe0, 0xaf, 0x68),
		Neutral:           rgb(0xcf, 0xc9, 0xc2),
		Green:             rgb(0x9e, 0xce, 0x6a),
		Teal:              rgb(0x73, 0xda, 0xca),
		CyanBright:        rgb(0xb4, 0xf9, 0xf8),
		Cyan:              rgb(0x2a, 0xc3, 0xde),
		BlueBright:        rgb(0x7d, 0xcf, 0xff),
		Blue:              rgb(0x7a, 0xa2, 0xf7),
		Purple:            rgb(0xbb, 0x9a, 0xf7),
		StatusBG:          rgb(0x16, 0x16, 0x1e),
		StatusFG:          rgb(0xa9, 0xb1, 0xd6),
		RosterActive:      rgb(0x9e, 0xce, 0x6a),
		RosterAway:        rgb(0xff, 0x9e, 0x64),
		RosterOffline:     rgb(0x56, 0x5f, 0x89),
		Accent:            rgb(0x7a, 0xa2, 0xf7),
		PaletteBG:         rgb(0x10, 0x10, 0x14),
		PaletteSelected:   rgb(0x28, 0x34, 0x4a),
		PaletteSelectedFG: rgb(0xc0, 0xca, 0xf5),
	}
}

func canonicalLight() palette {
	bg := rgb(0xe6, 0xe7, 0xed)
	fg := rgb(0x34, 0x3b, 0x58)
	secondary := rgb(0x40, 0x43, 0x4f)
	muted := rgb(0x6c, 0x6e, 0x75)
	blue := rgb(0x29, 0x59, 0xaa)
	cyan := rgb(0x00, 0x6c, 0x86)
	return palette{
		Background:        bg,
		Foreground:        fg,
		Bright:            secondary,
		Secondary:         secondary,
		Muted:             muted,
		MutedStrong:       muted,
		Bar:               bg,
		BarDeep:           bg,
		Selection:         fg,
		Border:            blue,
		Red:               rgb(0x8c, 0x43, 0x51),
		Orange:            rgb(0x96, 0x50, 0x27),
		Yellow:            rgb(0x8f, 0x5e, 0x15),
		Neutral:           rgb(0x63, 0x4f, 0x30),
		Green:             rgb(0x38, 0x5f, 0x0d),
		Teal:              rgb(0x33, 0x63, 0x5c),
		CyanBright:        cyan,
		Cyan:              cyan,
		BlueBright:        rgb(0x0f, 0x4b, 0x6e),
		Blue:              blue,
		Purple:            rgb(0x5a, 0x3e, 0x8e),
		StatusBG:          bg,
		StatusFG:          fg,
		RosterActive:      rgb(0x38, 0x5f, 0x0d),
		RosterAway:        rgb(0x96, 0x50, 0x27),
		RosterOffline:     muted,
		Accent:            blue,
		PaletteBG:         bg,
		PaletteSelected:   blue,
		PaletteSelectedFG: fg,
	}
}

func assertPalette(t *testing.T, got Theme, want palette) {
	t.Helper()
	pairs := []struct {
		name string
		got  daifuku.Color
		want daifuku.Color
	}{
		{"background", got.Background, want.Background},
		{"foreground", got.Foreground, want.Foreground},
		{"bright", got.Bright, want.Bright},
		{"secondary", got.Secondary, want.Secondary},
		{"muted", got.Muted, want.Muted},
		{"muted_strong", got.MutedStrong, want.MutedStrong},
		{"bar", got.Bar, want.Bar},
		{"bar_deep", got.BarDeep, want.BarDeep},
		{"selection", got.Selection, want.Selection},
		{"border", got.Border, want.Border},
		{"red", got.Red, want.Red},
		{"orange", got.Orange, want.Orange},
		{"yellow", got.Yellow, want.Yellow},
		{"neutral", got.Neutral, want.Neutral},
		{"green", got.Green, want.Green},
		{"teal", got.Teal, want.Teal},
		{"cyan_bright", got.CyanBright, want.CyanBright},
		{"cyan", got.Cyan, want.Cyan},
		{"blue_bright", got.BlueBright, want.BlueBright},
		{"blue", got.Blue, want.Blue},
		{"purple", got.Purple, want.Purple},
		{"status_bg", got.StatusBG, want.StatusBG},
		{"status_fg", got.StatusFG, want.StatusFG},
		{"roster_active", got.RosterActive, want.RosterActive},
		{"roster_away", got.RosterAway, want.RosterAway},
		{"roster_offline", got.RosterOffline, want.RosterOffline},
		{"accent", got.Accent, want.Accent},
		{"palette_bg", got.PaletteBG, want.PaletteBG},
		{"palette_selected", got.PaletteSelected, want.PaletteSelected},
		{"palette_selected_fg", got.PaletteSelectedFG, want.PaletteSelectedFG},
	}
	for _, p := range pairs {
		if p.got != p.want {
			t.Errorf("%s = %#v, want %#v", p.name, p.got, p.want)
		}
	}
}

func assertRGB(t *testing.T, th Theme) {
	t.Helper()
	colors := []daifuku.Color{
		th.Background, th.Foreground, th.Bright, th.Secondary,
		th.Muted, th.MutedStrong, th.Bar, th.BarDeep, th.Selection, th.Border,
		th.Red, th.Orange, th.Yellow, th.Neutral, th.Green, th.Teal,
		th.CyanBright, th.Cyan, th.BlueBright, th.Blue, th.Purple,
		th.StatusBG, th.StatusFG, th.RosterActive, th.RosterAway, th.RosterOffline,
		th.Accent, th.PaletteBG, th.PaletteSelected, th.PaletteSelectedFG,
	}
	for i, c := range colors {
		if c.Kind != daifuku.ColorRGB {
			t.Errorf("token %d is not ColorRGB: %#v", i, c)
		}
		if c == (daifuku.Color{}) {
			t.Errorf("token %d is the zero color", i)
		}
	}
}

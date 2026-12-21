// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package theme loads NuriNet color themes. The built-in themes are embedded,
// so a packaged binary needs no theme files on disk.
//
// The default theme is tokyo-night. tokyo-night-storm and tokyo-night-light
// are also embedded. Colors are daifuku.Color values built with daifuku.RGB.
// Styles maps a theme onto daifuku.Style with WithFG, WithBG, and WithAttr.
//
// A user theme is a TOML document with an optional name and a [colors] table.
// Load reads the file once and does not watch it. Unknown keys are ignored.
// A color the file omits keeps the base theme's value. The base is TokyoNight
// unless the name is one of the three built-ins, in which case the base is
// that built-in. Every color must be # followed by six hex digits.
//
// Color keys:
//
//	background, foreground, bright, secondary, muted, muted_strong,
//	bar, bar_deep, selection, border, red, orange, yellow, neutral,
//	green, teal, cyan_bright, cyan, blue_bright, blue, purple,
//	status_bg, status_fg, roster_active, roster_away, roster_offline,
//	accent, palette_bg, palette_selected, palette_selected_fg
package theme

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/IMetZach/daifuku"
)

// Default is the theme every app starts with.
const Default = "tokyo-night"

const (
	stormName = "tokyo-night-storm"
	lightName = "tokyo-night-light"
)

//go:embed themes/*.toml
var builtin embed.FS

// Theme holds Daifuku colors for the TUI.
type Theme struct {
	Name string

	Background, Foreground, Bright, Secondary daifuku.Color
	Muted, MutedStrong, Bar, BarDeep          daifuku.Color
	Selection, Border                         daifuku.Color
	Red, Orange, Yellow, Neutral, Green, Teal daifuku.Color
	CyanBright, Cyan, BlueBright, Blue        daifuku.Color
	Purple                                    daifuku.Color

	StatusBG, StatusFG                      daifuku.Color
	RosterActive, RosterAway, RosterOffline daifuku.Color
	Accent, PaletteBG, PaletteSelected      daifuku.Color
	PaletteSelectedFG                       daifuku.Color
}

// Styles is the Daifuku presentation of a theme.
type Styles struct {
	Normal, Bright, Muted, Secondary daifuku.Style
	Selected, Status, Border, Accent daifuku.Style
	Palette, PaletteSelected         daifuku.Style
	RosterActive, RosterAway         daifuku.Style
	RosterOffline                    daifuku.Style
}

type themeFile struct {
	Name   string `toml:"name"`
	Colors struct {
		Background        string `toml:"background"`
		Foreground        string `toml:"foreground"`
		Bright            string `toml:"bright"`
		Secondary         string `toml:"secondary"`
		Muted             string `toml:"muted"`
		MutedStrong       string `toml:"muted_strong"`
		Bar               string `toml:"bar"`
		BarDeep           string `toml:"bar_deep"`
		Selection         string `toml:"selection"`
		Border            string `toml:"border"`
		Red               string `toml:"red"`
		Orange            string `toml:"orange"`
		Yellow            string `toml:"yellow"`
		Neutral           string `toml:"neutral"`
		Green             string `toml:"green"`
		Teal              string `toml:"teal"`
		CyanBright        string `toml:"cyan_bright"`
		Cyan              string `toml:"cyan"`
		BlueBright        string `toml:"blue_bright"`
		Blue              string `toml:"blue"`
		Purple            string `toml:"purple"`
		StatusBG          string `toml:"status_bg"`
		StatusFG          string `toml:"status_fg"`
		RosterActive      string `toml:"roster_active"`
		RosterAway        string `toml:"roster_away"`
		RosterOffline     string `toml:"roster_offline"`
		Accent            string `toml:"accent"`
		PaletteBG         string `toml:"palette_bg"`
		PaletteSelected   string `toml:"palette_selected"`
		PaletteSelectedFG string `toml:"palette_selected_fg"`
	} `toml:"colors"`
}

var tokyoNight = sync.OnceValue(func() Theme {
	t, err := parseBuiltin(Default)
	if err != nil {
		panic(fmt.Sprintf("theme: embedded %s: %v", Default, err))
	}
	return t
})

// TokyoNight returns the built-in default theme.
func TokyoNight() Theme { return tokyoNight() }

// Builtin returns an embedded theme by name. An empty name is Default.
func Builtin(name string) (Theme, bool) {
	if name == "" {
		name = Default
	}
	if !isBuiltin(name) {
		return Theme{}, false
	}
	t, err := parseBuiltin(name)
	return t, err == nil
}

// Load searches dirs in order for name.toml, then the embedded themes.
// An empty name is Default. A theme that is not found returns TokyoNight
// and an error that names it. A color a file leaves out keeps the base
// theme's value: TokyoNight for a name that is not built in, or the
// matching built-in when the file overrides an embedded theme.
func Load(name string, dirs []string) (Theme, error) {
	if name == "" {
		name = Default
	}
	t, err := loadFile(name, dirs)
	if err == nil {
		return t, nil
	}
	if !errors.Is(err, errNotFound) {
		return Theme{}, err
	}
	if b, ok := Builtin(name); ok {
		return b, nil
	}
	return TokyoNight(), fmt.Errorf("theme %q: %w (using %s)", name, err, Default)
}

// Styles maps the theme onto Daifuku styles.
func (t Theme) Styles() Styles {
	onBG := func(fg daifuku.Color) daifuku.Style {
		return daifuku.Style{}.WithFG(fg).WithBG(t.Background)
	}
	selected := t.selectedStyle()
	return Styles{
		Normal:          onBG(t.Foreground),
		Bright:          onBG(t.Bright).WithAttr(daifuku.Bold),
		Muted:           onBG(t.Muted),
		Secondary:       onBG(t.Secondary),
		Selected:        selected,
		Status:          daifuku.Style{}.WithFG(t.StatusFG).WithBG(t.StatusBG),
		Border:          daifuku.Style{}.WithFG(t.Border),
		Accent:          onBG(t.Accent),
		Palette:         daifuku.Style{}.WithFG(t.Foreground).WithBG(t.PaletteBG),
		PaletteSelected: selected,
		RosterActive:    onBG(t.RosterActive),
		RosterAway:      onBG(t.RosterAway),
		RosterOffline:   onBG(t.RosterOffline),
	}
}

func (t Theme) selectedStyle() daifuku.Style {
	fg, bg := t.PaletteSelectedFG, t.Selection
	// Light stores Selection as the foreground token. The selected row is
	// foreground text on the blue PaletteSelected fill, built here.
	if t.Name == lightName {
		fg, bg = t.Foreground, t.PaletteSelected
	}
	return daifuku.Style{}.WithFG(fg).WithBG(bg)
}

var errNotFound = errors.New("not found")

func loadFile(name string, dirs []string) (Theme, error) {
	filename := name + ".toml"
	var lastErr error
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		path := filepath.Join(dir, filename)
		raw, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				lastErr = err
				continue
			}
			return Theme{}, err
		}
		return decode(raw, fileBase(name), name)
	}
	if lastErr == nil {
		return Theme{}, errNotFound
	}
	return Theme{}, fmt.Errorf("%w: %v", errNotFound, lastErr)
}

func fileBase(name string) Theme {
	if b, ok := Builtin(name); ok {
		return b
	}
	return TokyoNight()
}

func parseBuiltin(name string) (Theme, error) {
	raw, err := builtin.ReadFile("themes/" + name + ".toml")
	if err != nil {
		return Theme{}, err
	}
	return decode(raw, Theme{}, name)
}

func decode(raw []byte, base Theme, name string) (Theme, error) {
	var tf themeFile
	if err := toml.Unmarshal(raw, &tf); err != nil {
		return Theme{}, err
	}
	c := tf.Colors
	t := base
	if tf.Name != "" {
		t.Name = tf.Name
	} else if t.Name == "" {
		t.Name = name
	}
	var err error
	set := func(dst *daifuku.Color, v string) {
		if err != nil || v == "" {
			return
		}
		var color daifuku.Color
		color, err = parseHex(v)
		if err == nil {
			*dst = color
		}
	}
	set(&t.Background, c.Background)
	set(&t.Foreground, c.Foreground)
	set(&t.Bright, c.Bright)
	set(&t.Secondary, c.Secondary)
	set(&t.Muted, c.Muted)
	set(&t.MutedStrong, c.MutedStrong)
	set(&t.Bar, c.Bar)
	set(&t.BarDeep, c.BarDeep)
	set(&t.Selection, c.Selection)
	set(&t.Border, c.Border)
	set(&t.Red, c.Red)
	set(&t.Orange, c.Orange)
	set(&t.Yellow, c.Yellow)
	set(&t.Neutral, c.Neutral)
	set(&t.Green, c.Green)
	set(&t.Teal, c.Teal)
	set(&t.CyanBright, c.CyanBright)
	set(&t.Cyan, c.Cyan)
	set(&t.BlueBright, c.BlueBright)
	set(&t.Blue, c.Blue)
	set(&t.Purple, c.Purple)
	set(&t.StatusBG, c.StatusBG)
	set(&t.StatusFG, c.StatusFG)
	set(&t.RosterActive, c.RosterActive)
	set(&t.RosterAway, c.RosterAway)
	set(&t.RosterOffline, c.RosterOffline)
	set(&t.Accent, c.Accent)
	set(&t.PaletteBG, c.PaletteBG)
	set(&t.PaletteSelected, c.PaletteSelected)
	set(&t.PaletteSelectedFG, c.PaletteSelectedFG)
	if err != nil {
		return Theme{}, err
	}
	return t, nil
}

func parseHex(s string) (daifuku.Color, error) {
	if len(s) != 7 || s[0] != '#' {
		return daifuku.Color{}, fmt.Errorf("theme: color %q: want #RRGGBB", s)
	}
	for i := 1; i < 7; i++ {
		if !isHex(s[i]) {
			return daifuku.Color{}, fmt.Errorf("theme: color %q: want #RRGGBB", s)
		}
	}
	n, err := strconv.ParseUint(s[1:], 16, 24)
	if err != nil {
		return daifuku.Color{}, fmt.Errorf("theme: color %q: want #RRGGBB", s)
	}
	return daifuku.RGB(uint8(n>>16), uint8(n>>8), uint8(n)), nil
}

func isHex(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}

func isBuiltin(name string) bool {
	switch name {
	case Default, stormName, lightName:
		return true
	default:
		return false
	}
}

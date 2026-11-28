// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

// Package theme loads NuriNet color themes. The built-in themes are embedded,
// so a packaged binary needs no theme files on disk.
package theme

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Default is the theme every app starts with.
const Default = "monokai-neon"

//go:embed themes/*.toml
var builtin embed.FS

// Theme holds lipgloss-ready colors for the TUI.
type Theme struct {
	Name string

	Background      lipgloss.Color
	Foreground      lipgloss.Color
	Comment         lipgloss.Color
	Cyan            lipgloss.Color
	Magenta         lipgloss.Color
	Green           lipgloss.Color
	Orange          lipgloss.Color
	Yellow          lipgloss.Color
	Purple          lipgloss.Color
	Selection       lipgloss.Color
	Border          lipgloss.Color
	StatusBG        lipgloss.Color
	StatusFG        lipgloss.Color
	RosterActive    lipgloss.Color
	RosterAway      lipgloss.Color
	RosterOffline   lipgloss.Color
	Accent          lipgloss.Color
	PaletteBG       lipgloss.Color
	PaletteSelected lipgloss.Color
}

type themeFile struct {
	Name   string `koanf:"name"`
	Colors struct {
		Background      string `koanf:"background"`
		Foreground      string `koanf:"foreground"`
		Comment         string `koanf:"comment"`
		Cyan            string `koanf:"cyan"`
		Magenta         string `koanf:"magenta"`
		Green           string `koanf:"green"`
		Orange          string `koanf:"orange"`
		Yellow          string `koanf:"yellow"`
		Purple          string `koanf:"purple"`
		Selection       string `koanf:"selection"`
		Border          string `koanf:"border"`
		StatusBG        string `koanf:"status_bg"`
		StatusFG        string `koanf:"status_fg"`
		RosterActive    string `koanf:"roster_active"`
		RosterAway      string `koanf:"roster_away"`
		RosterOffline   string `koanf:"roster_offline"`
		Accent          string `koanf:"accent"`
		PaletteBG       string `koanf:"palette_bg"`
		PaletteSelected string `koanf:"palette_selected"`
	} `koanf:"colors"`
}

var monokaiNeon = sync.OnceValue(func() Theme {
	t, err := parseBuiltin(Default, Theme{})
	if err != nil {
		panic(fmt.Sprintf("theme: embedded %s: %v", Default, err))
	}
	return t
})

// MonokaiNeon returns the built-in default theme.
func MonokaiNeon() Theme { return monokaiNeon() }

// Builtin returns an embedded theme by name.
func Builtin(name string) (Theme, bool) {
	if name == "" {
		name = Default
	}
	t, err := parseBuiltin(name, MonokaiNeon())
	return t, err == nil
}

// Load searches dirs in order for name.toml, then the embedded themes.
// An empty name is Default. A theme that is not found returns MonokaiNeon
// and an error that names it. A color a file leaves out keeps the
// monokai-neon value.
func Load(name string, dirs []string) (Theme, error) {
	if name == "" {
		name = Default
	}
	t, err := loadFile(name, dirs)
	if err == nil {
		return t, nil
	}
	if b, ok := Builtin(name); ok {
		return b, nil
	}
	return MonokaiNeon(), fmt.Errorf("theme %q: %w (using %s)", name, err, Default)
}

func loadFile(name string, dirs []string) (Theme, error) {
	filename := name + ".toml"
	var lastErr error
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		path := filepath.Join(dir, filename)
		if _, err := os.Stat(path); err != nil {
			lastErr = err
			continue
		}
		k := koanf.New(".")
		if err := k.Load(file.Provider(path), toml.Parser()); err != nil {
			return Theme{}, err
		}
		return decode(k, MonokaiNeon())
	}
	if lastErr == nil {
		lastErr = errors.New("not found")
	}
	return Theme{}, lastErr
}

func parseBuiltin(name string, base Theme) (Theme, error) {
	raw, err := builtin.ReadFile("themes/" + name + ".toml")
	if err != nil {
		return Theme{}, err
	}
	k := koanf.New(".")
	if err := k.Load(rawBytes(raw), toml.Parser()); err != nil {
		return Theme{}, err
	}
	return decode(k, base)
}

func decode(k *koanf.Koanf, base Theme) (Theme, error) {
	var tf themeFile
	if err := k.Unmarshal("", &tf); err != nil {
		return Theme{}, err
	}
	c := tf.Colors
	t := base
	if tf.Name != "" {
		t.Name = tf.Name
	}
	set := func(dst *lipgloss.Color, v string) {
		if v != "" {
			*dst = lipgloss.Color(v)
		}
	}
	set(&t.Background, c.Background)
	set(&t.Foreground, c.Foreground)
	set(&t.Comment, c.Comment)
	set(&t.Cyan, c.Cyan)
	set(&t.Magenta, c.Magenta)
	set(&t.Green, c.Green)
	set(&t.Orange, c.Orange)
	set(&t.Yellow, c.Yellow)
	set(&t.Purple, c.Purple)
	set(&t.Selection, c.Selection)
	set(&t.Border, c.Border)
	set(&t.StatusBG, c.StatusBG)
	set(&t.StatusFG, c.StatusFG)
	set(&t.RosterActive, c.RosterActive)
	set(&t.RosterAway, c.RosterAway)
	set(&t.RosterOffline, c.RosterOffline)
	set(&t.Accent, c.Accent)
	set(&t.PaletteBG, c.PaletteBG)
	set(&t.PaletteSelected, c.PaletteSelected)
	return t, nil
}

type rawBytes []byte

func (b rawBytes) ReadBytes() ([]byte, error) { return b, nil }

func (b rawBytes) Read() (map[string]any, error) {
	return nil, errors.New("theme: raw bytes need a parser")
}

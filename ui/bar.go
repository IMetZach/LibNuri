// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// BarOptions configures a themed menu or status bar. Left, Middle, and
// Right are status segments. Items, when set, are interactive labels.
// Do not put the theme name in any segment: the theme is a background
// setting, not a header label.
type BarOptions struct {
	Left   string
	Middle string
	Right  string
	Items  []BarItem
	Active int
}

// MenuBarStyles maps a theme onto a top menu bar: Bar background, StatusFG
// text, and the selected-row style on the active item.
func MenuBarStyles(th theme.Theme) dui.BarOptions {
	th = resolveTheme(th)
	fill := barFill(th)
	return dui.BarOptions{
		Style:    fill,
		ActiveSt: th.Styles().Selected,
		Disabled: onBG(th.Muted, th.Bar),
	}
}

// StatusBarStyles maps a theme onto a bottom status bar: StatusBG and
// StatusFG, with the selected-row style on the active item.
func StatusBarStyles(th theme.Theme) dui.BarOptions {
	th = resolveTheme(th)
	fill := statusFill(th)
	return dui.BarOptions{
		Style:    fill,
		ActiveSt: th.Styles().Selected,
		Disabled: onBG(th.Muted, th.StatusBG),
	}
}

// NewMenuBar builds a full-width Tokyo Night menu bar. It does not write
// the theme name into Left, Middle, or Right.
func NewMenuBar(plane *daifuku.Plane, th theme.Theme, opts BarOptions) (*Bar, error) {
	return newBar(plane, MenuBarStyles(th), opts)
}

// NewStatusBar builds a full-width Tokyo Night status bar. It does not
// write the theme name into Left, Middle, or Right.
func NewStatusBar(plane *daifuku.Plane, th theme.Theme, opts BarOptions) (*Bar, error) {
	return newBar(plane, StatusBarStyles(th), opts)
}

func newBar(plane *daifuku.Plane, styled dui.BarOptions, opts BarOptions) (*Bar, error) {
	styled.Left = opts.Left
	styled.Middle = opts.Middle
	styled.Right = opts.Right
	styled.Items = opts.Items
	styled.Active = opts.Active
	return dui.NewBar(plane, styled)
}

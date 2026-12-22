// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// SelectOptions configures a themed inline cycle picker.
type SelectOptions struct {
	Label    string
	Values   []string
	Selected int
	Focused  bool
}

// SelectStyles maps a theme onto Style and FocusStyle.
func SelectStyles(th theme.Theme) dui.SelectOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.SelectOptions{
		Style:      st.Normal,
		FocusStyle: st.Selected,
	}
}

// NewSelect builds a Tokyo Night cycle picker on plane.
func NewSelect(plane *daifuku.Plane, th theme.Theme, opts SelectOptions) (*Select, error) {
	styled := SelectStyles(th)
	styled.Label = opts.Label
	styled.Values = opts.Values
	styled.Selected = opts.Selected
	styled.Focused = opts.Focused
	return dui.NewSelect(plane, styled)
}

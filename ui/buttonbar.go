// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// ButtonBarOptions configures a themed button row.
type ButtonBarOptions struct {
	Buttons []Button
	Active  int
	Focused bool
}

// ButtonBarStyles maps a theme onto Style, Focus, and Disabled.
func ButtonBarStyles(th theme.Theme) dui.ButtonBarOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.ButtonBarOptions{
		Style:    st.Normal,
		Focus:    st.Selected,
		Disabled: st.Muted,
	}
}

// NewButtonBar builds a Tokyo Night button bar on plane.
func NewButtonBar(plane *daifuku.Plane, th theme.Theme, opts ButtonBarOptions) (*ButtonBar, error) {
	styled := ButtonBarStyles(th)
	styled.Buttons = opts.Buttons
	styled.Active = opts.Active
	styled.Focused = opts.Focused
	return dui.NewButtonBar(plane, styled)
}

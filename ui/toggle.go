// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// ToggleOptions configures a themed checkbox.
type ToggleOptions struct {
	Label   string
	Checked bool
	Focused bool
}

// ToggleStyles maps a theme onto Style, FocusStyle, and CheckedStyle.
func ToggleStyles(th theme.Theme) dui.ToggleOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.ToggleOptions{
		Style:        st.Normal,
		FocusStyle:   st.Selected,
		CheckedStyle: onBG(th.Green, th.Background).WithAttr(daifuku.Bold),
	}
}

// NewToggle builds a Tokyo Night checkbox on plane.
func NewToggle(plane *daifuku.Plane, th theme.Theme, opts ToggleOptions) (*Toggle, error) {
	styled := ToggleStyles(th)
	styled.Label = opts.Label
	styled.Checked = opts.Checked
	styled.Focused = opts.Focused
	return dui.NewToggle(plane, styled)
}

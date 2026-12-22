// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// CheckListOptions configures a themed checklist.
type CheckListOptions struct {
	Items   []CheckItem
	Cursor  int
	Focused bool
}

// CheckListStyles maps a theme onto Style, Focus, and CheckedSt.
func CheckListStyles(th theme.Theme) dui.CheckListOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.CheckListOptions{
		Style:     st.Normal,
		Focus:     st.Selected,
		CheckedSt: onBG(th.Green, th.Background).WithAttr(daifuku.Bold),
	}
}

// NewCheckList builds a Tokyo Night checklist on plane.
func NewCheckList(plane *daifuku.Plane, th theme.Theme, opts CheckListOptions) (*CheckList, error) {
	styled := CheckListStyles(th)
	styled.Items = opts.Items
	styled.Cursor = opts.Cursor
	styled.Focused = opts.Focused
	return dui.NewCheckList(plane, styled)
}

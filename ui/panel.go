// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// PanelOptions configures a themed panel. Styles come from the theme.
// Title is the frame caption. Leave it empty for a frame with no caption.
type PanelOptions struct {
	Title   string
	Border  Border
	Focused bool
}

// PanelStyles maps a theme onto every PanelOptions style: Fill, BorderStyle,
// TitleStyle, FocusBorder, and FocusTitle.
func PanelStyles(th theme.Theme) dui.PanelOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.PanelOptions{
		Fill:        st.Normal,
		BorderStyle: onBG(th.Border, th.Background),
		TitleStyle:  onBG(th.Bright, th.Background).WithAttr(daifuku.Bold),
		FocusBorder: onBG(th.Accent, th.Background).WithAttr(daifuku.Bold),
		FocusTitle:  onBG(th.Accent, th.Background).WithAttr(daifuku.Bold),
	}
}

// NewPanel builds a Tokyo Night panel on plane. A nil plane returns
// daifuku/ui.ErrNilPlane.
func NewPanel(plane *daifuku.Plane, th theme.Theme, opts PanelOptions) (*Panel, error) {
	styled := PanelStyles(th)
	styled.Title = opts.Title
	styled.Border = opts.Border
	styled.Focused = opts.Focused
	return dui.NewPanel(plane, styled)
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// ViewportOptions configures a themed scrolling view. Wrap breaks long
// lines. Follow pins the view to the newest line until the user scrolls.
// MaxLines of 0 keeps every line. Scrollbars draws a track when content
// overflows. The wheel scrolls only when the screen was opened with
// WithMouse.
type ViewportOptions struct {
	Scrollbars bool
	Wrap       bool
	Follow     bool
	MaxLines   int
}

// ViewportStyles maps a theme onto Style and ScrollbarStyle.
func ViewportStyles(th theme.Theme) dui.ViewportOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.ViewportOptions{
		Style:          st.Normal,
		ScrollbarStyle: onBG(th.Muted, th.Background),
	}
}

// NewViewport builds a Tokyo Night viewport on plane.
func NewViewport(plane *daifuku.Plane, th theme.Theme, opts ViewportOptions) (*Viewport, error) {
	styled := ViewportStyles(th)
	styled.Scrollbars = opts.Scrollbars
	styled.Wrap = opts.Wrap
	styled.Follow = opts.Follow
	styled.MaxLines = opts.MaxLines
	return dui.NewViewport(plane, styled)
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// TableOptions configures a themed table. Header draws a sticky title
// row. Zebra paints alternate body rows. Sortable lets a header click
// or the sort keys reorder rows. Scrollbars draws a track when content
// overflows. Mouse events are ignored unless the screen was opened
// with WithMouse.
type TableOptions struct {
	Columns    []Column
	Rows       [][]Cell
	Header     bool
	Zebra      bool
	Selection  SelectionMode
	Sortable   bool
	Scrollbars bool
}

// TableStyles maps a theme onto Style, HeaderStyle, SelectedStyle,
// ZebraStyle, and ScrollbarStyle.
func TableStyles(th theme.Theme) dui.TableOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.TableOptions{
		Style:          st.Normal,
		HeaderStyle:    onBG(th.Bright, th.Background).WithAttr(daifuku.Bold),
		SelectedStyle:  st.Selected,
		ZebraStyle:     onBG(th.Secondary, th.Background),
		ScrollbarStyle: onBG(th.Muted, th.Background),
	}
}

// NewTable builds a Tokyo Night table on plane.
func NewTable(plane *daifuku.Plane, th theme.Theme, opts TableOptions) (*Table, error) {
	styled := TableStyles(th)
	styled.Columns = opts.Columns
	styled.Rows = opts.Rows
	styled.Header = opts.Header
	styled.Zebra = opts.Zebra
	styled.Selection = opts.Selection
	styled.Sortable = opts.Sortable
	styled.Scrollbars = opts.Scrollbars
	return dui.NewTable(plane, styled)
}

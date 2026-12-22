// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

// Styles maps a theme onto every FileBrowserOptions style: Body, Focus,
// Path, Directory, File, Error, FilterLine, and Meta. Inline pickers use
// these values. An overlay uses OverlayStyles, which paint the same
// foregrounds on PaletteBG.
func Styles(th theme.Theme) widgets.FileBrowserOptions {
	th = resolveTheme(th)
	return styleOn(th, th.Background, th.Styles().Selected)
}

// OverlayStyles maps a theme onto FileBrowserOptions styles drawn on
// PaletteBG, matching the command palette and the quick switcher.
func OverlayStyles(th theme.Theme) widgets.FileBrowserOptions {
	th = resolveTheme(th)
	selected := th.Styles().PaletteSelected
	return styleOn(th, th.PaletteBG, selected)
}

func styleOn(th theme.Theme, bg daifuku.Color, focus daifuku.Style) widgets.FileBrowserOptions {
	th = resolveTheme(th)
	onBG := func(fg daifuku.Color) daifuku.Style {
		return daifuku.Style{}.WithFG(fg).WithBG(bg)
	}
	return widgets.FileBrowserOptions{
		Body:       onBG(th.Foreground),
		Focus:      focus,
		Path:       onBG(th.Bright).WithAttr(daifuku.Bold),
		Directory:  onBG(th.Blue),
		File:       onBG(th.Foreground),
		Error:      onBG(th.Red),
		FilterLine: onBG(th.Cyan),
		Meta:       onBG(th.Muted),
	}
}

func resolveTheme(th theme.Theme) theme.Theme {
	if th.Name == "" && th.Background == (daifuku.Color{}) {
		return theme.TokyoNight()
	}
	return th
}

func applyStyles(dst *widgets.FileBrowserOptions, src widgets.FileBrowserOptions) {
	dst.Body = src.Body
	dst.Focus = src.Focus
	dst.Path = src.Path
	dst.Directory = src.Directory
	dst.File = src.File
	dst.Error = src.Error
	dst.FilterLine = src.FilterLine
	dst.Meta = src.Meta
}

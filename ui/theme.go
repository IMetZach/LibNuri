// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// Types and constructors that do not need extra styling are aliases of
// the Daifuku ui package.
type (
	Border      = dui.Border
	Rect        = dui.Rect
	Panel       = dui.Panel
	Bar         = dui.Bar
	BarItem     = dui.BarItem
	ProgressBar = dui.ProgressBar
	CheckList   = dui.CheckList
	CheckItem   = dui.CheckItem
	ButtonBar   = dui.ButtonBar
	Button      = dui.Button
)

const (
	BorderSingle = dui.BorderSingle
	BorderNone   = dui.BorderNone
)

func resolveTheme(th theme.Theme) theme.Theme {
	if th.Name == "" && th.Background == (daifuku.Color{}) {
		return theme.TokyoNight()
	}
	return th
}

func onBG(fg, bg daifuku.Color) daifuku.Style {
	return daifuku.Style{}.WithFG(fg).WithBG(bg)
}

func barFill(th theme.Theme) daifuku.Style {
	return onBG(th.StatusFG, th.Bar)
}

func statusFill(th theme.Theme) daifuku.Style {
	return th.Styles().Status
}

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

	Direction  = dui.Direction
	Constraint = dui.Constraint
	Grid       = dui.Grid
	GridChild  = dui.GridChild
	Layout     = dui.Layout

	Viewport = dui.Viewport
	Span     = dui.Span

	TextInput = dui.TextInput
	Select    = dui.Select
	Toggle    = dui.Toggle

	Form        = dui.Form
	Field       = dui.Field
	FieldKind   = dui.FieldKind
	FieldError  = dui.FieldError
	FieldErrors = dui.FieldErrors
	Validator   = dui.Validator

	Table         = dui.Table
	Column        = dui.Column
	Cell          = dui.Cell
	Align         = dui.Align
	SelectionMode = dui.SelectionMode
	SortOrder     = dui.SortOrder
)

const (
	BorderSingle = dui.BorderSingle
	BorderNone   = dui.BorderNone

	Horizontal = dui.Horizontal
	Vertical   = dui.Vertical

	FieldText   = dui.FieldText
	FieldSelect = dui.FieldSelect
	FieldToggle = dui.FieldToggle
	FieldCustom = dui.FieldCustom

	AlignLeft   = dui.AlignLeft
	AlignCenter = dui.AlignCenter
	AlignRight  = dui.AlignRight

	SelectNone  = dui.SelectNone
	SelectRow   = dui.SelectRow
	SelectMulti = dui.SelectMulti

	SortOff  = dui.SortOff
	SortAsc  = dui.SortAsc
	SortDesc = dui.SortDesc
)

// Split divides area with Daifuku layout constraints. It allocates no plane.
func Split(area Rect, dir Direction, constraints []Constraint, gap int) []Rect {
	return dui.Split(area, dir, constraints, gap)
}

// NewLayout creates n child planes on parent. Sync moves them in place.
func NewLayout(parent *daifuku.Plane, n int) (*Layout, error) {
	return dui.NewLayout(parent, n)
}

// SyncPlanes moves and resizes planes to match rects. It does not create
// or close planes.
func SyncPlanes(planes []*daifuku.Plane, rects []Rect) {
	dui.SyncPlanes(planes, rects)
}

// Fixed, Percent, and Flex build Split and Grid tracks.
func Fixed(n int) Constraint   { return dui.Fixed(n) }
func Percent(p int) Constraint { return dui.Percent(p) }
func Flex(weight int) Constraint {
	return dui.Flex(weight)
}

// Required, Int, Float, Regexp, OneOf, All, and Any are the form validators.
func Required() Validator { return dui.Required() }
func Int(min, max int) Validator {
	return dui.Int(min, max)
}
func Float(min, max float64) Validator { return dui.Float(min, max) }
func Regexp(pattern string) Validator  { return dui.Regexp(pattern) }
func OneOf(values ...string) Validator { return dui.OneOf(values...) }
func All(vs ...Validator) Validator    { return dui.All(vs...) }
func Any(vs ...Validator) Validator    { return dui.Any(vs...) }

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

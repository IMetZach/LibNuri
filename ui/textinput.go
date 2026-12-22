// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// TextInputOptions configures a themed one-line field. Mask, when
// non-zero, draws that rune in place of each stored character. MaxLen
// of 0 is unlimited.
type TextInputOptions struct {
	Placeholder string
	Value       string
	Mask        rune
	MaxLen      int
	Validate    Validator
}

// TextInputStyles maps a theme onto Style, FocusStyle, PlaceholderStyle,
// and ErrorStyle.
func TextInputStyles(th theme.Theme) dui.TextInputOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.TextInputOptions{
		Style:            st.Normal,
		FocusStyle:       st.Selected,
		PlaceholderStyle: st.Muted,
		ErrorStyle:       onBG(th.Red, th.Background),
	}
}

// NewTextInput builds a Tokyo Night text field on plane.
func NewTextInput(plane *daifuku.Plane, th theme.Theme, opts TextInputOptions) (*TextInput, error) {
	styled := TextInputStyles(th)
	styled.Placeholder = opts.Placeholder
	styled.Value = opts.Value
	styled.Mask = opts.Mask
	styled.MaxLen = opts.MaxLen
	styled.Validate = opts.Validate
	return dui.NewTextInput(plane, styled)
}

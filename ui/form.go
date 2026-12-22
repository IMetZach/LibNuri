// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// FormField is one row of a themed form. Name is the Submit key. Label
// is drawn in the label column. Styles come from the theme.
type FormField struct {
	Name     string
	Label    string
	Kind     FieldKind
	Text     TextInputOptions
	Select   SelectOptions
	Toggle   ToggleOptions
	Custom   Field
	Validate Validator
}

// FormOptions configures a themed labeled form. LabelWidth of 0 picks a
// width from the longest label. Field controls receive Tokyo Night
// styles; a custom Field keeps the styles it was built with.
type FormOptions struct {
	Fields     []FormField
	LabelWidth int
}

// FormChrome maps a theme onto FormStyles: Style, Label, FocusLabel,
// and Error.
func FormChrome(th theme.Theme) dui.FormStyles {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.FormStyles{
		Style:      st.Normal,
		Label:      st.Muted,
		FocusLabel: onBG(th.Bright, th.Background).WithAttr(daifuku.Bold),
		Error:      onBG(th.Red, th.Background),
	}
}

// NewForm builds a Tokyo Night form on plane and mounts one child plane
// per field. Close releases those child planes.
func NewForm(plane *daifuku.Plane, th theme.Theme, opts FormOptions) (*Form, error) {
	th = resolveTheme(th)
	fields := make([]dui.FormField, len(opts.Fields))
	for i, field := range opts.Fields {
		fields[i] = themeFormField(th, field)
	}
	return dui.NewForm(plane, dui.FormOptions{
		Fields:     fields,
		LabelWidth: opts.LabelWidth,
		Styles:     FormChrome(th),
	})
}

func themeFormField(th theme.Theme, field FormField) dui.FormField {
	out := dui.FormField{
		Name:     field.Name,
		Label:    field.Label,
		Kind:     field.Kind,
		Custom:   field.Custom,
		Validate: field.Validate,
	}
	switch field.Kind {
	case dui.FieldSelect:
		styled := SelectStyles(th)
		styled.Label = field.Select.Label
		styled.Values = field.Select.Values
		styled.Selected = field.Select.Selected
		styled.Focused = field.Select.Focused
		out.Select = styled
	case dui.FieldToggle:
		styled := ToggleStyles(th)
		styled.Label = field.Toggle.Label
		styled.Checked = field.Toggle.Checked
		styled.Focused = field.Toggle.Focused
		out.Toggle = styled
	case dui.FieldCustom:
		// Custom fields keep the styles they were built with.
	default:
		styled := TextInputStyles(th)
		styled.Placeholder = field.Text.Placeholder
		styled.Value = field.Text.Value
		styled.Mask = field.Text.Mask
		styled.MaxLen = field.Text.MaxLen
		styled.Validate = field.Text.Validate
		out.Text = styled
	}
	return out
}

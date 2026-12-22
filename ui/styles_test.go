// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"testing"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestWrappersUseTokyoNightPalettes(t *testing.T) {
	for _, name := range []string{theme.Default, "tokyo-night-storm", "tokyo-night-light"} {
		th, ok := theme.Builtin(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		panel := PanelStyles(th)
		if panel.Fill.FG != th.Foreground || panel.Fill.BG != th.Background {
			t.Errorf("%s panel fill %#v", name, panel.Fill)
		}
		if panel.BorderStyle.FG != th.Border || panel.FocusBorder.FG != th.Accent {
			t.Errorf("%s panel border %#v focus %#v", name, panel.BorderStyle, panel.FocusBorder)
		}
		if panel.TitleStyle.Attr&daifuku.Bold == 0 {
			t.Errorf("%s panel title is not bold", name)
		}

		menu := MenuBarStyles(th)
		if menu.Style.BG != th.Bar || menu.Style.FG != th.StatusFG {
			t.Errorf("%s menu %#v", name, menu.Style)
		}
		if menu.ActiveSt != th.Styles().Selected {
			t.Errorf("%s menu active %#v", name, menu.ActiveSt)
		}

		status := StatusBarStyles(th)
		if status.Style.BG != th.StatusBG || status.Style.FG != th.StatusFG {
			t.Errorf("%s status %#v", name, status.Style)
		}

		prog := ProgressBarStyles(th)
		if prog.Filled.BG != th.Green || prog.Empty.FG != th.Muted {
			t.Errorf("%s progress filled %#v empty %#v", name, prog.Filled, prog.Empty)
		}

		list := CheckListStyles(th)
		if list.Style.BG != th.Background || list.Focus != th.Styles().Selected {
			t.Errorf("%s checklist %#v", name, list)
		}
		if list.CheckedSt.FG != th.Green {
			t.Errorf("%s checked %#v", name, list.CheckedSt)
		}

		buttons := ButtonBarStyles(th)
		if buttons.Style.BG != th.Background || buttons.Focus != th.Styles().Selected {
			t.Errorf("%s buttons %#v", name, buttons)
		}

		view := ViewportStyles(th)
		if view.Style.BG != th.Background || view.ScrollbarStyle.FG != th.Muted {
			t.Errorf("%s viewport %#v", name, view)
		}

		input := TextInputStyles(th)
		if input.Style.BG != th.Background || input.FocusStyle != th.Styles().Selected {
			t.Errorf("%s text input %#v", name, input)
		}
		if input.ErrorStyle.FG != th.Red {
			t.Errorf("%s text input error %#v", name, input.ErrorStyle)
		}

		sel := SelectStyles(th)
		if sel.Style.BG != th.Background || sel.FocusStyle != th.Styles().Selected {
			t.Errorf("%s select %#v", name, sel)
		}

		tog := ToggleStyles(th)
		if tog.Style.BG != th.Background || tog.CheckedStyle.FG != th.Green {
			t.Errorf("%s toggle %#v", name, tog)
		}

		form := FormChrome(th)
		if form.Style.BG != th.Background || form.FocusLabel.FG != th.Bright {
			t.Errorf("%s form %#v", name, form)
		}
		if form.Error.FG != th.Red {
			t.Errorf("%s form error %#v", name, form.Error)
		}

		table := TableStyles(th)
		if table.Style.BG != th.Background || table.SelectedStyle != th.Styles().Selected {
			t.Errorf("%s table %#v", name, table)
		}
		if table.HeaderStyle.FG != th.Bright || table.ZebraStyle.FG != th.Secondary {
			t.Errorf("%s table header %#v zebra %#v", name, table.HeaderStyle, table.ZebraStyle)
		}

		for _, st := range []daifuku.Style{
			panel.Fill, panel.BorderStyle, panel.TitleStyle, panel.FocusBorder, panel.FocusTitle,
			menu.Style, menu.ActiveSt, menu.Disabled,
			status.Style, status.ActiveSt, status.Disabled,
			prog.Filled, prog.Empty, prog.Text,
			list.Style, list.Focus, list.CheckedSt,
			buttons.Style, buttons.Focus, buttons.Disabled,
			view.Style, view.ScrollbarStyle,
			input.Style, input.FocusStyle, input.PlaceholderStyle, input.ErrorStyle,
			sel.Style, sel.FocusStyle,
			tog.Style, tog.FocusStyle, tog.CheckedStyle,
			form.Style, form.Label, form.FocusLabel, form.Error,
			table.Style, table.HeaderStyle, table.SelectedStyle, table.ZebraStyle, table.ScrollbarStyle,
		} {
			if st == (daifuku.Style{}) {
				t.Errorf("%s left a zero style", name)
			}
		}
	}
}

func TestEmptyThemeUsesTokyoNight(t *testing.T) {
	got := PanelStyles(theme.Theme{})
	want := PanelStyles(theme.TokyoNight())
	if got.Fill != want.Fill || got.FocusBorder != want.FocusBorder {
		t.Fatalf("zero theme mapped %#v, want tokyo-night %#v", got, want)
	}
}

func TestStormAndLightBackgrounds(t *testing.T) {
	storm, _ := theme.Builtin("tokyo-night-storm")
	if PanelStyles(storm).Fill.BG != storm.Background {
		t.Fatalf("storm panel bg %#v", PanelStyles(storm).Fill.BG)
	}
	light, _ := theme.Builtin("tokyo-night-light")
	if MenuBarStyles(light).Style.BG != light.Bar {
		t.Fatalf("light menu bg %#v", MenuBarStyles(light).Style.BG)
	}
	if CheckListStyles(light).Focus.BG != light.Blue {
		t.Fatalf("light checklist focus %#v", CheckListStyles(light).Focus)
	}
}

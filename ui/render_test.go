// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestPanelDrawUsesThemeFillAndBorder(t *testing.T) {
	th := theme.TokyoNight()
	_, plane := openPlane(t, 20, 6)
	panel, err := NewPanel(plane, th, PanelOptions{Title: "Workspace", Focused: true})
	if err != nil {
		t.Fatal(err)
	}
	panel.Draw()
	cell, ok := plane.Cell(0, 0)
	if !ok {
		t.Fatal("missing corner")
	}
	if cell.Style.FG != th.Accent || cell.Style.BG != th.Background {
		t.Fatalf("focused border %#v", cell.Style)
	}
	inner, ok := plane.Cell(2, 2)
	if !ok || inner.Style.BG != th.Background || inner.Style.FG != th.Foreground {
		t.Fatalf("fill %#v", inner.Style)
	}
	if !strings.Contains(planeText(plane), "Workspace") {
		t.Fatalf("title missing:\n%s", planeText(plane))
	}
	if strings.Contains(planeText(plane), th.Name) {
		t.Fatal("panel drew the theme name")
	}
}

func TestMenuAndStatusBarsAreFullWidthAndThemed(t *testing.T) {
	for _, name := range []string{theme.Default, "tokyo-night-storm", "tokyo-night-light"} {
		th, _ := theme.Builtin(name)
		_, menuPl := openPlane(t, 32, 1)
		menu, err := NewMenuBar(menuPl, th, BarOptions{
			Left:  "YakiPulse",
			Items: []BarItem{{Label: "File"}, {Label: "Help"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		menu.Draw()
		row := planeRow(menuPl, 0)
		if !strings.Contains(row, "YakiPulse") || !strings.Contains(row, "File") {
			t.Fatalf("%s menu %q", name, row)
		}
		if strings.Contains(row, "tokyo-night") {
			t.Fatalf("%s menu showed the theme name: %q", name, row)
		}
		first, ok := menuPl.Cell(0, 0)
		if !ok || first.Style.BG != th.Bar {
			t.Fatalf("%s menu bg %#v", name, first.Style)
		}
		last, ok := menuPl.Cell(31, 0)
		if !ok || last.Style.BG != th.Bar {
			t.Fatalf("%s menu is not full width: %#v", name, last.Style)
		}

		_, statusPl := openPlane(t, 32, 1)
		status, err := NewStatusBar(statusPl, th, BarOptions{Left: "ready", Right: "Ctrl+P"})
		if err != nil {
			t.Fatal(err)
		}
		status.Draw()
		srow := planeRow(statusPl, 0)
		if !strings.Contains(srow, "ready") || strings.Contains(srow, "tokyo-night") {
			t.Fatalf("%s status %q", name, srow)
		}
		sc, ok := statusPl.Cell(0, 0)
		if !ok || sc.Style.BG != th.StatusBG || sc.Style.FG != th.StatusFG {
			t.Fatalf("%s status style %#v", name, sc.Style)
		}
	}
}

func TestProgressCheckListAndButtonsDrawThemed(t *testing.T) {
	th := theme.TokyoNight()
	_, progPl := openPlane(t, 20, 1)
	prog, err := NewProgressBar(progPl, th, ProgressBarOptions{ShowPercent: true, Status: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	prog.Set(0.5)
	prog.Draw()
	filled, ok := progPl.Cell(0, 0)
	if !ok || filled.Style.BG != th.Green {
		t.Fatalf("filled %#v", filled.Style)
	}
	empty, ok := progPl.Cell(19, 0)
	if !ok || empty.Style.FG != th.Muted {
		t.Fatalf("empty %#v", empty.Style)
	}

	_, listPl := openPlane(t, 24, 4)
	list, err := NewCheckList(listPl, th, CheckListOptions{
		Focused: true,
		Items:   []CheckItem{{Label: "nes", Checked: true}, {Label: "snes"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	list.Draw()
	row, ok := listPl.Cell(0, 0)
	if !ok || row.Style != th.Styles().Selected {
		t.Fatalf("focused row %#v", row.Style)
	}
	if !strings.Contains(planeText(listPl), "[x] nes") {
		t.Fatalf("checklist\n%s", planeText(listPl))
	}

	_, btnPl := openPlane(t, 32, 1)
	buttons, err := NewButtonBar(btnPl, th, ButtonBarOptions{
		Focused: true,
		Buttons: []Button{{Label: "Apply"}, {Label: "Reset"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	buttons.Draw()
	btn, ok := btnPl.Cell(0, 0)
	if !ok || btn.Style != th.Styles().Selected {
		t.Fatalf("focused button %#v", btn.Style)
	}
}

func TestNilConstructors(t *testing.T) {
	th := theme.TokyoNight()
	if _, err := NewPanel(nil, th, PanelOptions{}); err == nil {
		t.Fatal("nil panel plane")
	}
	if _, err := NewMenuBar(nil, th, BarOptions{}); err == nil {
		t.Fatal("nil menu plane")
	}
	if _, err := NewModal(nil, th, ModalOptions{}); err == nil {
		t.Fatal("nil modal screen")
	}
}

func TestModalThemedDrawAndResizeSafeRemount(t *testing.T) {
	th := theme.TokyoNight()
	scr := openScreen(t, 40, 12)
	modal, err := NewModal(scr, th, ModalOptions{Title: "Confirm", Width: 20, Height: 8})
	if err != nil {
		t.Fatal(err)
	}
	if modal.Visible() || modal.Plane() != nil {
		t.Fatal("starts hidden")
	}
	modal.Draw()
	if modal.Plane() != nil {
		t.Fatal("draw created a plane")
	}
	modal.Show()
	modal.Draw()
	first := modal.Plane()
	if first == nil || modal.InnerPlane() == nil {
		t.Fatal("show")
	}
	text := planeText(first)
	if !strings.Contains(text, "Confirm") {
		t.Fatalf("title\n%s", text)
	}
	if strings.Contains(text, th.Name) {
		t.Fatal("modal drew the theme name")
	}
	corner, ok := first.Cell(0, 0)
	if !ok || corner.Style.FG != th.Accent || corner.Style.BG != th.PaletteBG {
		t.Fatalf("themed modal border %#v", corner.Style)
	}
	inner, ok := first.Cell(2, 2)
	if !ok || inner.Style.BG != th.PaletteBG {
		t.Fatalf("modal fill %#v", inner.Style)
	}

	gen := modal.Generation()
	oldInner := modal.InnerPlane()
	modal.ResizeTo(20, 8)
	if _, ok := first.Cell(0, 0); ok {
		t.Fatal("resize left the previous plane open")
	}
	if _, ok := oldInner.Cell(0, 0); ok {
		t.Fatal("resize left the previous inner plane open")
	}
	if !modal.Visible() || modal.Plane() == nil || modal.InnerPlane() == nil {
		t.Fatal("resize hid the modal")
	}
	if modal.Generation() == gen {
		t.Fatal("resize did not remount")
	}
	modal.Draw()
	corner, ok = modal.Plane().Cell(0, 0)
	if !ok || corner.Style.BG != th.PaletteBG {
		t.Fatalf("resized modal lost theme %#v", corner.Style)
	}
	nw, nh := modal.Plane().Size()
	if nw != 20 || nh != 8 {
		t.Fatalf("resized size %dx%d", nw, nh)
	}

	modal.Hide()
	modal.ResizeTo(80, 24)
	if modal.Visible() {
		t.Fatal("hidden resize showed the modal")
	}
	for i := 0; i < 5; i++ {
		modal.Show()
		modal.Draw()
		modal.Resize()
		modal.Hide()
	}
	probe := scr.NewPlane(0, 0, 1, 1)
	if probe.Z() > 3 {
		t.Fatalf("resize leaked planes z=%d", probe.Z())
	}
	probe.Close()
}

func TestModalResizeKeepsCenter(t *testing.T) {
	scr := openScreen(t, 40, 12)
	modal, err := NewModal(scr, theme.TokyoNight(), ModalOptions{Title: "Pane", Width: 10, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	modal.Show()
	x, y := modal.Plane().Origin()
	if x != 15 || y != 4 {
		t.Fatalf("centered at %d,%d", x, y)
	}
	modal.Resize()
	x, y = modal.Plane().Origin()
	if x != 15 || y != 4 {
		t.Fatalf("recenter %d,%d", x, y)
	}
	in := modal.InnerRect()
	if in.W != 8 || in.H != 2 {
		t.Fatalf("inner %+v", in)
	}
	modal.Close()
}

func TestMenuOfferMovesActiveItem(t *testing.T) {
	_, plane := openPlane(t, 40, 1)
	menu, err := NewMenuBar(plane, theme.TokyoNight(), BarOptions{
		Items: []BarItem{{Label: "File"}, {Label: "Edit"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !menu.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRight}}) {
		t.Fatal("right")
	}
	if menu.Active() != 1 {
		t.Fatalf("active %d", menu.Active())
	}
}

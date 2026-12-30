// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package picker

import (
	"fmt"
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestOverlayDrawsThemedPanelWithoutThemeName(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Footer: "enter run  esc close", Chord: 'p'})
	p.Open()
	p.SetItems([]Item{{Option: "Join room", Desc: "Join a room"}, {Option: "Kick", Desc: "Remove a user"}})
	p.Draw()
	plane := p.Plane()
	if plane == nil {
		t.Fatal("plane")
	}
	w, h := plane.Size()
	if w != overlayWidth {
		t.Fatalf("width %d, want %d", w, overlayWidth)
	}
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cell, ok := plane.Cell(x, y)
			if !ok || cell.Text == "" {
				b.WriteByte(' ')
				continue
			}
			b.WriteString(cell.Text)
		}
		b.WriteByte('\n')
	}
	text := b.String()
	if !strings.Contains(text, "┌") || !strings.Contains(text, "Commands") {
		t.Fatalf("missing panel frame or title:\n%s", text)
	}
	if strings.Contains(strings.ToLower(text), "tokyo") {
		t.Fatalf("theme name painted:\n%s", text)
	}
	corner, ok := plane.Cell(0, 0)
	th := theme.TokyoNight()
	if !ok || corner.Style.BG != th.PaletteBG || corner.Style.FG != th.Accent {
		t.Fatalf("focused border %#v", corner.Style)
	}
}

func TestSetItemsReusesSelectorAndSelectsFirst(t *testing.T) {
	scr := openScreen(t, 80, 24, true)
	p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Chord: 'p'})
	p.Open()
	items := []Item{{Option: "alpha"}, {Option: "beta"}, {Option: "gamma"}}
	p.SetItems(items)
	p.Draw()
	sel := p.selector
	p.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyEnd}})
	p.SetItems(items[:2])
	if p.selector != sel {
		t.Fatal("SetItems rebuilt the selector")
	}
	ox, oy := p.Plane().Origin()
	p.Offer(daifuku.MouseEvent{X: ox + 3, Y: oy + 3, Button: daifuku.ButtonLeft, Action: daifuku.MousePress})
	if idx, ok := p.Selected(); !ok || idx != 0 {
		t.Fatalf("selected %d ok=%v after shrinking the list", idx, ok)
	}

	p.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyDown}})
	p.SetItems(items)
	if item, ok := sel.Selected(); !ok || item.Option != "alpha" {
		t.Fatalf("selector kept %+v, want the first item", item)
	}
	if idx, ok := p.Selected(); !ok || idx != 0 {
		t.Fatalf("selected %d ok=%v, want 0", idx, ok)
	}
}

func TestContentSitsInsideModalFrame(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Footer: "esc close", Chord: 'p'})
	p.Open()
	old := p.modal.InnerPlane()
	p.Offer(daifuku.ResizeEvent{Width: 80, Height: 24})
	if _, ok := old.Cell(0, 0); ok {
		t.Fatal("resize left the previous content plane open")
	}
	content := p.modal.InnerPlane()
	cw, ch := content.Size()
	for _, child := range []*daifuku.Plane{p.prompt, p.list, p.foot} {
		if child == nil {
			t.Fatal("missing content child")
		}
		pw, ph := child.Parent().Size()
		x, y := child.Parent().Origin()
		if pw != cw || ph != ch || x != 1 || y != 1 {
			t.Fatalf("child parent %d,%d %dx%d, want content %dx%d", x, y, pw, ph, cw, ch)
		}
	}
}

func listRows(p *daifuku.Plane) []string {
	w, h := p.Size()
	rows := make([]string, h)
	for y := range rows {
		var b strings.Builder
		for x := 0; x < w; x++ {
			cell, ok := p.Cell(x, y)
			if !ok || cell.Text == "" {
				b.WriteByte(' ')
				continue
			}
			b.WriteString(cell.Text)
		}
		rows[y] = b.String()
	}
	return rows
}

func TestListShowsTenRowsWithoutInnerBox(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Footer: "esc close", Chord: 'p'})
	p.Open()
	items := make([]Item, 12)
	for i := range items {
		items[i] = Item{Option: fmt.Sprintf("item-%02d", i)}
	}
	p.SetItems(items)
	p.Draw()
	if w, h := p.Plane().Size(); w != 52 || h != 14 {
		t.Fatalf("overlay %dx%d, want 52x14", w, h)
	}
	rows := listRows(p.list)
	if len(rows) != 10 {
		t.Fatalf("list has %d rows, want 10", len(rows))
	}
	for i, row := range rows {
		if want := items[i].Option; !strings.HasPrefix(row, want) {
			t.Fatalf("row %d = %q, want %q at the left edge", i, row, want)
		}
		if strings.ContainsAny(row, "┌┐└┘─│") {
			t.Fatalf("row %d draws an inner box: %q", i, row)
		}
	}
	p.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyEnd}})
	p.Draw()
	if last := listRows(p.list)[9]; !strings.HasPrefix(last, "item-11") {
		t.Fatalf("last row after End = %q", last)
	}

	p.SetItems(nil)
	p.Draw()
	if first := listRows(p.list)[0]; !strings.HasPrefix(first, defaultEmpty) {
		t.Fatalf("empty label row = %q", first)
	}
}

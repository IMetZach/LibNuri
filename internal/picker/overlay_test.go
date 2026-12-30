// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package picker

import (
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/theme"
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

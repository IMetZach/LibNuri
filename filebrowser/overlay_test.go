// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestOverlayDrawsThemedPanelWithoutThemeName(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	b.Draw()
	text := overlayText(b)
	if !strings.Contains(text, "┌") || !strings.Contains(text, "Files") {
		t.Fatalf("missing panel frame or title:\n%s", text)
	}
	if !strings.Contains(text, "1 home") {
		t.Fatalf("bookmarks missing:\n%s", text)
	}
	if strings.Contains(strings.ToLower(text), "tokyo") {
		t.Fatalf("theme name painted:\n%s", text)
	}
}

func TestResizeKeepsHighlightInsideModalFrame(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	if w, h := b.Plane().Size(); w != 64 || h != 18 {
		t.Fatalf("overlay %dx%d, want 64x18", w, h)
	}
	for _, name := range []string{"..", "sub", "note.txt"} {
		focusName(t, b, name)
		old := b.modal.InnerPlane()
		b.Offer(daifuku.ResizeEvent{Width: 80, Height: 24})
		if _, ok := old.Cell(0, 0); ok {
			t.Fatal("resize left the previous content plane open")
		}
		if e, ok := b.Selected(); !ok || e.Name != name {
			t.Fatalf("highlight %q after resize, want %q", e.Name, name)
		}
		cw, ch := b.modal.InnerPlane().Size()
		for _, child := range []*daifuku.Plane{b.marks, b.list, b.foot} {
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
}

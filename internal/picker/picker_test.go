// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package picker

import (
	"bytes"
	"os"
	"testing"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestOverlayUsesPaletteBackground(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Footer: "enter run  esc close", Chord: 'p'})
	p.Open()
	p.SetItems([]Item{{Option: "Kick", Desc: "Remove a user"}})
	p.Draw()

	plane := p.Plane()
	if plane == nil {
		t.Fatal("open picker has no plane")
	}
	cell, ok := plane.Cell(0, 0)
	if !ok {
		t.Fatal("missing overlay cell")
	}
	want := theme.TokyoNight().PaletteBG
	if cell.Style.BG != want {
		t.Fatalf("overlay bg %#v, want palette bg %#v", cell.Style.BG, want)
	}
	if cell.Style == (daifuku.Style{}) {
		t.Fatal("overlay cell used the zero style")
	}
}

func TestTinyAndRegularSizesDoNotPanic(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {8, 6}, {80, 24}} {
		scr := openScreen(t, size[0], size[1], false)
		p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Footer: "enter run  esc close", Chord: 'p'})
		p.Open()
		p.SetItems([]Item{{Option: "Kick"}})
		p.Draw()
		if res := p.Offer(daifuku.ResizeEvent{Width: size[0], Height: size[1]}); res.Consumed {
			t.Fatalf("%dx%d: resize was consumed", size[0], size[1])
		}
		p.Draw()
		if p.Plane() == nil {
			t.Fatalf("%dx%d: plane missing after resize", size[0], size[1])
		}
	}
}

func TestClosedPlaneLeavesNoOverlay(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Commands", Chord: 'p'})
	p.Open()
	p.Draw()
	if p.Plane() == nil {
		t.Fatal("expected plane")
	}
	p.Close()
	if p.Plane() != nil {
		t.Fatal("closed picker kept its plane")
	}
	p.Draw()
}

func TestSelectKeepsHighlightAcrossRebuild(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Jump", Footer: "enter jump  esc close", Chord: 'k'})
	p.Open()
	p.SetItems([]Item{{Option: "Lobby"}, {Option: "Random"}})
	p.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyDown}})
	idx, ok := p.Selected()
	if !ok || idx != 1 {
		t.Fatalf("after down: %d ok=%v", idx, ok)
	}
	p.Select(1)
	idx, ok = p.Selected()
	if !ok || idx != 1 {
		t.Fatalf("after select: %d ok=%v", idx, ok)
	}
}

func TestCtrlKClosesChordAndDoesNotReachReader(t *testing.T) {
	scr := openScreen(t, 80, 24, false)
	p := New(scr, theme.TokyoNight(), Options{Title: "Jump", Chord: 'k'})
	p.Open()
	p.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: 'a'}})
	if p.Query() != "a" {
		t.Fatalf("query %q", p.Query())
	}
	res := p.Offer(ctrl('k'))
	if !res.Consumed || !res.Dismiss || p.IsOpen() {
		t.Fatalf("Ctrl+K: %+v open=%v", res, p.IsOpen())
	}
}

func TestNilScreenIsInert(t *testing.T) {
	p := New(nil, theme.TokyoNight(), Options{Title: "Commands", Chord: 'p'})
	p.Open()
	p.Draw()
	if p.Offer(ctrl('p')).Consumed {
		t.Fatal("nil screen consumed Ctrl+P")
	}
	if p.IsOpen() {
		t.Fatal("nil screen opened")
	}
}

func openScreen(t *testing.T, w, h int, mouse bool) *daifuku.Screen {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pr.Close()
		pw.Close()
	})
	opts := []daifuku.Option{
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(w, h),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
	}
	if mouse {
		opts = append(opts, daifuku.WithMouse(daifuku.MouseButtons))
	}
	scr, err := daifuku.Open(opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { scr.Close() })
	return scr
}

func ctrl(r rune) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r, Mod: daifuku.ModCtrl}}
}

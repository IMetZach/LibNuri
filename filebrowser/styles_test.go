// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"testing"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

func TestTokyoNightStyleMapping(t *testing.T) {
	for _, name := range []string{theme.Default, "tokyo-night-storm", "tokyo-night-light"} {
		th, ok := theme.Builtin(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		inline := Styles(th)
		overlay := OverlayStyles(th)
		assertMapped(t, name+" inline", inline, th, th.Background, th.Styles().Selected)
		assertMapped(t, name+" overlay", overlay, th, th.PaletteBG, th.Styles().PaletteSelected)
	}

	night := theme.TokyoNight()
	got := Styles(night)
	if got.Body.FG != rgb(0xa9, 0xb1, 0xd6) || got.Body.BG != rgb(0x1a, 0x1b, 0x26) {
		t.Fatalf("night Body fg %#v bg %#v", got.Body.FG, got.Body.BG)
	}
	if got.Focus.FG != rgb(0xc0, 0xca, 0xf5) || got.Focus.BG != rgb(0x28, 0x34, 0x4a) {
		t.Fatalf("night Focus fg %#v bg %#v", got.Focus.FG, got.Focus.BG)
	}
	if got.Path.FG != rgb(0xc0, 0xca, 0xf5) || got.Path.Attr&daifuku.Bold == 0 {
		t.Fatalf("night Path %#v", got.Path)
	}
	if got.Directory.FG != rgb(0x7a, 0xa2, 0xf7) {
		t.Fatalf("night Directory %#v", got.Directory)
	}
	if got.Error.FG != rgb(0xf7, 0x76, 0x8e) {
		t.Fatalf("night Error %#v", got.Error)
	}
	if got.FilterLine.FG != rgb(0x2a, 0xc3, 0xde) {
		t.Fatalf("night FilterLine %#v", got.FilterLine)
	}
	if got.Meta.FG != rgb(0x56, 0x5f, 0x89) {
		t.Fatalf("night Meta %#v", got.Meta)
	}

	light, _ := theme.Builtin("tokyo-night-light")
	ls := Styles(light)
	if ls.Focus.FG != light.Foreground || ls.Focus.BG != light.Blue {
		t.Fatalf("light Focus fg %#v bg %#v", ls.Focus.FG, ls.Focus.BG)
	}
	if ls.Body.BG != rgb(0xe6, 0xe7, 0xed) {
		t.Fatalf("light Body bg %#v", ls.Body.BG)
	}

	storm, _ := theme.Builtin("tokyo-night-storm")
	if Styles(storm).Body.BG != rgb(0x24, 0x28, 0x3b) {
		t.Fatalf("storm Body bg %#v", Styles(storm).Body.BG)
	}
}

func TestEmptyThemeUsesTokyoNight(t *testing.T) {
	got := Styles(theme.Theme{})
	want := Styles(theme.TokyoNight())
	if got.Body != want.Body || got.Focus != want.Focus || got.Path != want.Path {
		t.Fatalf("zero theme mapped %#v, want tokyo-night %#v", got, want)
	}
}

func TestInlineDrawUsesTokyoNightBackground(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 10, false)
	b := NewInline(plane, Files().withRoot(dir))
	b.Open()
	b.Draw()
	cell, ok := plane.Cell(0, 0)
	if !ok {
		t.Fatal("missing path cell")
	}
	th := theme.TokyoNight()
	if cell.Style.BG != th.Background {
		t.Fatalf("inline bg %#v, want %#v", cell.Style.BG, th.Background)
	}
	if cell.Style.FG != th.Bright {
		t.Fatalf("path fg %#v, want bright %#v", cell.Style.FG, th.Bright)
	}
	if cell.Style == (daifuku.Style{}) {
		t.Fatal("zero style")
	}
}

func TestOverlayDrawUsesPaletteBackground(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	b.Draw()
	plane := b.Plane()
	if plane == nil {
		t.Fatal("missing overlay plane")
	}
	cell, ok := plane.Cell(0, 0)
	if !ok {
		t.Fatal("missing overlay cell")
	}
	want := theme.TokyoNight().PaletteBG
	if cell.Style.BG != want {
		t.Fatalf("overlay bg %#v, want %#v", cell.Style.BG, want)
	}
	if cell.Style == (daifuku.Style{}) {
		t.Fatal("zero style")
	}
}

func assertMapped(t *testing.T, label string, got widgets.FileBrowserOptions, th theme.Theme, bg daifuku.Color, focus daifuku.Style) {
	t.Helper()
	if got.Body.FG != th.Foreground || got.Body.BG != bg {
		t.Errorf("%s Body %#v", label, got.Body)
	}
	if got.Focus != focus {
		t.Errorf("%s Focus %#v, want %#v", label, got.Focus, focus)
	}
	if got.Path.FG != th.Bright || got.Path.BG != bg || got.Path.Attr&daifuku.Bold == 0 {
		t.Errorf("%s Path %#v", label, got.Path)
	}
	if got.Directory.FG != th.Blue || got.Directory.BG != bg {
		t.Errorf("%s Directory %#v", label, got.Directory)
	}
	if got.File.FG != th.Foreground || got.File.BG != bg {
		t.Errorf("%s File %#v", label, got.File)
	}
	if got.Error.FG != th.Red || got.Error.BG != bg {
		t.Errorf("%s Error %#v", label, got.Error)
	}
	if got.FilterLine.FG != th.Cyan || got.FilterLine.BG != bg {
		t.Errorf("%s FilterLine %#v", label, got.FilterLine)
	}
	if got.Meta.FG != th.Muted || got.Meta.BG != bg {
		t.Errorf("%s Meta %#v", label, got.Meta)
	}
	for _, st := range []daifuku.Style{got.Body, got.Focus, got.Path, got.Directory, got.File, got.Error, got.FilterLine, got.Meta} {
		if st == (daifuku.Style{}) {
			t.Errorf("%s left a zero style", label)
		}
	}
}

func rgb(r, g, b uint8) daifuku.Color {
	return daifuku.RGB(r, g, b)
}

func (o Options) withRoot(root string) Options {
	o.Root = root
	o.Theme = theme.TokyoNight()
	return o
}

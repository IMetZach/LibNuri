// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package palette

import (
	"bytes"
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/command"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestClosedIgnoresQAndOpensOnCtrlP(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	if p.Offer(runeKey('q')) {
		t.Fatal("closed palette consumed q")
	}
	if p.IsOpen() {
		t.Fatal("q opened the palette")
	}
	if !p.Offer(ctrl('p')) {
		t.Fatal("Ctrl+P was not consumed")
	}
	if !p.IsOpen() {
		t.Fatal("Ctrl+P did not open the palette")
	}
	p.Draw()
}

func TestKickFilterEnterChoosesAndCloses(t *testing.T) {
	called := false
	reg := sampleRegistry(func(ctx context.Context) error {
		called = true
		return nil
	})
	p, _ := testPalette(t, 80, 24, reg)
	p.Offer(ctrl('p'))
	typeQuery(p, "kick")
	p.Draw()

	if !p.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	got, ok := p.Chosen()
	if !ok || got.ID != "kick" {
		t.Fatalf("chosen %+v ok=%v", got, ok)
	}
	if p.IsOpen() {
		t.Fatal("Enter left the palette open")
	}
	p.Draw()
	if called {
		t.Fatal("Handler ran during Offer or Draw")
	}
}

func TestEscapeClosesWithoutChoice(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	if !p.Offer(key(daifuku.KeyEscape)) {
		t.Fatal("Escape was not consumed")
	}
	if p.IsOpen() {
		t.Fatal("Escape left the palette open")
	}
	if _, ok := p.Chosen(); ok {
		t.Fatal("Escape recorded a choice")
	}
}

func TestSecondCtrlPClosesWithoutChoice(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	if !p.Offer(ctrl('p')) {
		t.Fatal("second Ctrl+P was not consumed")
	}
	if p.IsOpen() {
		t.Fatal("second Ctrl+P left the palette open")
	}
	if _, ok := p.Chosen(); ok {
		t.Fatal("Ctrl+P recorded a choice")
	}
}

func TestEmptyFilterEnterDoesNothing(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	typeQuery(p, "zzzz")
	p.Draw()
	if !p.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	if _, ok := p.Chosen(); ok {
		t.Fatal("Enter on an empty list recorded a choice")
	}
	if !p.IsOpen() {
		t.Fatal("Enter on an empty list closed the palette")
	}
}

func TestDescriptionOnlyMatchAppears(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	typeQuery(p, "alias")
	p.Draw()
	if !p.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	got, ok := p.Chosen()
	if !ok || got.ID != "join" {
		t.Fatalf("description match chosen %+v ok=%v", got, ok)
	}
}

func TestOpenConsumesUnknownKeys(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	if !p.Offer(runeKey('q')) {
		t.Fatal("open palette did not consume q")
	}
	if !p.IsOpen() {
		t.Fatal("q closed the palette")
	}
}

func TestResizeReturnsFalseAndRecenters(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {8, 6}, {80, 24}} {
		p, scr := testPalette(t, size[0], size[1], sampleRegistry(nil))
		p.Offer(ctrl('p'))
		p.Draw()
		if p.Offer(daifuku.ResizeEvent{Width: size[0], Height: size[1]}) {
			t.Fatalf("%dx%d: resize was consumed", size[0], size[1])
		}
		p.Draw()
		if size[0] == 80 && size[1] == 24 {
			plane := p.pick.Plane()
			if plane == nil {
				t.Fatal("missing plane")
			}
			x, y := plane.Origin()
			w, h := plane.Size()
			sw, sh := scr.Size()
			if w != 52 {
				t.Fatalf("width %d, want 52", w)
			}
			if x != (sw-w)/2 || y != (sh-h)/2 {
				t.Fatalf("origin %d,%d not centered on %dx%d overlay %dx%d", x, y, sw, sh, w, h)
			}
		}
	}
}

func TestThemeCellUsesTokyoNightPalette(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	p.Draw()
	plane := p.pick.Plane()
	if plane == nil {
		t.Fatal("missing plane")
	}
	cell, ok := plane.Cell(1, 0)
	if !ok {
		t.Fatal("missing prompt cell")
	}
	th := theme.TokyoNight()
	if cell.Style.BG != th.PaletteBG && cell.Style.BG != th.Background {
		t.Fatalf("bg %#v, want palette %#v or background %#v", cell.Style.BG, th.PaletteBG, th.Background)
	}
	if cell.Style == (daifuku.Style{}) {
		t.Fatal("zero style")
	}
}

func TestNilScreenOrRegistryIsInert(t *testing.T) {
	reg := sampleRegistry(nil)
	th := theme.TokyoNight()
	for _, p := range []*Palette{
		New(nil, reg, th),
		New(openScreen(t, 80, 24), nil, th),
		nil,
	} {
		p.Open()
		p.Draw()
		if p.Offer(ctrl('p')) {
			t.Fatal("inert palette consumed Ctrl+P")
		}
		if p.IsOpen() {
			t.Fatal("inert palette opened")
		}
		p.Close()
		if _, ok := p.Chosen(); ok {
			t.Fatal("inert palette chose a command")
		}
	}
}

func TestSetThemeRestylesOpenOverlay(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	typeQuery(p, "kick")
	light, _ := theme.Builtin("tokyo-night-light")
	p.SetTheme(light)
	p.Draw()
	plane := p.pick.Plane()
	if plane == nil {
		t.Fatal("missing plane")
	}
	cell, ok := plane.Cell(0, 0)
	if !ok || cell.Style.BG != light.PaletteBG {
		t.Fatalf("light palette bg %#v", cell.Style)
	}
	p.Offer(key(daifuku.KeyEnter))
	got, ok := p.Chosen()
	if !ok || got.ID != "kick" {
		t.Fatalf("query lost across SetTheme: %+v ok=%v", got, ok)
	}
}

func TestSetTitle(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.SetTitle("NuriX Palette")
	p.Offer(ctrl('p'))
	p.Draw()
	if p.pick.Plane() == nil {
		t.Fatal("missing plane")
	}
}

func TestCommandHasNoDaifukuImport(t *testing.T) {
	path := filepath.Join("..", "command", "command.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range f.Imports {
		name := strings.Trim(imp.Path.Value, `"`)
		if strings.Contains(name, "daifuku") || strings.Contains(name, "bubbletea") || strings.Contains(name, "lipgloss") {
			t.Fatalf("command imports %s", name)
		}
	}
}

func TestArrowsMoveSelection(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	p.Offer(key(daifuku.KeyDown))
	p.Offer(key(daifuku.KeyEnter))
	got, ok := p.Chosen()
	if !ok || got.ID != "kick" {
		t.Fatalf("down then enter: %+v ok=%v", got, ok)
	}
}

func TestPasteFiltersQuery(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	if !p.Offer(daifuku.PasteEvent{Text: "kick"}) {
		t.Fatal("paste was not consumed")
	}
	p.Offer(key(daifuku.KeyEnter))
	got, ok := p.Chosen()
	if !ok || got.ID != "kick" {
		t.Fatalf("paste chosen %+v ok=%v", got, ok)
	}
}

func TestMouseIgnoredWhenTrackingOff(t *testing.T) {
	p, _ := testPalette(t, 80, 24, sampleRegistry(nil))
	p.Offer(ctrl('p'))
	p.Draw()
	if p.Offer(daifuku.MouseEvent{X: 0, Y: 0, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("mouse event consumed while tracking is off")
	}
	if !p.IsOpen() {
		t.Fatal("mouse closed the palette while tracking is off")
	}
}

func TestMouseClickOutsideCloses(t *testing.T) {
	scr := openScreenMouse(t, 80, 24)
	p := New(scr, sampleRegistry(nil), theme.TokyoNight())
	p.Offer(ctrl('p'))
	p.Draw()
	if !p.Offer(daifuku.MouseEvent{X: 0, Y: 0, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("outside click was not consumed")
	}
	if p.IsOpen() {
		t.Fatal("outside click left the palette open")
	}
	if _, ok := p.Chosen(); ok {
		t.Fatal("outside click recorded a choice")
	}
}

func TestMouseClickSelectsRow(t *testing.T) {
	scr := openScreenMouse(t, 80, 24)
	p := New(scr, sampleRegistry(nil), theme.TokyoNight())
	p.Offer(ctrl('p'))
	p.Draw()
	plane := p.pick.Plane()
	if plane == nil {
		t.Fatal("missing plane")
	}
	ox, oy := plane.Origin()
	// Row 0 is the panel border, row 1 the prompt, row 2 the top of the
	// selector box, row 3 the first command, and row 4 the second.
	click := daifuku.MouseEvent{X: ox + 3, Y: oy + 4, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}
	if !p.Offer(click) {
		t.Fatal("row click was not consumed")
	}
	p.Offer(key(daifuku.KeyEnter))
	got, ok := p.Chosen()
	if !ok || got.ID != "kick" {
		t.Fatalf("click chosen %+v ok=%v", got, ok)
	}
}

func sampleRegistry(handler func(context.Context) error) *command.Registry {
	reg := command.NewRegistry()
	reg.Register(command.Command{ID: "join", Title: "Join room", Description: "Join a room by id or alias", Handler: handler})
	reg.Register(command.Command{ID: "kick", Title: "Kick", Description: "Remove a user from the open room", Handler: handler})
	return reg
}

func testPalette(t *testing.T, w, h int, reg *command.Registry) (*Palette, *daifuku.Screen) {
	t.Helper()
	scr := openScreen(t, w, h)
	return New(scr, reg, theme.TokyoNight()), scr
}

func openScreen(t *testing.T, w, h int) *daifuku.Screen {
	t.Helper()
	return openScreenOpts(t, w, h, false)
}

func openScreenMouse(t *testing.T, w, h int) *daifuku.Screen {
	t.Helper()
	return openScreenOpts(t, w, h, true)
}

func openScreenOpts(t *testing.T, w, h int, mouse bool) *daifuku.Screen {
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

func typeQuery(p *Palette, q string) {
	for _, r := range q {
		p.Offer(runeKey(r))
	}
}

func runeKey(r rune) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r}}
}

func ctrl(r rune) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r, Mod: daifuku.ModCtrl}}
}

func key(c daifuku.KeyCode) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: c}}
}

func TestTypingSelectsTopMatch(t *testing.T) {
	reg := sampleRegistry(nil)
	p, _ := testPalette(t, 80, 24, reg)
	p.Offer(ctrl('p'))
	matches := reg.Filter("r")
	if len(matches) != 2 {
		t.Fatalf("want both commands to match, got %d", len(matches))
	}
	if p.cmds[0].ID == matches[0].ID {
		p.Offer(key(daifuku.KeyDown))
	}
	typeQuery(p, "r")
	p.Offer(key(daifuku.KeyEnter))
	got, ok := p.Chosen()
	if !ok || got.ID != matches[0].ID {
		t.Fatalf("chosen %+v ok=%v, want top match %s", got, ok, matches[0].ID)
	}
}

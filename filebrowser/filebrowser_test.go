// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/command"
	"github.com/IMetZach/LibNuri/palette"
	"github.com/IMetZach/LibNuri/switcher"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestInlineLifecycle(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)
	b := NewInline(plane, Files().withRoot(dir))
	if b.IsOpen() {
		t.Fatal("new inline picker started open")
	}
	if b.Offer(runeKey('j')) {
		t.Fatal("closed inline consumed j")
	}
	b.Draw()
	if strings.Contains(planeText(plane), "note.txt") {
		t.Fatal("closed inline drew a listing")
	}

	b.Open()
	if !b.IsOpen() {
		t.Fatal("Open left the inline picker closed")
	}
	b.Draw()
	if !strings.Contains(planeText(plane), "note.txt") {
		t.Fatalf("inline listing\n%s", planeText(plane))
	}

	focusName(t, b, "note.txt")
	if !b.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	path, confirmed, done := b.Result()
	if !done || !confirmed || filepath.Base(path) != "note.txt" {
		t.Fatalf("inline confirm %s %v %v", path, confirmed, done)
	}
	if !b.IsOpen() {
		t.Fatal("inline confirm closed the picker")
	}

	b.Close()
	if b.IsOpen() {
		t.Fatal("Close left the inline picker open")
	}
	if b.Offer(key(daifuku.KeyDown)) {
		t.Fatal("closed inline consumed Down")
	}

	b.Reset()
	b.Open()
	if _, _, done := b.Result(); done {
		t.Fatal("Open left Result done")
	}
}

func TestOverlayLifecycleEscapeAndConfirm(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	if b.IsOpen() {
		t.Fatal("new overlay started open")
	}
	if b.Offer(runeKey('q')) {
		t.Fatal("closed overlay consumed q")
	}
	if b.Offer(ctrl('p')) || b.Offer(ctrl('k')) {
		t.Fatal("closed overlay consumed a suite chord")
	}

	b.Open()
	b.Draw()
	if !b.IsOpen() || b.Plane() == nil {
		t.Fatal("Open did not mount the overlay")
	}
	if !strings.Contains(overlayText(b), "note.txt") {
		t.Fatalf("overlay listing\n%s", overlayText(b))
	}
	x, y := b.Plane().Origin()
	w, h := b.Plane().Size()
	if w != overlayWidth {
		t.Fatalf("width %d, want %d", w, overlayWidth)
	}
	sw, sh := scr.Size()
	if x != (sw-w)/2 || y != (sh-h)/2 {
		t.Fatalf("origin %d,%d not centered", x, y)
	}

	if !b.Offer(key(daifuku.KeyEscape)) {
		t.Fatal("Escape was not consumed")
	}
	if b.IsOpen() {
		t.Fatal("Escape left the overlay open")
	}
	path, confirmed, done := b.Result()
	if !done || confirmed || path != "" {
		t.Fatalf("escape result %s %v %v", path, confirmed, done)
	}
	if b.Plane() != nil {
		t.Fatal("closed overlay kept its plane")
	}

	b.Open()
	focusName(t, b, "note.txt")
	if !b.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	path, confirmed, done = b.Result()
	if !done || !confirmed || filepath.Base(path) != "note.txt" {
		t.Fatalf("overlay confirm %s %v %v", path, confirmed, done)
	}
	if b.IsOpen() {
		t.Fatal("confirm left the overlay open")
	}
}

func TestOverlayEscapeClearsFilterFirst(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	b.Offer(runeKey('/'))
	b.Offer(runeKey('n'))
	if b.Query() != "n" {
		t.Fatalf("query %q", b.Query())
	}
	b.Offer(key(daifuku.KeyEscape))
	if b.Query() != "" {
		t.Fatal("escape should clear the query first")
	}
	if !b.IsOpen() {
		t.Fatal("clearing the filter closed the overlay")
	}
	if _, _, done := b.Result(); done {
		t.Fatal("clearing the filter cancelled the picker")
	}
}

func TestOverlayConsumesSuiteChordsAndFocus(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	p := palette.New(scr, paletteRegistry(), theme.TokyoNight())
	s := switcher.New(scr, theme.TokyoNight())
	b.Open()

	if !b.Offer(ctrl('p')) {
		t.Fatal("open overlay did not consume Ctrl+P")
	}
	if !b.Offer(ctrl('k')) {
		t.Fatal("open overlay did not consume Ctrl+K")
	}
	if !b.Offer(runeKey('q')) {
		t.Fatal("open overlay did not consume q")
	}
	if !b.IsOpen() {
		t.Fatal("suite chord closed the overlay")
	}
	if p.IsOpen() || s.IsOpen() {
		t.Fatal("palette or switcher opened under the file browser")
	}
	if !b.Offer(daifuku.FocusEvent{Focused: false}) {
		t.Fatal("open overlay did not consume FocusEvent")
	}
}

func TestClosedOverlayLetsPaletteAndSwitcherOpen(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	p := palette.New(scr, paletteRegistry(), theme.TokyoNight())
	s := switcher.New(scr, theme.TokyoNight())

	if b.Offer(ctrl('p')) {
		t.Fatal("closed file browser consumed Ctrl+P")
	}
	if !p.Offer(ctrl('p')) || !p.IsOpen() {
		t.Fatal("palette did not open")
	}
	p.Close()

	if b.Offer(ctrl('k')) {
		t.Fatal("closed file browser consumed Ctrl+K")
	}
	if !s.Offer(ctrl('k')) || !s.IsOpen() {
		t.Fatal("switcher did not open")
	}
}

func TestResizeReturnsFalseAndRecenters(t *testing.T) {
	dir := testDir(t)
	for _, size := range [][2]int{{1, 1}, {8, 6}, {80, 24}} {
		scr := openScreen(t, size[0], size[1])
		b := NewOverlay(scr, Files().withRoot(dir))
		b.Open()
		b.Draw()
		if b.Offer(daifuku.ResizeEvent{Width: size[0], Height: size[1]}) {
			t.Fatalf("%dx%d: resize was consumed", size[0], size[1])
		}
		b.Draw()
		if b.Plane() == nil {
			t.Fatalf("%dx%d: plane missing after resize", size[0], size[1])
		}
	}

	scr := openScreen(t, 80, 24)
	inline := NewInline(scr.NewPlane(0, 0, 80, 24), Files().withRoot(dir))
	inline.Open()
	inline.Draw()
	if inline.Offer(daifuku.ResizeEvent{Width: 80, Height: 24}) {
		t.Fatal("inline resize was consumed")
	}
}

func TestEventForwardingMovesAndFilters(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)
	b := NewInline(plane, Files().withRoot(dir))
	b.Open()
	b.Offer(key(daifuku.KeyHome))
	if e, _ := b.Selected(); e.Name != ".." {
		t.Fatalf("home %s", e.Name)
	}
	if !b.Offer(runeKey('j')) {
		t.Fatal("j was not forwarded")
	}
	if e, _ := b.Selected(); e.Name != "sub" {
		t.Fatalf("j %s", e.Name)
	}
	if !b.Offer(key(daifuku.KeyRight)) {
		t.Fatal("Right was not forwarded")
	}
	if filepath.Base(b.Path()) != "sub" {
		t.Fatalf("entered %s", b.Path())
	}
	b.Offer(key(daifuku.KeyLeft))
	if b.Path() != dir {
		t.Fatalf("parent %s", b.Path())
	}

	if b.Offer(runeKey('x')) {
		t.Fatal("plain letter consumed outside the filter")
	}
	if !b.Offer(runeKey('/')) || !b.Filtering() {
		t.Fatal("slash")
	}
	b.Offer(runeKey('k'))
	b.Offer(runeKey('e'))
	if b.Query() != "ke" {
		t.Fatalf("query %q", b.Query())
	}
	b.Offer(key(daifuku.KeyEnter))
	if b.Filtering() || b.Query() != "ke" {
		t.Fatalf("filter closed query %q", b.Query())
	}
	b.Draw()
	text := planeText(plane)
	if !strings.Contains(text, "keep.go") || strings.Contains(text, "note.txt") {
		t.Fatalf("live filter\n%s", text)
	}
}

func TestMouseIgnoredWhenTrackingOff(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)
	b := NewInline(plane, Files().withRoot(dir))
	b.Open()
	b.Draw()
	before, _ := b.Selected()
	if b.Offer(daifuku.MouseEvent{X: 1, Y: 2, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("inline mouse handled while tracking is off")
	}
	after, _ := b.Selected()
	if before.Name != after.Name {
		t.Fatal("click moved the highlight")
	}

	scr := openScreen(t, 80, 24)
	ov := NewOverlay(scr, Files().withRoot(dir))
	ov.Open()
	ov.Draw()
	if ov.Offer(daifuku.MouseEvent{X: 0, Y: 0, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("overlay mouse handled while tracking is off")
	}
	if !ov.IsOpen() {
		t.Fatal("mouse closed the overlay while tracking is off")
	}
}

func TestMouseClickOutsideClosesOverlay(t *testing.T) {
	dir := testDir(t)
	scr := openScreenMouse(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	b.Draw()
	if !b.Offer(daifuku.MouseEvent{X: 0, Y: 0, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("outside click was not consumed")
	}
	if b.IsOpen() {
		t.Fatal("outside click left the overlay open")
	}
	if _, confirmed, done := b.Result(); !done || confirmed {
		t.Fatal("outside click did not cancel")
	}
}

func TestMouseForwardedWhenTrackingOn(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, true)
	b := NewInline(plane, Files().withRoot(dir))
	b.Open()
	b.Draw()
	// Path is row 0; ".." is row 1; "sub" is row 2.
	if !b.Offer(daifuku.MouseEvent{X: 2, Y: 2, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("click")
	}
	if e, _ := b.Selected(); e.Name != "sub" {
		t.Fatalf("click selected %s", e.Name)
	}
}

func TestNilPlaneAndScreenAreInert(t *testing.T) {
	for _, b := range []*Browser{
		NewInline(nil, Files()),
		NewOverlay(nil, Files()),
		nil,
	} {
		b.Open()
		b.Draw()
		if b.Offer(ctrl('p')) || b.Offer(key(daifuku.KeyEnter)) {
			t.Fatal("inert browser consumed an event")
		}
		if b.IsOpen() {
			t.Fatal("inert browser opened")
		}
		b.Close()
		if _, _, done := b.Result(); done {
			t.Fatal("inert browser finished")
		}
	}
}

func TestSetTitle(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.SetTitle("NuriX Upload")
	b.Open()
	b.Draw()
	if !strings.Contains(overlayText(b), "NuriX Upload") {
		t.Fatalf("title\n%s", overlayText(b))
	}
}

func paletteRegistry() *command.Registry {
	reg := command.NewRegistry()
	reg.Register(command.Command{ID: "join", Title: "Join room"})
	return reg
}

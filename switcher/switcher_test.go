// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package switcher

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/command"
	"github.com/IMetZach/LibNuri/palette"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

func TestClosedIgnoresQAndCtrlPAndOpensOnCtrlK(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	if s.Offer(runeKey('q')) {
		t.Fatal("closed switcher consumed q")
	}
	if s.Offer(ctrl('p')) {
		t.Fatal("Ctrl+P opened or was consumed by the switcher")
	}
	if s.IsOpen() {
		t.Fatal("Ctrl+P opened the switcher")
	}
	if !s.Offer(ctrl('k')) {
		t.Fatal("Ctrl+K was not consumed")
	}
	if !s.IsOpen() {
		t.Fatal("Ctrl+K did not open the switcher")
	}
	s.Draw()
}

func TestFilterByTitleAndAlias(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "random")
	s.Draw()
	if !s.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("title filter chosen %+v ok=%v", got, ok)
	}

	s, _ = testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "entrance")
	s.Offer(key(daifuku.KeyEnter))
	got, ok = s.Chosen()
	if !ok || got.ID != "lobby" {
		t.Fatalf("alias filter chosen %+v ok=%v", got, ok)
	}
}

func TestEmptyQueryKeepsInputOrder(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "lobby" {
		t.Fatalf("first item %+v ok=%v", got, ok)
	}

	s, _ = testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Offer(key(daifuku.KeyDown))
	s.Offer(key(daifuku.KeyEnter))
	got, ok = s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("second item %+v ok=%v", got, ok)
	}
}

func TestSetItemsCopiesAliases(t *testing.T) {
	aliases := []string{"entrance"}
	items := []Item{{ID: "lobby", Title: "Lobby", Aliases: aliases}}
	s, _ := testSwitcher(t, 80, 24, items)
	aliases[0] = "mutated"
	aliases = append(aliases, "extra")
	items[0].Title = "Changed"
	items[0].ID = "changed"

	s.Offer(ctrl('k'))
	typeQuery(s, "entrance")
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "lobby" || got.Title != "Lobby" {
		t.Fatalf("chosen %+v ok=%v", got, ok)
	}
	if !slices.Equal(got.Aliases, []string{"entrance"}) {
		t.Fatalf("aliases %v", got.Aliases)
	}
	got.Aliases[0] = "from-chosen"
	again, ok := s.Chosen()
	if !ok || !slices.Equal(again.Aliases, []string{"entrance"}) {
		t.Fatalf("chosen aliases leaked: %v", again.Aliases)
	}
}

func TestEnterRecordsItemAndCloses(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "random")
	if !s.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("chosen %+v ok=%v", got, ok)
	}
	if s.IsOpen() {
		t.Fatal("Enter left the switcher open")
	}
}

func TestEscapeRecordsNothing(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	if !s.Offer(key(daifuku.KeyEscape)) {
		t.Fatal("Escape was not consumed")
	}
	if s.IsOpen() {
		t.Fatal("Escape left the switcher open")
	}
	if _, ok := s.Chosen(); ok {
		t.Fatal("Escape recorded a choice")
	}
}

func TestSecondCtrlKClosesWithoutChoice(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	if !s.Offer(ctrl('k')) {
		t.Fatal("second Ctrl+K was not consumed")
	}
	if s.IsOpen() {
		t.Fatal("second Ctrl+K left the switcher open")
	}
	if _, ok := s.Chosen(); ok {
		t.Fatal("Ctrl+K recorded a choice")
	}
}

func TestSetItemsWhileOpenKeepsHighlight(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Offer(key(daifuku.KeyDown))
	s.SetItems([]Item{
		{ID: "staff", Title: "Staff", Description: "Operators"},
		{ID: "lobby", Title: "Lobby", Description: "The front room", Aliases: []string{"entrance"}},
		{ID: "random", Title: "Random", Description: "Off-topic", Category: "rooms"},
	})
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("kept highlight %+v ok=%v", got, ok)
	}
}

func TestSetItemsWhileOpenHighlightsFirstWhenIDGone(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Offer(key(daifuku.KeyDown))
	s.SetItems([]Item{
		{ID: "lobby", Title: "Lobby"},
		{ID: "staff", Title: "Staff"},
	})
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "lobby" {
		t.Fatalf("missing id should highlight first: %+v ok=%v", got, ok)
	}
}

func TestSetItemsWhileOpenRefiltersCurrentQuery(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "random")
	s.SetItems([]Item{
		{ID: "lobby", Title: "Lobby"},
		{ID: "random", Title: "Random", Description: "Off-topic"},
		{ID: "staff", Title: "Staff"},
	})
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("refilter %+v ok=%v", got, ok)
	}
}

func TestEmptyFilterEnterDoesNothing(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "zzzz")
	s.Draw()
	if !s.Offer(key(daifuku.KeyEnter)) {
		t.Fatal("Enter was not consumed")
	}
	if _, ok := s.Chosen(); ok {
		t.Fatal("Enter on an empty list recorded a choice")
	}
	if !s.IsOpen() {
		t.Fatal("Enter on an empty list closed the switcher")
	}
}

func TestThemeCellUsesTokyoNightPalette(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Draw()
	plane := s.pick.Plane()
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

func TestDrawnOverlayUsesTokyoNightPaletteBackground(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Draw()
	plane := s.pick.Plane()
	if plane == nil {
		t.Fatal("missing plane")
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

func TestResizeReturnsFalseAndDoesNotPanic(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {8, 6}, {80, 24}} {
		s, scr := testSwitcher(t, size[0], size[1], sampleItems())
		s.Offer(ctrl('k'))
		s.Draw()
		if s.Offer(daifuku.ResizeEvent{Width: size[0], Height: size[1]}) {
			t.Fatalf("%dx%d: resize was consumed", size[0], size[1])
		}
		s.Draw()
		if size[0] == 80 && size[1] == 24 {
			plane := s.pick.Plane()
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

func TestOpenConsumesUnknownKeysIncludingCtrlP(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	if !s.Offer(runeKey('q')) {
		t.Fatal("open switcher did not consume q")
	}
	if !s.Offer(ctrl('p')) {
		t.Fatal("open switcher did not consume Ctrl+P")
	}
	if !s.IsOpen() {
		t.Fatal("Ctrl+P closed the switcher")
	}
}

func TestCtrlKDoesNotEditQuery(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "lob")
	if s.pick.Query() != "lob" {
		t.Fatalf("query %q", s.pick.Query())
	}
	if !s.Offer(ctrl('k')) {
		t.Fatal("Ctrl+K was not consumed")
	}
	if s.IsOpen() {
		t.Fatal("Ctrl+K left the switcher open")
	}
	s.Offer(ctrl('k'))
	if s.pick.Query() != "" {
		t.Fatalf("reopen query %q, Ctrl+K reached the reader", s.pick.Query())
	}
}

func TestPaletteOpenConsumesCtrlK(t *testing.T) {
	scr := openScreen(t, 80, 24)
	reg := command.NewRegistry()
	reg.Register(command.Command{ID: "join", Title: "Join"})
	p := palette.New(scr, reg, theme.TokyoNight())
	s := New(scr, theme.TokyoNight())
	s.SetItems(sampleItems())
	p.Offer(ctrl('p'))
	if !p.IsOpen() {
		t.Fatal("palette did not open")
	}
	if !p.Offer(ctrl('k')) {
		t.Fatal("open palette did not consume Ctrl+K")
	}
	if s.IsOpen() {
		t.Fatal("Ctrl+K opened the switcher under the palette")
	}
	if !p.IsOpen() {
		t.Fatal("Ctrl+K closed the palette")
	}
}

func TestNilScreenIsInert(t *testing.T) {
	s := New(nil, theme.TokyoNight())
	s.SetItems(sampleItems())
	s.Open()
	s.Draw()
	if s.Offer(ctrl('k')) {
		t.Fatal("inert switcher consumed Ctrl+K")
	}
	if s.IsOpen() {
		t.Fatal("inert switcher opened")
	}
	s.Close()
	if _, ok := s.Chosen(); ok {
		t.Fatal("inert switcher chose an item")
	}
	var nilSwitcher *Switcher
	nilSwitcher.Open()
	nilSwitcher.Draw()
	nilSwitcher.SetItems(sampleItems())
	if nilSwitcher.Offer(ctrl('k')) {
		t.Fatal("nil switcher consumed Ctrl+K")
	}
}

func TestSetThemeRestylesOpenOverlay(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "random")
	light, _ := theme.Builtin("tokyo-night-light")
	s.SetTheme(light)
	s.Draw()
	plane := s.pick.Plane()
	if plane == nil {
		t.Fatal("missing plane")
	}
	cell, ok := plane.Cell(0, 0)
	if !ok || cell.Style.BG != light.PaletteBG {
		t.Fatalf("light palette bg %#v", cell.Style)
	}
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("query lost across SetTheme: %+v ok=%v", got, ok)
	}
}

func TestSetTitle(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.SetTitle("NuriX Jump")
	s.Offer(ctrl('k'))
	s.Draw()
	if s.pick.Plane() == nil {
		t.Fatal("missing plane")
	}
}

func TestDescriptionAndCategoryMatch(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "topic")
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("description match %+v ok=%v", got, ok)
	}

	s, _ = testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	typeQuery(s, "rooms")
	s.Offer(key(daifuku.KeyEnter))
	got, ok = s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("category match %+v ok=%v", got, ok)
	}
}

func TestPasteFiltersQuery(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	if !s.Offer(daifuku.PasteEvent{Text: "random"}) {
		t.Fatal("paste was not consumed")
	}
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != "random" {
		t.Fatalf("paste chosen %+v ok=%v", got, ok)
	}
}

func TestMouseIgnoredWhenTrackingOff(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Draw()
	if s.Offer(daifuku.MouseEvent{X: 0, Y: 0, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("mouse event consumed while tracking is off")
	}
	if !s.IsOpen() {
		t.Fatal("mouse closed the switcher while tracking is off")
	}
}

func TestMouseClickOutsideCloses(t *testing.T) {
	scr := openScreenMouse(t, 80, 24)
	s := New(scr, theme.TokyoNight())
	s.SetItems(sampleItems())
	s.Offer(ctrl('k'))
	s.Draw()
	if !s.Offer(daifuku.MouseEvent{X: 0, Y: 0, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("outside click was not consumed")
	}
	if s.IsOpen() {
		t.Fatal("outside click left the switcher open")
	}
	if _, ok := s.Chosen(); ok {
		t.Fatal("outside click recorded a choice")
	}
}

func TestOpenClearsChosen(t *testing.T) {
	s, _ := testSwitcher(t, 80, 24, sampleItems())
	s.Offer(ctrl('k'))
	s.Offer(key(daifuku.KeyEnter))
	if _, ok := s.Chosen(); !ok {
		t.Fatal("expected a choice")
	}
	s.Open()
	if _, ok := s.Chosen(); ok {
		t.Fatal("Open left Chosen set")
	}
}

func TestSwitcherImports(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", "{{join .Imports \"\\n\"}}", ".")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	imports := strings.Split(strings.TrimSpace(string(out)), "\n")
	allowed := map[string]bool{
		"slices": true,
		"github.com/IMetZach/LibNuri/internal/picker": true,
		"github.com/IMetZach/LibNuri/theme":           true,
		"github.com/IMetZach/daifuku":                 true,
	}
	for _, imp := range imports {
		if imp == "" {
			continue
		}
		if strings.Contains(imp, "command") || strings.Contains(imp, "bubbletea") || strings.Contains(imp, "lipgloss") {
			t.Fatalf("switcher imports %s", imp)
		}
		if !allowed[imp] {
			t.Fatalf("unexpected import %s", imp)
		}
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			path := strings.Trim(spec.Path.Value, `"`)
			if strings.Contains(path, "command") || strings.Contains(path, "bubbletea") || strings.Contains(path, "lipgloss") {
				t.Fatalf("%s imports %s", name, path)
			}
		}
	}
}

func TestNoRawANSI(t *testing.T) {
	for _, dir := range []string{".", filepath.Join("..", "internal", "picker"), filepath.Join("..", "palette")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(raw, []byte("\x1b[")) || strings.Contains(string(raw), `\x1b`) {
				t.Fatalf("%s/%s writes raw ANSI", dir, name)
			}
		}
	}
}

func sampleItems() []Item {
	return []Item{
		{ID: "lobby", Title: "Lobby", Description: "The front room", Aliases: []string{"entrance"}},
		{ID: "random", Title: "Random", Description: "Off-topic", Category: "rooms"},
	}
}

func testSwitcher(t *testing.T, w, h int, items []Item) (*Switcher, *daifuku.Screen) {
	t.Helper()
	scr := openScreen(t, w, h)
	s := New(scr, theme.TokyoNight())
	s.SetItems(items)
	return s, scr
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

func typeQuery(s *Switcher, q string) {
	for _, r := range q {
		s.Offer(runeKey(r))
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
	s, _ := testSwitcher(t, 80, 24, []Item{{ID: "a1", Title: "alpha"}, {ID: "a2", Title: "alpha two"}})
	s.Offer(ctrl('k'))
	typeQuery(s, "a")
	if len(s.shown) != 2 {
		t.Fatalf("want both items to match, got %d", len(s.shown))
	}
	want, other := s.shown[0].ID, s.shown[1].ID
	s.Open()
	if s.shown[0].ID == other {
		t.Fatal("fixture should list the top match first")
	}
	s.Offer(key(daifuku.KeyDown))
	typeQuery(s, "a")
	s.Offer(key(daifuku.KeyEnter))
	got, ok := s.Chosen()
	if !ok || got.ID != want {
		t.Fatalf("chosen %+v ok=%v, want top match %s", got, ok, want)
	}
}

func TestMouseClickReachesTenthRow(t *testing.T) {
	scr := openScreenMouse(t, 80, 24)
	s := New(scr, theme.TokyoNight())
	items := make([]Item, 12)
	for i := range items {
		id := "room-" + string(rune('a'+i))
		items[i] = Item{ID: id, Title: id}
	}
	s.SetItems(items)
	s.Offer(ctrl('k'))
	s.Draw()
	ox, oy := s.pick.Plane().Origin()
	// Row 0 is the panel border and row 1 the prompt, so the tenth item
	// is on row 11.
	if !s.Offer(daifuku.MouseEvent{X: ox + 3, Y: oy + 11, Button: daifuku.ButtonLeft, Action: daifuku.MousePress}) {
		t.Fatal("row click was not consumed")
	}
	s.Offer(key(daifuku.KeyEnter))
	if got, ok := s.Chosen(); !ok || got.ID != items[9].ID {
		t.Fatalf("click chosen %+v ok=%v, want %s", got, ok, items[9].ID)
	}
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package shell

import (
	"strings"
	"testing"

	"github.com/IMetZach/LibNuri/command"
	"github.com/IMetZach/LibNuri/switcher"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/LibNuri/ui"
	"github.com/IMetZach/daifuku"
)

func TestShellLayoutBandsAndThemeColors(t *testing.T) {
	for _, name := range []string{theme.Default, "tokyo-night-storm", "tokyo-night-light"} {
		th, _ := theme.Builtin(name)
		scr := openScreen(t, 60, 20)
		reg := command.NewRegistry()
		sh := New(scr, Options{
			Theme:       th,
			Title:       "YakiPulse",
			Menu:        []ui.BarItem{{Label: "File"}, {Label: "Sort"}},
			Info:        true,
			InfoTitle:   "Summary",
			Output:      true,
			OutputTitle: "Output",
			Progress:    true,
			Registry:    reg,
		})
		t.Cleanup(sh.Close)
		sh.Status().SetLeft("ready")
		sh.Draw()

		menu := sh.Menu().Plane()
		status := sh.Status().Plane()
		mw, mh := menu.Size()
		sw, _ := status.Size()
		if mw != 60 || mh != 1 || sw != 60 {
			t.Fatalf("%s bar size menu %dx%d status w=%d", name, mw, mh, sw)
		}
		mx, my := menu.Origin()
		sx, sy := status.Origin()
		if mx != 0 || my != 0 || sx != 0 || sy != 19 {
			t.Fatalf("%s bar origin menu %d,%d status %d,%d", name, mx, my, sx, sy)
		}

		menuRow := planeRow(menu, 0)
		if !strings.Contains(menuRow, "YakiPulse") || !strings.Contains(menuRow, "File") {
			t.Fatalf("%s menu %q", name, menuRow)
		}
		header := menuRow + planeText(sh.Workspace().Plane())
		for _, banned := range []string{"tokyo-night", "tokyo-night-storm", "tokyo-night-light"} {
			if strings.Contains(header, banned) {
				t.Fatalf("%s header showed theme %q:\n%s", name, banned, header)
			}
		}

		mc, ok := menu.Cell(0, 0)
		if !ok || mc.Style.BG != th.Bar {
			t.Fatalf("%s menu bg %#v", name, mc.Style)
		}
		last, ok := menu.Cell(59, 0)
		if !ok || last.Style.BG != th.Bar {
			t.Fatalf("%s menu not full width %#v", name, last.Style)
		}
		sc, ok := status.Cell(0, 0)
		if !ok || sc.Style.BG != th.StatusBG {
			t.Fatalf("%s status bg %#v", name, sc.Style)
		}
		if sh.Main() == nil || sh.Info() == nil || sh.Output() == nil || sh.Progress() == nil {
			t.Fatalf("%s missing content planes", name)
		}
		iw, _ := sh.Info().Size()
		if iw < 50 {
			t.Fatalf("%s info inner width %d", name, iw)
		}
		if !strings.Contains(planeText(sh.Workspace().Plane()), "┌") {
			t.Fatalf("%s workspace is not framed:\n%s", name, planeText(sh.Workspace().Plane()))
		}
	}
}

func TestShellOmitsOptionalPanels(t *testing.T) {
	scr := openScreen(t, 40, 12)
	sh := New(scr, Options{Title: "YakiPulse"})
	t.Cleanup(sh.Close)
	sh.Draw()
	if sh.Info() != nil || sh.Output() != nil {
		t.Fatal("optional panels should start hidden")
	}
	if sh.Main() == nil {
		t.Fatal("main")
	}
	sh.SetInfo(true)
	sh.SetOutput(true)
	if sh.Info() == nil || sh.Output() == nil {
		t.Fatal("optional panels did not show")
	}
	sh.SetInfo(false)
	sh.SetOutput(false)
	if sh.Info() != nil || sh.Output() != nil {
		t.Fatal("optional panels did not hide")
	}
}

func TestShellDoesNotPutThemeNameInMenuOrHeader(t *testing.T) {
	scr := openScreen(t, 48, 16)
	sh := New(scr, Options{
		Theme:     theme.TokyoNight(),
		Title:     "YakiPulse",
		Info:      true,
		InfoTitle: "Library",
	})
	t.Cleanup(sh.Close)
	sh.Draw()
	text := planeRow(sh.Menu().Plane(), 0) + planeText(sh.Workspace().Plane())
	if sh.Info() != nil {
		text += planeText(sh.infoPl)
	}
	if strings.Contains(strings.ToLower(text), "tokyo") {
		t.Fatalf("theme leaked into chrome:\n%s", text)
	}
}

func TestPaletteSwitcherAndModalFocus(t *testing.T) {
	scr := openScreen(t, 80, 24)
	reg := command.NewRegistry()
	reg.Register(command.Command{ID: "about", Title: "About"})
	sh := New(scr, Options{Title: "YakiPulse", Registry: reg})
	t.Cleanup(sh.Close)

	if sh.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: 'q'}}) {
		t.Fatal("closed overlays consumed q")
	}
	if !sh.Offer(ctrl('p')) || !sh.Palette().IsOpen() {
		t.Fatal("Ctrl+P did not open the palette")
	}
	sh.Draw()
	if sh.Offer(ctrl('k')) && sh.Switcher().IsOpen() {
		t.Fatal("Ctrl+K opened the switcher while the palette was open")
	}
	sh.Palette().Close()

	sh.Switcher().SetItems([]switcher.Item{{ID: "nes", Title: "NES"}})
	if !sh.Offer(ctrl('k')) || !sh.Switcher().IsOpen() {
		t.Fatal("Ctrl+K did not open the switcher")
	}
	sh.Switcher().Close()

	modal, err := ui.NewModal(scr, theme.TokyoNight(), ui.ModalOptions{Title: "Confirm", Width: 24, Height: 8})
	if err != nil {
		t.Fatal(err)
	}
	sh.SetModal(modal)
	modal.Show()
	if !sh.Offer(ctrl('p')) {
		t.Fatal("modal focus should consume Ctrl+P")
	}
	if sh.Palette().IsOpen() {
		t.Fatal("palette opened over a modal")
	}
	if !sh.Offer(ctrl('k')) {
		t.Fatal("modal focus should consume Ctrl+K")
	}
	if sh.Switcher().IsOpen() {
		t.Fatal("switcher opened over a modal")
	}
	if sh.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyEscape}}) {
		t.Fatal("modal escape should be left for the app")
	}
	if sh.Offer(daifuku.ResizeEvent{Width: 80, Height: 24}) {
		t.Fatal("resize was consumed")
	}
	if !modal.Visible() || modal.Plane() == nil {
		t.Fatal("resize hid the modal")
	}
	sh.Draw()
	if !strings.Contains(planeText(modal.Plane()), "Confirm") {
		t.Fatalf("modal\n%s", planeText(modal.Plane()))
	}
}

func TestNilScreenIsInert(t *testing.T) {
	sh := New(nil, Options{Title: "YakiPulse"})
	sh.Draw()
	if sh.Offer(ctrl('p')) {
		t.Fatal("inert shell consumed Ctrl+P")
	}
	sh.Close()
}

func TestResizeRelayoutsMainPlane(t *testing.T) {
	scr := openScreen(t, 40, 12)
	sh := New(scr, Options{Title: "YakiPulse", Info: true, Output: true})
	t.Cleanup(sh.Close)
	main := sh.Main()
	before, _ := main.Size()
	if sh.Offer(daifuku.ResizeEvent{Width: 40, Height: 12}) {
		t.Fatal("resize consumed")
	}
	if sh.Main() != main {
		t.Fatal("resize replaced the main plane")
	}
	afterW, afterH := sh.Main().Size()
	if afterW != before {
		t.Fatalf("main width %d -> %d", before, afterW)
	}
	if afterH < 1 {
		t.Fatal("main height")
	}
	mw, _ := sh.Menu().Plane().Size()
	if mw != 40 {
		t.Fatalf("menu width %d", mw)
	}
}

func TestHiddenOptionalBandsStayOffTheGetters(t *testing.T) {
	scr := openScreen(t, 40, 16)
	sh := New(scr, Options{Title: "YakiPulse", Output: true, Progress: true})
	t.Cleanup(sh.Close)
	if sh.Info() != nil {
		t.Fatal("info started visible")
	}
	if sh.Output() == nil || sh.Progress() == nil {
		t.Fatal("output started hidden")
	}
	sh.SetOutput(false)
	if sh.Output() != nil || sh.Progress() != nil {
		t.Fatal("hidden output still returned a plane")
	}
	sh.SetInfo(true)
	if sh.Info() == nil {
		t.Fatal("info did not show")
	}
	info := sh.Info()
	sh.SetInfo(false)
	if sh.Info() != nil {
		t.Fatal("info did not hide")
	}
	sh.SetInfo(true)
	if sh.Info() != info {
		t.Fatal("showing info replaced the content plane")
	}
}

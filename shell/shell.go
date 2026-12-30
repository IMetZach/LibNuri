// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package shell

import (
	"reflect"

	"github.com/IMetZach/LibNuri/command"
	"github.com/IMetZach/LibNuri/palette"
	"github.com/IMetZach/LibNuri/switcher"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/LibNuri/ui"
	"github.com/IMetZach/daifuku"
)

const (
	defaultInfoHeight   = 3
	defaultOutputHeight = 4
	minBand             = 3
)

// Options configures a Shell. An empty Theme uses tokyo-night. Title is
// the menu-bar label, typically the app name. Leave Title empty rather
// than setting it to the theme name.
type Options struct {
	Theme        theme.Theme
	Title        string
	Menu         []ui.BarItem
	Info         bool
	InfoTitle    string
	InfoHeight   int
	Output       bool
	OutputTitle  string
	OutputHeight int
	Progress     bool
	Registry     *command.Registry
}

// Shell is a framed app layout on a Daifuku screen.
type Shell struct {
	scr   *daifuku.Screen
	opts  Options
	theme theme.Theme
	inert bool

	bands    *ui.Layout
	menuPl   *daifuku.Plane
	infoPl   *daifuku.Plane
	infoIn   *daifuku.Plane
	mainPl   *daifuku.Plane
	mainIn   *daifuku.Plane
	outPl    *daifuku.Plane
	outIn    *daifuku.Plane
	progPl   *daifuku.Plane
	statusPl *daifuku.Plane

	menu     *ui.Bar
	status   *ui.Bar
	info     *ui.Panel
	main     *ui.Panel
	output   *ui.Panel
	progress *ui.ProgressBar

	palette  *palette.Palette
	switcher *switcher.Switcher
	modal    *ui.Modal
}

// New builds a shell on scr. A nil screen returns a shell whose Offer
// returns false and whose Draw is a no-op.
func New(scr *daifuku.Screen, opts Options) *Shell {
	th := opts.Theme
	if th.Name == "" && th.Background == (daifuku.Color{}) {
		th = theme.TokyoNight()
	}
	opts.Theme = th
	s := &Shell{scr: scr, opts: opts, theme: th}
	if scr == nil {
		s.inert = true
		return s
	}
	if opts.Registry != nil {
		s.palette = palette.New(scr, opts.Registry, th)
	}
	s.switcher = switcher.New(scr, th)
	s.mount()
	return s
}

// Close hides overlays and closes the planes the shell created. The
// screen stays open.
func (s *Shell) Close() {
	if s == nil {
		return
	}
	if s.palette != nil {
		s.palette.Close()
	}
	if s.switcher != nil {
		s.switcher.Close()
	}
	if s.modal != nil {
		s.modal.Hide()
	}
	s.unmount()
}

// Theme is the theme the shell is drawing with.
func (s *Shell) Theme() theme.Theme {
	if s == nil {
		return theme.TokyoNight()
	}
	return s.theme
}

// SetTheme restyles the chrome, the palette, and the switcher. Status-bar
// text, menu items, and the active menu index are kept. An open overlay
// remounts with the new colors. The theme name is not written into the
// menu, the status bar, or an overlay title.
func (s *Shell) SetTheme(th theme.Theme) {
	if s == nil || s.inert {
		return
	}
	if th.Name == "" && th.Background == (daifuku.Color{}) {
		th = theme.TokyoNight()
	}
	s.theme = th
	s.opts.Theme = th
	s.restyle()
	if s.palette != nil {
		s.palette.SetTheme(th)
	}
	if s.switcher != nil {
		s.switcher.SetTheme(th)
	}
}

// SetTitle replaces the menu-bar label. The theme name is not appended.
func (s *Shell) SetTitle(title string) {
	if s == nil {
		return
	}
	s.opts.Title = title
	if s.menu != nil {
		s.menu.SetLeft(title)
	}
}

// SetMenu replaces the interactive menu labels.
func (s *Shell) SetMenu(items []ui.BarItem) {
	if s == nil {
		return
	}
	s.opts.Menu = append([]ui.BarItem(nil), items...)
	if s.menu != nil {
		s.menu.SetItems(s.opts.Menu)
	}
}

// SetInfo shows or hides the info panel.
func (s *Shell) SetInfo(on bool) {
	if s == nil || s.inert {
		return
	}
	s.opts.Info = on
	s.layout()
}

// SetOutput shows or hides the output panel.
func (s *Shell) SetOutput(on bool) {
	if s == nil || s.inert {
		return
	}
	s.opts.Output = on
	s.layout()
}

// SetModal attaches a themed overlay. A visible modal holds focus:
// Ctrl+P and Ctrl+K do not open the palette or the switcher. Pass nil
// to clear the attachment. The shell does not Hide a previous modal.
func (s *Shell) SetModal(m *ui.Modal) {
	if s == nil {
		return
	}
	s.modal = m
}

// Modal is the overlay attached with SetModal.
func (s *Shell) Modal() *ui.Modal {
	if s == nil {
		return nil
	}
	return s.modal
}

// Palette is the Ctrl+P overlay, or nil when Options.Registry was nil.
func (s *Shell) Palette() *palette.Palette {
	if s == nil {
		return nil
	}
	return s.palette
}

// Switcher is the Ctrl+K overlay.
func (s *Shell) Switcher() *switcher.Switcher {
	if s == nil {
		return nil
	}
	return s.switcher
}

// Menu is the top bar.
func (s *Shell) Menu() *ui.Bar {
	if s == nil {
		return nil
	}
	return s.menu
}

// Status is the bottom bar.
func (s *Shell) Status() *ui.Bar {
	if s == nil {
		return nil
	}
	return s.status
}

// Main is the content plane inside the workspace frame. The app draws
// here. After a resize the plane is the same handle, resized in place.
func (s *Shell) Main() *daifuku.Plane {
	if s == nil {
		return nil
	}
	return s.mainIn
}

// Info is the content plane inside the optional info panel, or nil when
// the panel is hidden.
func (s *Shell) Info() *daifuku.Plane {
	if s == nil || !s.opts.Info {
		return nil
	}
	return s.infoIn
}

// Output is the content plane inside the optional output panel, or nil
// when the panel is hidden. When Options.Progress is set, this plane is
// the progress bar.
func (s *Shell) Output() *daifuku.Plane {
	if s == nil || !s.opts.Output {
		return nil
	}
	if s.opts.Progress {
		return s.progPl
	}
	return s.outIn
}

// Progress is the output progress bar, or nil when Progress was not set
// or the output panel is hidden.
func (s *Shell) Progress() *ui.ProgressBar {
	if s == nil || !s.opts.Output {
		return nil
	}
	return s.progress
}

// Workspace is the framed main panel.
func (s *Shell) Workspace() *ui.Panel {
	if s == nil {
		return nil
	}
	return s.main
}

// Offer handles overlays and resize. It returns true when the app should
// not handle the event. ResizeEvent returns false after the shell
// relayouts and after a visible modal remounts. While the modal is
// visible, Ctrl+P and Ctrl+K are consumed. An open palette or switcher
// consumes keys the workspace would otherwise handle.
//
// Offer does not forward keys or clicks to the menu Bar. Left, Right,
// Enter, Space, and menu clicks stay with the workspace unless the app
// calls Menu().Offer. That keeps arrow keys available to the focused
// pane. The menu is display-only until the app offers those events.
func (s *Shell) Offer(ev daifuku.Event) bool {
	if s == nil || s.inert || ev == nil {
		return false
	}
	if _, ok := ev.(daifuku.ResizeEvent); ok {
		s.layout()
		if s.modal != nil && s.modal.Visible() {
			s.modal.Resize()
		}
		if s.palette != nil {
			s.palette.Offer(ev)
		}
		if s.switcher != nil {
			s.switcher.Offer(ev)
		}
		return false
	}
	if s.modalOpen() {
		if isChord(ev, 'p') || isChord(ev, 'k') {
			return true
		}
		return false
	}
	if s.palette != nil && s.palette.Offer(ev) {
		return true
	}
	if s.switcher != nil && s.switcher.Offer(ev) {
		return true
	}
	return false
}

// Draw paints the chrome, then a visible modal, then the switcher and
// the palette. A closed overlay draws nothing. The app flushes after
// Draw. Draw Main, Info, and Output before or after this call; those
// planes sit inside the frames.
func (s *Shell) Draw() {
	if s == nil || s.inert {
		return
	}
	if s.menu != nil {
		s.menu.Draw()
	}
	if s.opts.Info && s.info != nil {
		s.info.Draw()
	}
	if s.main != nil {
		s.main.Draw()
	}
	if s.opts.Output && s.output != nil {
		s.output.Draw()
		if s.progress != nil {
			s.progress.Draw()
		}
	}
	if s.status != nil {
		s.status.Draw()
	}
	if s.modal != nil && s.modal.Visible() {
		s.modal.Draw()
	}
	if s.switcher != nil {
		s.switcher.Draw()
	}
	if s.palette != nil {
		s.palette.Draw()
	}
}

func (s *Shell) modalOpen() bool {
	return s.modal != nil && s.modal.Visible()
}

func (s *Shell) mount() {
	root := s.scr.Root()
	bands, err := ui.NewLayout(root, 5)
	if err != nil || bands == nil {
		s.inert = true
		return
	}
	s.bands = bands
	planes := bands.Planes()
	if len(planes) != 5 {
		bands.Close()
		s.bands = nil
		s.inert = true
		return
	}
	s.menuPl = planes[0]
	s.infoPl = planes[1]
	s.mainPl = planes[2]
	s.outPl = planes[3]
	s.statusPl = planes[4]
	if s.mainPl != nil {
		s.mainIn = s.mainPl.NewPlane(0, 0, 1, 1)
	}
	if s.infoPl != nil {
		s.infoIn = s.infoPl.NewPlane(0, 0, 1, 1)
	}
	if s.outPl != nil {
		s.outIn = s.outPl.NewPlane(0, 0, 1, 1)
		s.progPl = s.outPl.NewPlane(0, 0, 1, 1)
	}

	menu, err := ui.NewMenuBar(s.menuPl, s.theme, ui.BarOptions{
		Left:  s.opts.Title,
		Items: s.opts.Menu,
	})
	if err == nil {
		s.menu = menu
	}
	status, err := ui.NewStatusBar(s.statusPl, s.theme, ui.BarOptions{})
	if err == nil {
		s.status = status
	}
	main, err := ui.NewPanel(s.mainPl, s.theme, ui.PanelOptions{Focused: true})
	if err == nil {
		s.main = main
	}
	info, err := ui.NewPanel(s.infoPl, s.theme, ui.PanelOptions{Title: s.opts.InfoTitle})
	if err == nil {
		s.info = info
	}
	out, err := ui.NewPanel(s.outPl, s.theme, ui.PanelOptions{Title: s.opts.OutputTitle})
	if err == nil {
		s.output = out
	}
	if s.opts.Progress && s.progPl != nil {
		prog, err := ui.NewProgressBar(s.progPl, s.theme, ui.ProgressBarOptions{ShowPercent: true})
		if err == nil {
			s.progress = prog
		}
	}
	s.layout()
}

func (s *Shell) restyle() {
	if s.menuPl != nil {
		active := 0
		if s.menu != nil {
			active = s.menu.Active()
		}
		menu, err := ui.NewMenuBar(s.menuPl, s.theme, ui.BarOptions{
			Left:   s.opts.Title,
			Items:  s.opts.Menu,
			Active: active,
		})
		if err == nil {
			if s.menu != nil {
				menu.SetLeft(s.opts.Title)
				menu.SetItems(s.opts.Menu)
				menu.SetActive(active)
			}
			s.menu = menu
		}
	}
	if s.statusPl != nil {
		left, middle, right := barSegments(s.status)
		status, err := ui.NewStatusBar(s.statusPl, s.theme, ui.BarOptions{
			Left:   left,
			Middle: middle,
			Right:  right,
		})
		if err == nil {
			s.status = status
		}
	}
	if s.infoPl != nil {
		info, err := ui.NewPanel(s.infoPl, s.theme, ui.PanelOptions{Title: s.opts.InfoTitle})
		if err == nil {
			s.info = info
		}
	}
	if s.mainPl != nil {
		main, err := ui.NewPanel(s.mainPl, s.theme, ui.PanelOptions{Focused: true})
		if err == nil {
			s.main = main
		}
	}
	if s.outPl != nil {
		out, err := ui.NewPanel(s.outPl, s.theme, ui.PanelOptions{Title: s.opts.OutputTitle})
		if err == nil {
			s.output = out
		}
	}
	if s.opts.Progress && s.progPl != nil {
		keep := 0.0
		status := ""
		indet := false
		tick := 0
		if s.progress != nil {
			keep = s.progress.Progress()
			status = s.progress.Status()
			indet = s.progress.Indeterminate()
			tick = s.progress.Tick()
		}
		prog, err := ui.NewProgressBar(s.progPl, s.theme, ui.ProgressBarOptions{ShowPercent: true, Status: status})
		if err == nil {
			prog.Set(keep)
			prog.SetIndeterminate(indet)
			prog.SetTick(tick)
			s.progress = prog
		}
	}
}

func (s *Shell) layout() {
	if s.inert || s.scr == nil {
		return
	}
	w, h := s.scr.Size()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	menuH := 1
	statusH := 1
	if h < 2 {
		statusH = 0
	}
	remain := h - menuH - statusH
	if remain < 1 {
		remain = 1
	}

	infoH := 0
	if s.opts.Info {
		infoH = s.opts.InfoHeight
		if infoH <= 0 {
			infoH = defaultInfoHeight
		}
	}
	outH := 0
	if s.opts.Output {
		outH = s.opts.OutputHeight
		if outH <= 0 {
			outH = defaultOutputHeight
		}
	}
	if infoH+outH+minBand > remain {
		overflow := infoH + outH + minBand - remain
		for overflow > 0 && outH > 0 {
			outH--
			overflow--
		}
		for overflow > 0 && infoH > 0 {
			infoH--
			overflow--
		}
	}
	mainH := remain - infoH - outH
	if mainH < 1 {
		mainH = 1
	}

	menuR := ui.Rect{X: 0, Y: 0, W: w, H: menuH}
	y := menuH
	infoR := ui.Rect{}
	if infoH > 0 {
		infoR = ui.Rect{X: 0, Y: y, W: w, H: infoH}
		y += infoH
	}
	mainR := ui.Rect{X: 0, Y: y, W: w, H: mainH}
	y += mainH
	outR := ui.Rect{}
	if outH > 0 {
		outR = ui.Rect{X: 0, Y: y, W: w, H: outH}
		y += outH
	}
	statusR := ui.Rect{}
	if statusH > 0 {
		statusR = ui.Rect{X: 0, Y: h - 1, W: w, H: 1}
	}
	if menuH+infoH+mainH+outH+statusH == h {
		rows := ui.Split(ui.Rect{W: w, H: h}, ui.Vertical, []ui.Constraint{
			ui.Fixed(menuH), ui.Fixed(infoH), ui.Fixed(mainH), ui.Fixed(outH), ui.Fixed(statusH),
		}, 0)
		if len(rows) == 5 {
			menuR, infoR, mainR, outR, statusR = rows[0], rows[1], rows[2], rows[3], rows[4]
		}
	}
	if s.bands != nil {
		s.bands.Sync([]ui.Rect{menuR, infoR, mainR, outR, statusR})
	}
	if infoH > 0 {
		s.fitInner(s.info, s.infoIn)
	}
	s.fitInner(s.main, s.mainIn)
	if outH > 0 {
		if s.opts.Progress {
			in := ui.Rect{}
			if s.output != nil {
				in = s.output.InnerRect()
			}
			pw, ph := in.W, in.H
			if pw < 1 {
				pw = 1
			}
			if ph < 1 {
				ph = 1
			}
			place(s.progPl, in.X, in.Y, pw, ph)
		} else {
			s.fitInner(s.output, s.outIn)
		}
	}

	if s.menu != nil {
		s.menu.SetLeft(s.opts.Title)
	}
	if s.info != nil {
		s.info.SetTitle(s.opts.InfoTitle)
	}
	if s.output != nil {
		s.output.SetTitle(s.opts.OutputTitle)
	}
}

func (s *Shell) fitInner(panel *ui.Panel, inner *daifuku.Plane) {
	if inner == nil {
		return
	}
	in := ui.Rect{W: 1, H: 1}
	if panel != nil {
		in = panel.InnerRect()
	}
	w, h := in.W, in.H
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	place(inner, in.X, in.Y, w, h)
}

func (s *Shell) unmount() {
	for _, p := range []*daifuku.Plane{s.infoIn, s.mainIn, s.outIn, s.progPl} {
		if p != nil {
			p.Close()
		}
	}
	if s.bands != nil {
		s.bands.Close()
		s.bands = nil
	}
	s.infoIn, s.mainIn, s.outIn, s.progPl = nil, nil, nil, nil
	s.menuPl, s.infoPl, s.mainPl, s.outPl, s.statusPl = nil, nil, nil, nil, nil
	s.menu, s.status, s.main, s.info, s.output, s.progress = nil, nil, nil, nil, nil, nil
}

func place(p *daifuku.Plane, x, y, w, h int) {
	if p == nil {
		return
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	p.Move(x, y)
	p.Resize(w, h)
}

func isChord(ev daifuku.Event, r rune) bool {
	key, ok := ev.(daifuku.KeyEvent)
	if !ok {
		return false
	}
	return key.Key.IsCtrl(r)
}

// barSegments reads Left, Middle, and Right from a Daifuku Bar. The
// widget does not export getters for those segments.
func barSegments(b *ui.Bar) (left, middle, right string) {
	if b == nil {
		return "", "", ""
	}
	v := reflect.ValueOf(b)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return "", "", ""
	}
	opts := v.Elem().FieldByName("opts")
	if !opts.IsValid() {
		return "", "", ""
	}
	return opts.FieldByName("Left").String(), opts.FieldByName("Middle").String(), opts.FieldByName("Right").String()
}

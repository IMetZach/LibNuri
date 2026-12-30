// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package palette is the suite command palette. Every NuriNet app opens
// it with Ctrl+P.
//
// The palette filters through command.Registry.Filter and draws with
// Daifuku planes. It does not call Handler, Open, Flush, or Screen.Close.
// After Enter, the app reads Chosen, closes the palette if it is still
// open, and runs Handler on its own goroutine.
//
// Offer the palette before the composer so Ctrl+P is not typed into a
// message. ResizeEvent returns false from Offer so the app can relayout;
// an open palette still recenters itself. While the palette is open it
// consumes keys the app would otherwise handle, including q and Ctrl+K.
package palette

import (
	"github.com/IMetZach/LibNuri/command"
	"github.com/IMetZach/LibNuri/internal/picker"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

const (
	defaultTitle  = "Commands"
	defaultFooter = "enter run  esc close"
)

// Palette is the Ctrl+P command overlay.
type Palette struct {
	scr    *daifuku.Screen
	reg    *command.Registry
	pick   *picker.Picker
	cmds   []command.Command
	chosen command.Command
	ok     bool
	inert  bool
}

// New builds a closed palette. scr and reg are required. A nil screen or
// nil registry returns a palette whose Offer returns false and whose Draw
// is a no-op.
func New(scr *daifuku.Screen, reg *command.Registry, th theme.Theme) *Palette {
	p := &Palette{scr: scr, reg: reg}
	if scr == nil || reg == nil {
		p.inert = true
		return p
	}
	p.pick = picker.New(scr, th, picker.Options{
		Title:      defaultTitle,
		Footer:     defaultFooter,
		EmptyLabel: "no commands",
		Chord:      'p',
	})
	return p
}

// SetTheme restyles the overlay. An open palette remounts with the new
// colors and keeps the current query and highlight.
func (p *Palette) SetTheme(th theme.Theme) {
	if p == nil || p.inert || p.pick == nil {
		return
	}
	p.pick.SetTheme(th)
}

// SetTitle replaces the overlay title. Apps that want "NuriX Palette"
// call this rather than constructing a second widget.
func (p *Palette) SetTitle(title string) {
	if p == nil || p.inert || p.pick == nil {
		return
	}
	p.pick.SetTitle(title)
}

// Open shows the palette, clears the query, and lists Filter("").
func (p *Palette) Open() {
	if p == nil || p.inert || p.pick == nil {
		return
	}
	p.ok = false
	p.chosen = command.Command{}
	p.pick.Open()
	p.refilter()
}

// Close hides the palette. Chosen is left as it was; Escape and a second
// Ctrl+P clear it through Offer.
func (p *Palette) Close() {
	if p == nil || p.pick == nil {
		return
	}
	p.pick.Close()
}

// IsOpen reports whether the overlay is showing.
func (p *Palette) IsOpen() bool {
	return p != nil && p.pick != nil && p.pick.IsOpen()
}

// Offer consumes the event when the palette is open, and consumes Ctrl+P
// when it is closed. It returns true when the app should not handle the
// event. ResizeEvent returns false so the app can also relayout.
func (p *Palette) Offer(ev daifuku.Event) bool {
	if p == nil || p.inert || p.pick == nil {
		return false
	}
	wasOpen := p.pick.IsOpen()
	res := p.pick.Offer(ev)
	if !wasOpen && p.pick.IsOpen() {
		p.ok = false
		p.chosen = command.Command{}
		p.refilter()
	}
	if res.Query {
		p.refilter()
	}
	if res.Confirm {
		p.confirm()
	}
	if res.Dismiss {
		p.ok = false
		p.chosen = command.Command{}
	}
	return res.Consumed
}

// Draw paints the overlay. A closed palette draws nothing. The app
// flushes after Draw.
func (p *Palette) Draw() {
	if p == nil || p.inert || p.pick == nil {
		return
	}
	p.pick.Draw()
}

// Chosen is the command confirmed by the last Enter. ok is false until a
// confirm happens. The app reads it, closes the palette, and calls Handler.
func (p *Palette) Chosen() (command.Command, bool) {
	if p == nil || !p.ok {
		return command.Command{}, false
	}
	return p.chosen, true
}

func (p *Palette) refilter() {
	if p.reg == nil || p.pick == nil {
		return
	}
	p.cmds = p.reg.Filter(p.pick.Query())
	items := make([]picker.Item, len(p.cmds))
	for i, c := range p.cmds {
		items[i] = picker.Item{Option: c.Title, Desc: c.Description}
	}
	p.pick.SetItems(items)
}

func (p *Palette) confirm() {
	idx, ok := p.pick.Selected()
	if !ok || idx < 0 || idx >= len(p.cmds) {
		return
	}
	p.chosen = p.cmds[idx]
	p.ok = true
	p.pick.Close()
}

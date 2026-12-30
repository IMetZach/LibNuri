// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package switcher is the suite quick switcher. Every NuriNet app opens
// it with Ctrl+K. It jumps to an item the app supplies. It does not run
// commands.
//
// The switcher filters items from SetItems and draws with Daifuku planes
// through internal/picker. It does not call Open, Flush, or Screen.Close.
// After Enter, the app reads Chosen and jumps.
//
// Offer the open overlay first. The app must not open the palette and the
// switcher at once. Each widget ignores the other's chord while closed, so
// the app can offer every event to both. While the palette is open, Ctrl+K
// is consumed by the palette and does not open the switcher. While the
// switcher is open, Ctrl+P does not open the palette.
//
// ResizeEvent returns false from Offer so the app can relayout; an open
// switcher still recenters itself. While the switcher is open it consumes
// keys the app would otherwise handle, including q and Ctrl+P.
package switcher

import (
	"slices"

	"github.com/IMetZach/LibNuri/internal/picker"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
)

const (
	defaultTitle  = "Jump"
	defaultFooter = "enter jump  esc close"
	defaultEmpty  = "no items"
)

// Item is one jump target. The app maps rooms, chats, and buffers onto
// this type. A room is not a command.
type Item struct {
	ID          string
	Title       string
	Description string
	Category    string
	Aliases     []string
}

// Switcher is the Ctrl+K jump overlay.
type Switcher struct {
	scr    *daifuku.Screen
	pick   *picker.Picker
	items  []Item
	shown  []Item
	chosen Item
	ok     bool
	inert  bool
}

// New builds a closed switcher. scr is required. A nil screen returns a
// switcher whose Offer returns false and whose Draw is a no-op.
func New(scr *daifuku.Screen, th theme.Theme) *Switcher {
	s := &Switcher{scr: scr}
	if scr == nil {
		s.inert = true
		return s
	}
	s.pick = picker.New(scr, th, picker.Options{
		Title:      defaultTitle,
		Footer:     defaultFooter,
		EmptyLabel: defaultEmpty,
		Chord:      'k',
	})
	return s
}

// SetTheme restyles the overlay. An open switcher remounts with the new
// colors and keeps the current query and highlight.
func (s *Switcher) SetTheme(th theme.Theme) {
	if s == nil || s.inert || s.pick == nil {
		return
	}
	s.pick.SetTheme(th)
}

// SetTitle replaces the overlay title.
func (s *Switcher) SetTitle(title string) {
	if s == nil || s.inert || s.pick == nil {
		return
	}
	s.pick.SetTitle(title)
}

// SetItems replaces the jump list. The slice and each alias slice are
// copied, so a later mutation by the caller does not change the switcher.
// The switcher does not call back into the app to discover items.
//
// While the overlay is open, SetItems refilters with the current query
// and keeps the highlight when the highlighted ID is still in the result.
// If that ID is gone, the highlight moves to the first result.
func (s *Switcher) SetItems(items []Item) {
	if s == nil || s.inert {
		return
	}
	s.items = cloneItems(items)
	if s.pick != nil && s.pick.IsOpen() {
		keep := ""
		if idx, ok := s.pick.Selected(); ok && idx >= 0 && idx < len(s.shown) {
			keep = s.shown[idx].ID
		}
		s.refilter()
		s.restore(keep)
	}
}

// Open shows the switcher, clears the query, and lists the current items.
// Chosen is cleared.
func (s *Switcher) Open() {
	if s == nil || s.inert || s.pick == nil {
		return
	}
	s.ok = false
	s.chosen = Item{}
	s.pick.Open()
	s.refilter()
}

// Close hides the switcher. Chosen is left as it was; Escape and a second
// Ctrl+K clear it through Offer.
func (s *Switcher) Close() {
	if s == nil || s.pick == nil {
		return
	}
	s.pick.Close()
}

// IsOpen reports whether the overlay is showing.
func (s *Switcher) IsOpen() bool {
	return s != nil && s.pick != nil && s.pick.IsOpen()
}

// Offer consumes the event when the switcher is open, and consumes Ctrl+K
// when it is closed. It returns true when the app should not handle the
// event. ResizeEvent returns false so the app can also relayout. Ctrl+P
// is not consumed while the switcher is closed.
func (s *Switcher) Offer(ev daifuku.Event) bool {
	if s == nil || s.inert || s.pick == nil {
		return false
	}
	wasOpen := s.pick.IsOpen()
	res := s.pick.Offer(ev)
	if !wasOpen && s.pick.IsOpen() {
		s.ok = false
		s.chosen = Item{}
		s.refilter()
	}
	if res.Query {
		s.refilter()
	}
	if res.Confirm {
		s.confirm()
	}
	if res.Dismiss {
		s.ok = false
		s.chosen = Item{}
	}
	return res.Consumed
}

// Draw paints the overlay. A closed switcher draws nothing. The app
// flushes after Draw.
func (s *Switcher) Draw() {
	if s == nil || s.inert || s.pick == nil {
		return
	}
	s.pick.Draw()
}

// Chosen is the item confirmed by the last Enter. ok is false until a
// confirm happens. The app reads it and jumps. The switcher invokes
// nothing.
func (s *Switcher) Chosen() (Item, bool) {
	if s == nil || !s.ok {
		return Item{}, false
	}
	return cloneItem(s.chosen), true
}

func (s *Switcher) refilter() {
	if s.pick == nil {
		return
	}
	query := s.pick.Query()
	targets := make([]string, len(s.items))
	for i, it := range s.items {
		parts := []string{it.ID, it.Title, it.Description, it.Category}
		parts = append(parts, it.Aliases...)
		targets[i] = picker.JoinFields(parts...)
	}
	order := picker.Rank(query, targets)
	s.shown = make([]Item, 0, len(order))
	rows := make([]picker.Item, 0, len(order))
	for _, i := range order {
		if i < 0 || i >= len(s.items) {
			continue
		}
		it := s.items[i]
		s.shown = append(s.shown, it)
		rows = append(rows, picker.Item{Option: it.Title, Desc: it.Description})
	}
	s.pick.SetItems(rows)
}

func (s *Switcher) restore(id string) {
	if id == "" || s.pick == nil {
		return
	}
	for i, it := range s.shown {
		if it.ID == id {
			s.pick.Select(i)
			return
		}
	}
}

func (s *Switcher) confirm() {
	idx, ok := s.pick.Selected()
	if !ok || idx < 0 || idx >= len(s.shown) {
		return
	}
	s.chosen = cloneItem(s.shown[idx])
	s.ok = true
	s.pick.Close()
}

func cloneItems(items []Item) []Item {
	out := make([]Item, len(items))
	for i, it := range items {
		out[i] = cloneItem(it)
	}
	return out
}

func cloneItem(it Item) Item {
	it.Aliases = slices.Clone(it.Aliases)
	return it
}

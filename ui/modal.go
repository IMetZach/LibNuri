// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// ModalOptions configures a themed overlay. Width and Height of 0 pick a
// default size that fits the screen. Title is the frame caption. Do not
// set Title to the theme name.
type ModalOptions struct {
	Title  string
	Width  int
	Height int
	Z      int
}

// Modal is a resize-safe, Tokyo Night overlay on a Screen.
//
// Show mounts the overlay. Hide closes it. Resize remounts a visible
// overlay for the current screen size and closes the previous plane
// first. Draw paints the themed panel through Daifuku's modal and never
// calls NewPlane.
//
// After Show or Resize, Plane and InnerPlane are new handles. Rebuild
// any widget that was bound to the previous plane. InnerPlane is the
// Daifuku content plane clipped to InnerRect. Same-geometry Show reuses
// both handles.
type Modal struct {
	theme theme.Theme
	raw   *dui.Modal
	title string
	gen   int
}

// NewModal builds a hidden overlay on scr. A nil screen returns
// daifuku/ui.ErrNilScreen.
func NewModal(scr *daifuku.Screen, th theme.Theme, opts ModalOptions) (*Modal, error) {
	th = resolveTheme(th)
	// The title lives only on ModalOptions.Title. Daifuku falls back to
	// Panel.Title when that is empty, which would undo SetTitle("").
	raw, err := dui.NewModal(scr, dui.ModalOptions{
		Title:  opts.Title,
		Width:  opts.Width,
		Height: opts.Height,
		Z:      opts.Z,
		Panel:  modalPanelStyles(th),
	})
	if err != nil {
		return nil, err
	}
	return &Modal{theme: th, raw: raw, title: opts.Title}, nil
}

// Screen is the screen the overlay mounts on.
func (m *Modal) Screen() *daifuku.Screen {
	if m == nil || m.raw == nil {
		return nil
	}
	return m.raw.Screen()
}

// Plane is the mounted overlay, or nil while hidden.
func (m *Modal) Plane() *daifuku.Plane {
	if m == nil || m.raw == nil {
		return nil
	}
	return m.raw.Plane()
}

// InnerPlane is the content plane covering InnerRect, or nil while hidden.
// It is Daifuku's Modal.Content with an opaque palette background. After
// Resize the previous InnerPlane is closed; call InnerPlane again.
func (m *Modal) InnerPlane() *daifuku.Plane {
	if m == nil || m.raw == nil {
		return nil
	}
	return m.raw.Content()
}

// Generation increments each time the overlay remounts. Compare it after
// Resize to know that Plane and InnerPlane changed.
func (m *Modal) Generation() int {
	if m == nil {
		return 0
	}
	return m.gen
}

// Title is the overlay title.
func (m *Modal) Title() string {
	if m == nil {
		return ""
	}
	return m.title
}

// SetTitle replaces the overlay title.
func (m *Modal) SetTitle(title string) {
	if m == nil {
		return
	}
	m.title = title
	if m.raw != nil {
		m.raw.SetTitle(title)
	}
}

// Visible reports whether the overlay plane is mounted.
func (m *Modal) Visible() bool {
	return m != nil && m.raw != nil && m.raw.Visible()
}

// Place pins the overlay at x, y. A visible overlay remounts at the new
// origin.
func (m *Modal) Place(x, y int) {
	if m == nil || m.raw == nil {
		return
	}
	before := m.raw.Plane()
	m.raw.Place(x, y)
	m.noteRemount(before)
}

// Center puts the overlay back in the middle of the screen. A visible
// overlay remounts.
func (m *Modal) Center() {
	if m == nil || m.raw == nil {
		return
	}
	before := m.raw.Plane()
	m.raw.Center()
	m.noteRemount(before)
}

// Show mounts the overlay. A plane that is already mounted is reused.
func (m *Modal) Show() {
	if m == nil || m.raw == nil {
		return
	}
	before := m.raw.Plane()
	m.raw.Show()
	m.noteRemount(before)
}

// Hide closes the overlay plane. A later Show mounts a new one.
func (m *Modal) Hide() {
	if m == nil || m.raw == nil {
		return
	}
	m.raw.Hide()
}

// Close is Hide.
func (m *Modal) Close() {
	m.Hide()
}

// Resize remounts a visible overlay for the current screen size.
// A hidden overlay stays hidden. Call this after a ResizeEvent.
func (m *Modal) Resize() {
	if m == nil || m.raw == nil {
		return
	}
	before := m.raw.Plane()
	m.raw.Resize()
	m.noteRemount(before)
}

// ResizeTo remounts a visible overlay as if the screen were w by h.
func (m *Modal) ResizeTo(w, h int) {
	if m == nil || m.raw == nil {
		return
	}
	before := m.raw.Plane()
	m.raw.ResizeTo(w, h)
	m.noteRemount(before)
}

// InnerRect is the content rectangle of the themed panel. A hidden
// modal returns an empty rectangle.
func (m *Modal) InnerRect() Rect {
	if m == nil || m.raw == nil {
		return Rect{}
	}
	return m.raw.InnerRect()
}

// Draw paints a focused Tokyo Night panel on the overlay plane. A hidden
// modal draws nothing and does not create a plane.
func (m *Modal) Draw() {
	if m == nil || m.raw == nil {
		return
	}
	if !m.raw.Visible() {
		return
	}
	m.raw.Draw()
	m.fillInner()
}

func (m *Modal) noteRemount(before *daifuku.Plane) {
	if m.raw.Visible() && m.raw.Plane() != before {
		m.gen++
	}
	m.fillInner()
}

// fillInner gives the content plane the opaque palette background that
// InnerPlane had before Daifuku owned that plane.
func (m *Modal) fillInner() {
	if inner := m.raw.Content(); inner != nil {
		inner.SetBase(m.theme.Styles().Palette)
	}
}

func modalPanelStyles(th theme.Theme) dui.PanelOptions {
	th = resolveTheme(th)
	st := th.Styles()
	return dui.PanelOptions{
		Fill:        st.Palette,
		BorderStyle: onBG(th.Border, th.PaletteBG),
		TitleStyle:  onBG(th.Bright, th.PaletteBG).WithAttr(daifuku.Bold),
		FocusBorder: onBG(th.Accent, th.PaletteBG).WithAttr(daifuku.Bold),
		FocusTitle:  onBG(th.Accent, th.PaletteBG).WithAttr(daifuku.Bold),
	}
}

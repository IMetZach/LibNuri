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
// first. Draw paints a themed focused panel and never calls NewPlane.
// Draw does not use daifuku/ui.Modal.Draw, which would ignore the theme.
//
// After Show or Resize, Plane and InnerPlane are new handles. Rebuild
// any widget that was bound to the previous plane.
type Modal struct {
	theme theme.Theme
	raw   *dui.Modal
	title string
	inner *daifuku.Plane
	gen   int
}

// NewModal builds a hidden overlay on scr. A nil screen returns
// daifuku/ui.ErrNilScreen.
func NewModal(scr *daifuku.Screen, th theme.Theme, opts ModalOptions) (*Modal, error) {
	raw, err := dui.NewModal(scr, dui.ModalOptions{
		Title:  opts.Title,
		Width:  opts.Width,
		Height: opts.Height,
		Z:      opts.Z,
	})
	if err != nil {
		return nil, err
	}
	return &Modal{theme: resolveTheme(th), raw: raw, title: opts.Title}, nil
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

// InnerPlane is a child covering InnerRect, or nil while hidden.
// After Resize the previous InnerPlane is closed; call InnerPlane again.
func (m *Modal) InnerPlane() *daifuku.Plane {
	if m == nil {
		return nil
	}
	return m.inner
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

// Place pins the overlay at x, y on the next Show or Resize.
func (m *Modal) Place(x, y int) {
	if m == nil || m.raw == nil {
		return
	}
	m.raw.Place(x, y)
	m.syncInner()
}

// Center puts the overlay back in the middle of the screen.
func (m *Modal) Center() {
	if m == nil || m.raw == nil {
		return
	}
	m.raw.Center()
	m.syncInner()
}

// Show mounts the overlay. A plane that is already mounted is reused.
func (m *Modal) Show() {
	if m == nil || m.raw == nil {
		return
	}
	before := m.raw.Plane()
	m.raw.Show()
	if m.raw.Plane() != before {
		m.gen++
	}
	m.syncInner()
}

// Hide closes the overlay plane. A later Show mounts a new one.
func (m *Modal) Hide() {
	if m == nil || m.raw == nil {
		return
	}
	m.dropInner()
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
	m.dropInner()
	before := m.raw.Plane()
	m.raw.Resize()
	if m.raw.Visible() && m.raw.Plane() != before {
		m.gen++
	}
	m.syncInner()
}

// ResizeTo remounts a visible overlay as if the screen were w by h.
func (m *Modal) ResizeTo(w, h int) {
	if m == nil || m.raw == nil {
		return
	}
	m.dropInner()
	before := m.raw.Plane()
	m.raw.ResizeTo(w, h)
	if m.raw.Visible() && m.raw.Plane() != before {
		m.gen++
	}
	m.syncInner()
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
	if m == nil || !m.Visible() {
		return
	}
	plane := m.raw.Plane()
	if plane == nil {
		return
	}
	opts := modalPanelStyles(m.theme)
	opts.Title = m.title
	opts.Focused = true
	panel, err := dui.NewPanel(plane, opts)
	if err != nil {
		return
	}
	panel.Draw()
	if m.inner != nil {
		st := m.theme.Styles()
		m.inner.SetBase(st.Palette)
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

func (m *Modal) dropInner() {
	if m.inner != nil {
		m.inner.Close()
		m.inner = nil
	}
}

func (m *Modal) syncInner() {
	if m == nil || !m.Visible() {
		m.dropInner()
		return
	}
	plane := m.raw.Plane()
	if plane == nil {
		m.dropInner()
		return
	}
	in := m.raw.InnerRect()
	w, h := in.W, in.H
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if m.inner != nil {
		ox, oy := m.inner.Origin()
		iw, ih := m.inner.Size()
		if ox == in.X && oy == in.Y && iw == w && ih == h {
			return
		}
		m.dropInner()
	}
	child := plane.NewPlane(in.X, in.Y, w, h)
	if child == nil {
		return
	}
	st := m.theme.Styles()
	child.SetBase(st.Palette)
	m.inner = child
}

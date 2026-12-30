// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package picker draws the shared prompt-and-list overlay used by the
// command palette and the quick switcher. Apps do not import it.
//
// Rank is the fuzzy helper the switcher uses, with the same empty-query
// rule and field join as command.Registry.Filter. The picker offers the
// prompt only printable keys, Backspace, Delete, and paste, so Ctrl+K
// and Ctrl+P never reach ui.TextInput. PassKeys also lists those chords
// so a leaked key is left for the overlay host. Ctrl+K remains the
// TextInput default of kill-to-end when PassKeys is empty.
//
// The overlay is a themed ui.Modal. Prompt, list, and footer draw on
// Modal content. The app owns daifuku.Open, Flush, and Screen.Close.
// The picker never calls those. Draw paints planes; the app flushes
// afterwards.
//
// ResizeEvent is applied when the overlay is open, then Offer returns
// false so the app can relayout its own planes. Mouse events are ignored
// unless the screen was opened with WithMouse. The picker does not turn
// mouse tracking on.
package picker

import (
	"strings"
	"unicode"

	"github.com/IMetZach/LibNuri/internal/paint"
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/LibNuri/ui"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
	"github.com/IMetZach/daifuku/widgets"
)

const (
	overlayWidth = 52
	maxVisible   = 10
	minOverlayW  = 8
	minOverlayH  = 6
	defaultEmpty = "no commands"
)

// Item is one row in the overlay list.
type Item struct {
	Option string
	Desc   string
}

// Options configures a picker. Chord is the letter of the Ctrl open key,
// such as 'p' for the palette.
type Options struct {
	Title      string
	Footer     string
	EmptyLabel string
	Chord      rune
}

// Result is what Offer did with an event.
type Result struct {
	Consumed bool
	Query    bool
	Confirm  bool
	Dismiss  bool
}

// Picker is a centered prompt-and-list overlay on a Daifuku screen.
type Picker struct {
	scr      *daifuku.Screen
	theme    theme.Theme
	title    string
	footer   string
	empty    string
	chord    rune
	open     bool
	query    string
	items    []Item
	modal    *ui.Modal
	plane    *daifuku.Plane
	prompt   *daifuku.Plane
	list     *daifuku.Plane
	foot     *daifuku.Plane
	input    *dui.TextInput
	selector *widgets.Selector
	index    int
}

// New builds a closed picker. A nil screen yields a picker whose Offer
// returns no consumption and whose Draw is a no-op.
func New(scr *daifuku.Screen, th theme.Theme, opts Options) *Picker {
	empty := opts.EmptyLabel
	if empty == "" {
		empty = defaultEmpty
	}
	chord := opts.Chord
	if chord == 0 {
		chord = 'p'
	}
	return &Picker{
		scr:    scr,
		theme:  th,
		title:  opts.Title,
		footer: opts.Footer,
		empty:  empty,
		chord:  chord,
	}
}

// SetTheme replaces the overlay theme. An open overlay remounts so the
// next Draw uses the new colors. Query, items, and highlight are kept.
func (p *Picker) SetTheme(th theme.Theme) {
	if p == nil {
		return
	}
	p.theme = th
	if p.open {
		p.mount()
	}
}

// SetTitle replaces the overlay title. An open overlay redraws on the next Draw.
func (p *Picker) SetTitle(title string) {
	if p == nil {
		return
	}
	p.title = title
	if p.modal != nil {
		p.modal.SetTitle(title)
	}
}

// SetItems replaces the list and highlights the first row.
func (p *Picker) SetItems(items []Item) {
	if p == nil {
		return
	}
	p.items = append([]Item(nil), items...)
	p.index = 0
	if p.open {
		p.syncSelector()
	}
}

// Select highlights row i. An out-of-range index is ignored. An open
// overlay moves the selector so the highlight is visible on the next Draw.
func (p *Picker) Select(i int) {
	if p == nil || i < 0 || i >= len(p.items) {
		return
	}
	p.index = i
	if p.open {
		p.highlight(i)
	}
}

// Query is the current prompt text.
func (p *Picker) Query() string {
	if p == nil {
		return ""
	}
	return p.query
}

// Selected is the highlighted row index. ok is false when the list is empty.
func (p *Picker) Selected() (int, bool) {
	if p == nil || len(p.items) == 0 {
		return 0, false
	}
	p.syncIndex()
	if p.index < 0 || p.index >= len(p.items) {
		return 0, true
	}
	return p.index, true
}

// Plane is the overlay plane while open. Tests read cells from it.
func (p *Picker) Plane() *daifuku.Plane {
	if p == nil {
		return nil
	}
	return p.plane
}

// Open shows the overlay, clears the query, and raises the plane.
func (p *Picker) Open() {
	if p == nil || p.scr == nil {
		return
	}
	p.open = true
	p.query = ""
	p.index = 0
	p.mount()
}

// Close hides the overlay and removes its plane so no cells remain.
func (p *Picker) Close() {
	if p == nil {
		return
	}
	p.open = false
	p.unmount()
	if p.scr != nil {
		p.scr.HideCursor()
	}
}

// IsOpen reports whether the overlay is showing.
func (p *Picker) IsOpen() bool {
	return p != nil && p.open
}

// Offer handles one event. ResizeEvent returns Consumed false so the app
// can also relayout. A nil picker or nil screen consumes nothing.
func (p *Picker) Offer(ev daifuku.Event) Result {
	if p == nil || p.scr == nil || ev == nil {
		return Result{}
	}
	if _, ok := ev.(daifuku.ResizeEvent); ok {
		if p.open {
			p.mount()
		}
		return Result{}
	}
	if !p.open {
		if p.isChord(ev) {
			p.Open()
			return Result{Consumed: true}
		}
		return Result{}
	}
	if p.isChord(ev) {
		p.Close()
		return Result{Consumed: true, Dismiss: true}
	}
	if key, ok := ev.(daifuku.KeyEvent); ok {
		return p.offerKey(key.Key)
	}
	if paste, ok := ev.(daifuku.PasteEvent); ok {
		return p.offerPaste(paste)
	}
	if mouse, ok := ev.(daifuku.MouseEvent); ok {
		return p.offerMouse(mouse)
	}
	return Result{Consumed: true}
}

// Draw paints the overlay. A closed picker draws nothing.
func (p *Picker) Draw() {
	if p == nil || !p.open || p.modal == nil || p.plane == nil {
		return
	}
	p.modal.Draw()
	if p.input != nil {
		p.input.Draw()
	}
	if p.selector != nil {
		p.selector.Draw()
	}
	if len(p.items) == 0 {
		p.drawEmpty()
	}
	p.drawFooter()
}

func (p *Picker) offerKey(k daifuku.Key) Result {
	switch k.Code {
	case daifuku.KeyEscape:
		p.Close()
		return Result{Consumed: true, Dismiss: true}
	case daifuku.KeyEnter:
		if _, ok := p.Selected(); !ok {
			return Result{Consumed: true}
		}
		return Result{Consumed: true, Confirm: true}
	case daifuku.KeyUp, daifuku.KeyDown, daifuku.KeyPgUp, daifuku.KeyPgDown, daifuku.KeyHome, daifuku.KeyEnd:
		if p.selector != nil {
			p.selector.Offer(daifuku.KeyEvent{Key: k})
			p.syncIndex()
		}
		return Result{Consumed: true}
	case daifuku.KeyBackspace, daifuku.KeyDelete:
		return p.edit(daifuku.KeyEvent{Key: k})
	case daifuku.KeyRune:
		if isPrintable(k) {
			return p.edit(daifuku.KeyEvent{Key: k})
		}
		return Result{Consumed: true}
	default:
		return Result{Consumed: true}
	}
}

func (p *Picker) offerPaste(paste daifuku.PasteEvent) Result {
	text := sanitizePaste(paste.Text)
	if text == "" {
		return Result{Consumed: true}
	}
	return p.edit(daifuku.PasteEvent{Text: text})
}

func (p *Picker) offerMouse(me daifuku.MouseEvent) Result {
	if p.scr == nil || !p.scr.Info().MouseEnabled {
		return Result{}
	}
	if me.Action == daifuku.MousePress && me.Button == daifuku.ButtonLeft && !p.contains(me.X, me.Y) {
		p.Close()
		return Result{Consumed: true, Dismiss: true}
	}
	if p.selector != nil {
		p.selector.Offer(me)
		p.syncIndex()
	}
	if p.input != nil && p.prompt != nil {
		if _, _, inside := local(p.prompt, me.X, me.Y); inside {
			p.input.Offer(me)
		}
	}
	return Result{Consumed: true}
}

func (p *Picker) edit(ev daifuku.Event) Result {
	if p.input == nil {
		return Result{Consumed: true}
	}
	before := p.input.Value()
	p.input.Offer(ev)
	after := flatten(p.input.Value())
	if after != p.input.Value() {
		p.input.SetValue(after)
	}
	p.query = after
	return Result{Consumed: true, Query: after != flatten(before)}
}

func (p *Picker) isChord(ev daifuku.Event) bool {
	key, ok := ev.(daifuku.KeyEvent)
	return ok && key.Key.IsCtrl(p.chord)
}

func (p *Picker) syncIndex() {
	if p == nil || p.selector == nil || len(p.items) == 0 {
		return
	}
	item, ok := p.selector.Selected()
	if !ok {
		return
	}
	if p.index >= 0 && p.index < len(p.items) {
		it := p.items[p.index]
		if it.Option == item.Option && it.Desc == item.Desc {
			return
		}
	}
	for i, it := range p.items {
		if it.Option == item.Option && it.Desc == item.Desc {
			p.index = i
			return
		}
	}
}

func (p *Picker) mount() {
	if p.scr == nil {
		return
	}
	p.unmount()
	sw, sh := p.scr.Size()
	w, h, _, _ := overlayRect(sw, sh)
	modal, err := ui.NewModal(p.scr, p.theme, ui.ModalOptions{
		Title:  p.title,
		Width:  w,
		Height: h,
	})
	if err != nil {
		return
	}
	modal.Show()
	p.modal = modal
	p.plane = modal.Plane()
	content := modal.InnerPlane()
	if content == nil {
		return
	}
	st := p.theme.Styles()
	cw, ch := content.Size()
	promptH, listY, listH, footY := bands(ch)
	if promptH > 0 {
		p.prompt = content.NewPlane(0, 0, cw, promptH)
		if p.prompt != nil {
			p.prompt.SetBase(st.Palette)
			in, err := dui.NewTextInput(p.prompt, dui.TextInputOptions{
				Style:            st.Palette,
				FocusStyle:       st.PaletteSelected,
				PlaceholderStyle: daifuku.Style{}.WithFG(p.theme.Muted).WithBG(p.theme.PaletteBG),
				ErrorStyle:       daifuku.Style{}.WithFG(p.theme.Red).WithBG(p.theme.PaletteBG),
				PassKeys:         suitePassKeys(),
			})
			if err == nil {
				in.SetFocused(true)
				if p.query != "" {
					in.SetValue(p.query)
				}
				p.input = in
			}
		}
	}
	if listH > 0 {
		p.list = content.NewPlane(0, listY, cw, listH)
		if p.list != nil {
			p.list.SetBase(st.Palette)
		}
	}
	if footY >= 0 && footY < ch {
		p.foot = content.NewPlane(0, footY, cw, 1)
		if p.foot != nil {
			p.foot.SetBase(st.Palette)
		}
	}
	p.syncSelector()
}

func (p *Picker) unmount() {
	if p.selector != nil {
		p.selector.Close()
		p.selector = nil
	}
	p.input = nil
	closeChild(&p.prompt)
	closeChild(&p.list)
	closeChild(&p.foot)
	if p.modal != nil {
		p.modal.Close()
		p.modal = nil
	}
	p.plane = nil
}

func (p *Picker) syncSelector() {
	if p.list == nil {
		return
	}
	items := selectorItems(p.items)
	if p.selector != nil {
		// Close only drops hit-test rows, so a click before the next Draw
		// cannot land on a row from the previous list.
		p.selector.Close()
		p.selector.SetItems(items)
		// SetItems keeps the previously selected option. The picker
		// highlights p.index, which is the top match after a filter change.
		p.highlight(p.index)
		return
	}
	st := p.theme.Styles()
	boxStyle := daifuku.Style{}.WithFG(p.theme.Border).WithBG(p.theme.PaletteBG)
	selected := p.index
	if selected < 0 || selected >= len(items) {
		selected = 0
	}
	// Selector always draws its own box on a plane of at least 4x4 and has
	// no option to turn it off, so the list keeps an inner frame.
	sel, err := widgets.NewSelector(p.list, widgets.SelectorOptions{
		Items:         items,
		Selected:      selected,
		Body:          st.Palette,
		SelectedStyle: st.PaletteSelected,
		Box:           boxStyle,
	})
	if err != nil {
		return
	}
	p.selector = sel
}

func (p *Picker) highlight(i int) {
	if p.selector == nil || len(p.items) == 0 {
		return
	}
	if i < 0 || i >= len(p.items) {
		i = 0
	}
	p.selector.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyHome}})
	for n := 0; n < i; n++ {
		p.selector.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyDown}})
	}
	p.index = i
}

func (p *Picker) drawEmpty() {
	if p.list == nil {
		return
	}
	w, h := p.list.Size()
	if w < 1 || h < 1 {
		return
	}
	muted := daifuku.Style{}.WithFG(p.theme.Muted).WithBG(p.theme.PaletteBG)
	y := 0
	x := 0
	if w >= 4 && h >= 4 {
		x = 1
		y = 1
		w -= 2
	}
	if y >= h {
		return
	}
	label := p.empty
	if daifuku.StringWidth(label) > w {
		label = paint.Clip(label, w)
	}
	p.list.SetString(x, y, paint.Pad(label, w), muted)
}

func (p *Picker) drawFooter() {
	if p.foot == nil || p.footer == "" {
		return
	}
	w, _ := p.foot.Size()
	muted := daifuku.Style{}.WithFG(p.theme.Muted).WithBG(p.theme.PaletteBG)
	p.foot.SetString(0, 0, paint.Pad(p.footer, w), muted)
}

func (p *Picker) contains(x, y int) bool {
	if p.plane == nil {
		return false
	}
	ox, oy := p.plane.Origin()
	w, h := p.plane.Size()
	return x >= ox && y >= oy && x < ox+w && y < oy+h
}

func overlayRect(sw, sh int) (w, h, x, y int) {
	if sw < 1 {
		sw = 1
	}
	if sh < 1 {
		sh = 1
	}
	if sw < minOverlayW || sh < minOverlayH {
		return sw, sh, 0, 0
	}
	w = sw - 2
	if w > overlayWidth {
		w = overlayWidth
	}
	if w < 1 {
		w = 1
	}
	h = 1 + 2 + maxVisible + 1
	maxH := sh - 2
	if h > maxH {
		h = maxH
	}
	if h < 1 {
		h = 1
	}
	x = (sw - w) / 2
	y = (sh - h) / 2
	return w, h, x, y
}

func bands(h int) (promptH, listY, listH, footY int) {
	if h < 1 {
		return 0, 0, 0, -1
	}
	if h == 1 {
		return 1, 0, 0, -1
	}
	if h == 2 {
		return 1, 1, 1, -1
	}
	return 1, 1, h - 2, h - 1
}

func isPrintable(k daifuku.Key) bool {
	if k.Code != daifuku.KeyRune {
		return false
	}
	if k.Mod&(daifuku.ModCtrl|daifuku.ModAlt) != 0 {
		return false
	}
	return k.Rune >= 0x20 && unicode.IsPrint(k.Rune)
}

func sanitizePaste(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return s
}

func flatten(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

func selectorItems(items []Item) []widgets.SelectorItem {
	out := make([]widgets.SelectorItem, len(items))
	for i, it := range items {
		out[i] = widgets.SelectorItem{Option: it.Option, Desc: it.Desc}
	}
	return out
}

func suitePassKeys() []daifuku.Key {
	return []daifuku.Key{
		{Code: daifuku.KeyRune, Rune: 'k', Mod: daifuku.ModCtrl},
		{Code: daifuku.KeyRune, Rune: 'p', Mod: daifuku.ModCtrl},
	}
}

func closeChild(p **daifuku.Plane) {
	if p == nil || *p == nil {
		return
	}
	(*p).Close()
	*p = nil
}

func local(plane *daifuku.Plane, mx, my int) (x, y int, inside bool) {
	if plane == nil {
		return 0, 0, false
	}
	ox, oy := 0, 0
	for n, cur := 0, plane; cur != nil && n < 64; n++ {
		px, py := cur.Origin()
		ox += px
		oy += py
		cur = cur.Parent()
	}
	x, y = mx-ox, my-oy
	w, h := plane.Size()
	inside = x >= 0 && y >= 0 && x < w && y < h
	return x, y, inside
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package picker draws the shared prompt-and-list overlay used by the
// command palette and the quick switcher. Apps do not import it.
//
// Rank is the fuzzy helper the switcher uses, with the same empty-query
// rule and field join as command.Registry.Filter. The picker offers the
// prompt only printable keys, Backspace, Delete, and paste, so Ctrl+K
// never reaches widgets.Reader (which would treat it as kill-to-end).
//
// The app owns daifuku.Open, Flush, and Screen.Close. The picker never
// calls those. Draw paints planes; the app flushes afterwards.
//
// ResizeEvent is applied when the overlay is open, then Offer returns
// false so the app can relayout its own planes. Mouse events are ignored
// unless the screen was opened with WithMouse. The picker does not turn
// mouse tracking on.
package picker

import (
	"strings"
	"unicode"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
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
	plane    *daifuku.Plane
	prompt   *daifuku.Plane
	list     *daifuku.Plane
	foot     *daifuku.Plane
	reader   *widgets.Reader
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

// SetTitle replaces the overlay title. An open overlay redraws on the next Draw.
func (p *Picker) SetTitle(title string) {
	if p == nil {
		return
	}
	p.title = title
	if p.open {
		p.rebuildSelector()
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
		p.rebuildSelector()
	}
}

// Select highlights row i. An out-of-range index is ignored. An open
// overlay rebuilds the list so the highlight is visible on the next Draw.
func (p *Picker) Select(i int) {
	if p == nil || i < 0 || i >= len(p.items) {
		return
	}
	p.index = i
	if p.open {
		p.rebuildSelector()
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
	if p == nil || !p.open || p.plane == nil {
		return
	}
	st := p.theme.Styles()
	p.plane.Fill(st.Palette)
	if p.reader != nil {
		p.reader.Draw()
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
	if p.reader != nil && p.prompt != nil {
		if _, _, inside := local(p.prompt, me.X, me.Y); inside {
			p.reader.Offer(me)
		}
	}
	return Result{Consumed: true}
}

func (p *Picker) edit(ev daifuku.Event) Result {
	if p.reader == nil {
		return Result{Consumed: true}
	}
	before := p.reader.Text()
	p.reader.Offer(ev)
	after := flatten(p.reader.Text())
	if after != p.reader.Text() {
		p.reader.Clear()
		p.reader.Write(after)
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
	w, h, x, y := overlayRect(sw, sh)
	plane := p.scr.NewPlane(x, y, w, h)
	if plane == nil {
		return
	}
	st := p.theme.Styles()
	plane.SetBase(st.Palette)
	plane.Fill(st.Palette)
	plane.Raise()
	p.plane = plane

	promptH, listY, listH, footY := bands(h)
	if promptH > 0 {
		p.prompt = plane.NewPlane(0, 0, w, promptH)
		if p.prompt != nil {
			p.prompt.SetBase(st.Palette)
			rd, err := widgets.NewReader(p.prompt, widgets.ReaderOptions{
				NoWrap: true,
				Text:   st.Palette,
				Cursor: st.PaletteSelected,
			})
			if err == nil {
				if p.query != "" {
					rd.Write(p.query)
				}
				p.reader = rd
			}
		}
	}
	if listH > 0 {
		p.list = plane.NewPlane(0, listY, w, listH)
		if p.list != nil {
			p.list.SetBase(st.Palette)
		}
	}
	if footY >= 0 && footY < h {
		p.foot = plane.NewPlane(0, footY, w, 1)
		if p.foot != nil {
			p.foot.SetBase(st.Palette)
		}
	}
	p.rebuildSelector()
}

func (p *Picker) unmount() {
	if p.selector != nil {
		p.selector.Close()
		p.selector = nil
	}
	p.reader = nil
	if p.plane != nil {
		p.plane.Close()
		p.plane = nil
	}
	p.prompt = nil
	p.list = nil
	p.foot = nil
}

func (p *Picker) rebuildSelector() {
	if p.selector != nil {
		p.selector.Close()
		p.selector = nil
	}
	if p.list == nil {
		return
	}
	st := p.theme.Styles()
	items := make([]widgets.SelectorItem, len(p.items))
	for i, it := range p.items {
		items[i] = widgets.SelectorItem{Option: it.Option, Desc: it.Desc}
	}
	titleStyle := daifuku.Style{}.WithFG(p.theme.Bright).WithBG(p.theme.PaletteBG).WithAttr(daifuku.Bold)
	boxStyle := daifuku.Style{}.WithFG(p.theme.Border).WithBG(p.theme.PaletteBG)
	selected := p.index
	if selected < 0 || selected >= len(items) {
		selected = 0
	}
	sel, err := widgets.NewSelector(p.list, widgets.SelectorOptions{
		Title:         p.title,
		Items:         items,
		Selected:      selected,
		TitleStyle:    titleStyle,
		Body:          st.Palette,
		SelectedStyle: st.PaletteSelected,
		Box:           boxStyle,
	})
	if err != nil {
		return
	}
	p.selector = sel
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
	} else if p.title != "" && h > 1 {
		y = 1
	}
	if y >= h {
		return
	}
	label := p.empty
	if daifuku.StringWidth(label) > w {
		label = clip(label, w)
	}
	p.list.SetString(x, y, pad(label, w), muted)
}

func (p *Picker) drawFooter() {
	if p.foot == nil || p.footer == "" {
		return
	}
	w, _ := p.foot.Size()
	muted := daifuku.Style{}.WithFG(p.theme.Muted).WithBG(p.theme.PaletteBG)
	p.foot.SetString(0, 0, pad(p.footer, w), muted)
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

func clip(s string, cols int) string {
	if cols <= 0 || s == "" {
		return ""
	}
	if daifuku.StringWidth(s) <= cols {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		w := daifuku.StringWidth(string(r))
		if w < 1 {
			if n > 0 {
				b.WriteRune(r)
			}
			continue
		}
		if n+w > cols {
			break
		}
		b.WriteRune(r)
		n += w
	}
	return b.String()
}

func pad(s string, cols int) string {
	s = clip(s, cols)
	w := daifuku.StringWidth(s)
	if w < cols {
		s += strings.Repeat(" ", cols-w)
	}
	return s
}

func local(plane *daifuku.Plane, mx, my int) (x, y int, inside bool) {
	if plane == nil {
		return 0, 0, false
	}
	ox, oy := plane.Origin()
	// Child origin is relative to the parent overlay; add the overlay origin.
	if parent := plane.Parent(); parent != nil {
		px, py := parent.Origin()
		ox += px
		oy += py
	}
	x, y = mx-ox, my-oy
	w, h := plane.Size()
	inside = x >= 0 && y >= 0 && x < w && y < h
	return x, y, inside
}

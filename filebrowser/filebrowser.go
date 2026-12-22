// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package filebrowser is the suite file picker. It wraps
// daifuku/widgets.FileBrowser with Tokyo Night styles, inline and
// overlay use, bookmarks, and last-used paths.
//
// NewInline draws into a plane the app owns. NewOverlay is a modal
// picker on a *daifuku.Screen. Neither constructor calls Open, Flush,
// or Screen.Close. The app owns those.
//
// Offer the open overlay before the composer. While the overlay is
// open it consumes keys the app would otherwise handle, including q,
// Ctrl+P, and Ctrl+K, so the palette and the switcher stay closed.
// While the overlay is closed it consumes nothing. ResizeEvent returns
// false so the app can relayout. Escape cancels, or clears an active
// name filter first, matching FileBrowser.
//
// Mouse events are ignored unless the screen was opened with WithMouse.
// The picker does not turn mouse tracking on.
//
// Digits 1-9 jump to bookmarks when the name filter is idle. Home and
// the working directory are always the first two bookmarks. Caller
// bookmarks follow. Last-used paths are stored per app and context
// under the XDG state directory when App is set.
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	"github.com/IMetZach/daifuku/widgets"
)

const (
	overlayWidth = 64
	minOverlayW  = 8
	minOverlayH  = 6
	defaultTitle = "Files"
	footerIdle   = "enter select  esc close  1-9 jump"
	footerFilter = "enter apply  esc clear"
)

// Options configures a Browser. An empty Theme uses tokyo-night.
// An empty Root uses the last-used path for App and Context when one
// is stored, otherwise the process working directory.
type Options struct {
	Theme      theme.Theme
	Title      string
	Root       string
	Mode       Mode
	ShowHidden bool
	HideMeta   bool
	Extensions []string
	Filter     Filter
	Bookmarks  []Bookmark
	App        string
	Context    string
}

// Browser is a themed FileBrowser, either inline on a caller plane or
// as a modal overlay.
type Browser struct {
	opts      Options
	theme     theme.Theme
	inline    bool
	inert     bool
	open      bool
	scr       *daifuku.Screen
	plane     *daifuku.Plane
	list      *daifuku.Plane
	title     *daifuku.Plane
	marks     *daifuku.Plane
	foot      *daifuku.Plane
	browser   *widgets.FileBrowser
	bookmarks []Bookmark
	hits      []markHit
	path      string
	chosen    string
	confirmed bool
	done      bool
}

type markHit struct {
	x, y, w int
	index   int
}

// NewInline builds a closed picker on plane. A nil plane returns a
// browser whose Offer returns false and whose Draw is a no-op.
func NewInline(plane *daifuku.Plane, opts Options) *Browser {
	b := newBrowser(opts)
	b.inline = true
	b.plane = plane
	if plane == nil {
		b.inert = true
	}
	return b
}

// NewOverlay builds a closed modal picker. A nil screen returns a
// browser whose Offer returns false and whose Draw is a no-op.
func NewOverlay(scr *daifuku.Screen, opts Options) *Browser {
	b := newBrowser(opts)
	b.scr = scr
	if scr == nil {
		b.inert = true
	}
	return b
}

func newBrowser(opts Options) *Browser {
	th := resolveTheme(opts.Theme)
	opts.Theme = th
	if opts.Title == "" {
		opts.Title = defaultTitle
	}
	return &Browser{
		opts:      opts,
		theme:     th,
		bookmarks: mergeBookmarks(opts.Bookmarks),
	}
}

// SetTitle replaces the overlay title. An empty title restores "Files".
func (b *Browser) SetTitle(title string) {
	if b == nil {
		return
	}
	if title == "" {
		title = defaultTitle
	}
	b.opts.Title = title
}

// Open shows the picker, restores the start path, and clears a previous
// confirm or cancel.
func (b *Browser) Open() {
	if b == nil || b.inert {
		return
	}
	b.open = true
	b.done = false
	b.confirmed = false
	b.chosen = ""
	b.path = b.startPath()
	b.mount()
}

// Close hides the picker. Result is left as it was; Escape through
// Offer records a cancel first.
func (b *Browser) Close() {
	if b == nil {
		return
	}
	b.open = false
	b.unmount()
}

// IsOpen reports whether the picker is showing.
func (b *Browser) IsOpen() bool {
	return b != nil && b.open
}

// Offer handles one event. It returns true when the app should not
// handle the event. A closed picker consumes nothing. ResizeEvent
// returns false so the app can also relayout.
func (b *Browser) Offer(ev daifuku.Event) bool {
	if b == nil || b.inert || ev == nil {
		return false
	}
	if _, ok := ev.(daifuku.ResizeEvent); ok {
		if b.open {
			b.mount()
		}
		return false
	}
	if !b.open {
		return false
	}
	if _, ok := ev.(daifuku.FocusEvent); ok {
		return true
	}
	if mouse, ok := ev.(daifuku.MouseEvent); ok {
		return b.offerMouse(mouse)
	}
	if key, ok := ev.(daifuku.KeyEvent); ok {
		if b.offerBookmark(key.Key) {
			return true
		}
	}
	if b.browser == nil {
		return b.inline == false
	}
	used := b.browser.Offer(ev)
	b.syncResult()
	if b.done && !b.inline {
		b.Close()
		return true
	}
	if used {
		return true
	}
	return !b.inline
}

// Draw paints the picker. A closed picker draws nothing.
func (b *Browser) Draw() {
	if b == nil || b.inert || !b.open {
		return
	}
	if b.inline {
		if b.browser != nil {
			b.browser.Draw()
		}
		return
	}
	if b.plane == nil {
		return
	}
	st := b.theme.Styles()
	b.plane.Fill(st.Palette)
	b.drawTitle()
	b.drawBookmarks()
	if b.browser != nil {
		b.browser.Draw()
	}
	b.drawFooter()
}

// Path is the directory currently listed.
func (b *Browser) Path() string {
	if b == nil {
		return ""
	}
	if b.browser != nil {
		return b.browser.Path()
	}
	return b.path
}

// Selected is the highlighted listing entry.
func (b *Browser) Selected() (Entry, bool) {
	if b == nil || b.browser == nil {
		return Entry{}, false
	}
	return b.browser.Selected()
}

// Query is the live name filter.
func (b *Browser) Query() string {
	if b == nil || b.browser == nil {
		return ""
	}
	return b.browser.Query()
}

// Filtering reports whether slash-filter is still accepting characters.
func (b *Browser) Filtering() bool {
	return b != nil && b.browser != nil && b.browser.Filtering()
}

// Err is the last listing or navigation error, or nil.
func (b *Browser) Err() error {
	if b == nil || b.browser == nil {
		return nil
	}
	return b.browser.Err()
}

// Result reports the picker outcome. done is true after confirm or
// cancel. confirmed is true on confirm; path is the chosen absolute path.
func (b *Browser) Result() (path string, confirmed, done bool) {
	if b == nil {
		return "", false, false
	}
	return b.chosen, b.confirmed, b.done
}

// Reset clears a confirm or cancel so the picker can be used again.
func (b *Browser) Reset() {
	if b == nil {
		return
	}
	b.done = false
	b.confirmed = false
	b.chosen = ""
	if b.browser != nil {
		b.browser.Reset()
	}
}

// Reload rereads the current directory.
func (b *Browser) Reload() {
	if b == nil || b.browser == nil {
		return
	}
	b.browser.Reload()
}

// SetPath lists path. A file path opens the parent and highlights the file.
func (b *Browser) SetPath(path string) error {
	if b == nil {
		return os.ErrInvalid
	}
	if b.browser == nil {
		b.path = path
		return nil
	}
	err := b.browser.SetPath(path)
	if err == nil {
		b.path = b.browser.Path()
	}
	return err
}

// Bookmarks is the merged jump list: home, cwd, then caller bookmarks.
func (b *Browser) Bookmarks() []Bookmark {
	if b == nil {
		return nil
	}
	out := make([]Bookmark, len(b.bookmarks))
	copy(out, b.bookmarks)
	return out
}

// JumpBookmark lists bookmark i. An out-of-range index is ignored.
func (b *Browser) JumpBookmark(i int) error {
	if b == nil || i < 0 || i >= len(b.bookmarks) {
		return os.ErrInvalid
	}
	path, err := expandBookmark(b.bookmarks[i].Path)
	if err != nil {
		return err
	}
	return b.SetPath(path)
}

// Plane is the plane the picker draws on while open. Tests read cells
// from it. An inline picker returns the caller plane.
func (b *Browser) Plane() *daifuku.Plane {
	if b == nil {
		return nil
	}
	if b.inline {
		return b.plane
	}
	return b.plane
}

func (b *Browser) startPath() string {
	if root := strings.TrimSpace(b.opts.Root); root != "" {
		return root
	}
	if path, ok := LastUsed(b.opts.App, b.opts.Context); ok {
		return path
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func (b *Browser) widgetOptions() widgets.FileBrowserOptions {
	var styles widgets.FileBrowserOptions
	if b.inline {
		styles = Styles(b.theme)
	} else {
		styles = OverlayStyles(b.theme)
	}
	opts := widgets.FileBrowserOptions{
		Root:       b.path,
		Mode:       b.opts.Mode,
		ShowHidden: b.opts.ShowHidden,
		HideMeta:   b.opts.HideMeta,
		Extensions: append([]string(nil), b.opts.Extensions...),
		Filter:     b.opts.Filter,
	}
	applyStyles(&opts, styles)
	return opts
}

func (b *Browser) mount() {
	if b.inline {
		b.mountInline()
		return
	}
	b.mountOverlay()
}

func (b *Browser) mountInline() {
	if b.plane == nil {
		return
	}
	keep := b.snapshot()
	b.closeBrowser()
	br, err := widgets.NewFileBrowser(b.plane, b.widgetOptions())
	if err != nil {
		return
	}
	b.browser = br
	b.restore(keep)
}

func (b *Browser) mountOverlay() {
	if b.scr == nil {
		return
	}
	keep := b.snapshot()
	b.unmount()
	sw, sh := b.scr.Size()
	w, h, x, y := overlayRect(sw, sh)
	plane := b.scr.NewPlane(x, y, w, h)
	if plane == nil {
		return
	}
	st := b.theme.Styles()
	plane.SetBase(st.Palette)
	plane.Fill(st.Palette)
	plane.Raise()
	b.plane = plane

	titleH, markH, footH, listY, listH := overlayBands(h)
	if titleH > 0 {
		b.title = plane.NewPlane(0, 0, w, titleH)
		if b.title != nil {
			b.title.SetBase(st.Palette)
		}
	}
	if markH > 0 {
		b.marks = plane.NewPlane(0, titleH, w, markH)
		if b.marks != nil {
			b.marks.SetBase(st.Palette)
		}
	}
	if listH > 0 {
		b.list = plane.NewPlane(0, listY, w, listH)
		if b.list != nil {
			b.list.SetBase(st.Palette)
		}
	}
	if footH > 0 {
		b.foot = plane.NewPlane(0, h-footH, w, footH)
		if b.foot != nil {
			b.foot.SetBase(st.Palette)
		}
	}
	if b.list == nil {
		return
	}
	br, err := widgets.NewFileBrowser(b.list, b.widgetOptions())
	if err != nil {
		return
	}
	b.browser = br
	b.restore(keep)
}

type snap struct {
	path string
	name string
	ok   bool
}

func (b *Browser) snapshot() snap {
	var s snap
	if b.browser == nil {
		s.path = b.path
		return s
	}
	s.path = b.browser.Path()
	if e, ok := b.browser.Selected(); ok {
		s.name = e.Name
		s.ok = true
	}
	return s
}

func (b *Browser) restore(s snap) {
	if b.browser == nil {
		return
	}
	if s.path != "" && s.path != b.browser.Path() {
		_ = b.browser.SetPath(s.path)
	}
	if s.ok && s.name != "" && s.name != ".." {
		target := filepath.Join(b.browser.Path(), s.name)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			_ = b.browser.SetPath(target)
		} else {
			focusEntry(b.browser, s.name)
		}
	}
	b.path = b.browser.Path()
}

func (b *Browser) unmount() {
	b.closeBrowser()
	if !b.inline && b.plane != nil {
		b.plane.Close()
	}
	if !b.inline {
		b.plane = nil
	}
	b.list = nil
	b.title = nil
	b.marks = nil
	b.foot = nil
	b.hits = nil
}

func (b *Browser) closeBrowser() {
	if b.browser != nil {
		b.browser.Close()
		b.browser = nil
	}
}

func (b *Browser) syncResult() {
	if b.browser == nil {
		return
	}
	path, confirmed, done := b.browser.Result()
	if !done {
		return
	}
	b.done = true
	b.confirmed = confirmed
	b.chosen = path
	if confirmed && b.opts.App != "" && path != "" {
		_ = Remember(b.opts.App, b.opts.Context, path)
	}
}

func (b *Browser) offerBookmark(k daifuku.Key) bool {
	if b.Filtering() {
		return false
	}
	if k.Code != daifuku.KeyRune || k.Mod != 0 {
		return false
	}
	if k.Rune < '1' || k.Rune > '9' {
		return false
	}
	i := int(k.Rune - '1')
	if i >= len(b.bookmarks) {
		return !b.inline
	}
	_ = b.JumpBookmark(i)
	return true
}

func (b *Browser) offerMouse(me daifuku.MouseEvent) bool {
	if !b.mouseOn() {
		return false
	}
	if !b.inline && me.Action == daifuku.MousePress && me.Button == daifuku.ButtonLeft && !b.contains(me.X, me.Y) {
		b.done = true
		b.confirmed = false
		b.chosen = ""
		if b.browser != nil {
			b.browser.Reset()
		}
		b.Close()
		return true
	}
	if i, ok := b.bookmarkAt(me); ok {
		_ = b.JumpBookmark(i)
		return true
	}
	if b.browser != nil && b.browser.Offer(me) {
		b.syncResult()
		if b.done && !b.inline {
			b.Close()
		}
		return true
	}
	return !b.inline
}

func (b *Browser) mouseOn() bool {
	if b.scr != nil {
		return b.scr.Info().MouseEnabled
	}
	if b.plane != nil && b.plane.Screen() != nil {
		return b.plane.Screen().Info().MouseEnabled
	}
	return false
}

func (b *Browser) contains(x, y int) bool {
	if b.plane == nil {
		return false
	}
	ox, oy := screenOrigin(b.plane)
	w, h := b.plane.Size()
	return x >= ox && y >= oy && x < ox+w && y < oy+h
}

func (b *Browser) bookmarkAt(me daifuku.MouseEvent) (int, bool) {
	if me.Action != daifuku.MousePress || me.Button != daifuku.ButtonLeft {
		return 0, false
	}
	if b.marks == nil {
		return 0, false
	}
	ox, oy := screenOrigin(b.marks)
	x, y := me.X-ox, me.Y-oy
	_, h := b.marks.Size()
	if y < 0 || y >= h {
		return 0, false
	}
	for _, hit := range b.hits {
		if x >= hit.x && x < hit.x+hit.w {
			return hit.index, true
		}
	}
	return 0, false
}

func (b *Browser) drawTitle() {
	if b.title == nil {
		return
	}
	w, _ := b.title.Size()
	st := daifuku.Style{}.WithFG(b.theme.Bright).WithBG(b.theme.PaletteBG).WithAttr(daifuku.Bold)
	b.title.SetString(0, 0, pad(b.opts.Title, w), st)
}

func (b *Browser) drawBookmarks() {
	b.hits = b.hits[:0]
	if b.marks == nil {
		return
	}
	w, _ := b.marks.Size()
	st := daifuku.Style{}.WithFG(b.theme.Muted).WithBG(b.theme.PaletteBG)
	accent := daifuku.Style{}.WithFG(b.theme.Accent).WithBG(b.theme.PaletteBG)
	b.marks.Fill(st)
	x := 0
	for i, bm := range b.bookmarks {
		label := string(rune('1'+i)) + " " + bm.Label
		need := daifuku.StringWidth(label)
		if x > 0 {
			need += 2
		}
		if x+need > w {
			break
		}
		if x > 0 {
			b.marks.SetString(x, 0, "  ", st)
			x += 2
		}
		b.marks.SetString(x, 0, label, accent)
		b.hits = append(b.hits, markHit{x: x, y: 0, w: daifuku.StringWidth(label), index: i})
		x += daifuku.StringWidth(label)
	}
}

func (b *Browser) drawFooter() {
	if b.foot == nil {
		return
	}
	w, _ := b.foot.Size()
	muted := daifuku.Style{}.WithFG(b.theme.Muted).WithBG(b.theme.PaletteBG)
	text := footerIdle
	if b.Filtering() || b.Query() != "" {
		text = footerFilter
	}
	b.foot.SetString(0, 0, pad(text, w), muted)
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
	h = sh - 2
	if h > 18 {
		h = 18
	}
	if h < 1 {
		h = 1
	}
	x = (sw - w) / 2
	y = (sh - h) / 2
	return w, h, x, y
}

func overlayBands(h int) (titleH, markH, footH, listY, listH int) {
	if h < 1 {
		return 0, 0, 0, 0, 0
	}
	if h == 1 {
		return 0, 0, 0, 0, 1
	}
	if h == 2 {
		return 1, 0, 0, 1, 1
	}
	if h < 6 {
		return 1, 0, 1, 1, h - 2
	}
	return 1, 1, 1, 2, h - 3
}

func screenOrigin(plane *daifuku.Plane) (x, y int) {
	if plane == nil {
		return 0, 0
	}
	x, y = plane.Origin()
	for p := plane.Parent(); p != nil; p = p.Parent() {
		px, py := p.Origin()
		x += px
		y += py
	}
	return x, y
}

func focusEntry(br *widgets.FileBrowser, name string) {
	if br == nil || name == "" {
		return
	}
	br.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyHome}})
	for i := 0; i < 512; i++ {
		e, ok := br.Selected()
		if ok && e.Name == name {
			return
		}
		br.Offer(daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyDown}})
	}
}

func pad(s string, cols int) string {
	if cols <= 0 {
		return ""
	}
	if daifuku.StringWidth(s) > cols {
		s = clip(s, cols)
	}
	w := daifuku.StringWidth(s)
	if w < cols {
		s += strings.Repeat(" ", cols-w)
	}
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

# LibNuri Phase 05 — Command palette on Daifuku

**Phase:** 05 of 09
**Depends on:** Phase 03 (theme styles), Phase 04 (registry)
**Authoritative sources:** [phases/README.md](README.md), Daifuku `v0.2.0` widgets `Selector` and `Reader`, Phase 02 gap table, NuriX Phase 8 overlay notes (title `Commands`, `Ctrl+P`, about 52 cells wide)

This phase adds the shared command palette. Every NuriNet suite app opens it with `Ctrl+P`.

---

## Goal

1. Add `github.com/IMetZach/LibNuri/palette`, drawn with Daifuku planes and widgets.
2. Filter through `command.Registry.Filter`.
3. Open on `Ctrl+P`, move with arrows, confirm with Enter, dismiss with Escape or `Ctrl+P` again.
4. Color the overlay from `theme.Theme.Styles()`.
5. Leave screen lifetime and `Handler` invocation to the app.

---

## Prerequisites

- Daifuku `v0.2.0` is already required by Phase 03.
- No Daifuku change is required. The gap table in Phase 02 is the authority:
  - `widgets.Reader` consumes Enter, Up, and Down. The palette does not pass those keys to the reader.
  - `widgets.Selector` does not need `SetItems`. Rebuild the selector, or delete and re-add, when the query changes.
  - `Ctrl+P` is `key.IsCtrl('p')`. Do not require `Ctrl+Shift+P`.
- Do not import Bubble Tea, bubbles, or lipgloss.
- `command` stays free of Daifuku. The palette imports `command`.

---

## Design

### Shared picker

`internal/picker` owns the drawing both overlays use. It is not imported by apps.

- The app passes a `*daifuku.Screen` and a `theme.Theme`. The picker creates one child plane, centered, width `min(52, screen width - 2)`, height enough for the prompt, the visible rows, and a one-line footer. On a screen narrower than 8 cells or shorter than 6, the plane uses the whole screen and still draws.
- The plane is opaque. `SetBase` uses the palette background style so the app's cells do not show through the box.
- Z-order is above the app's planes. The picker raises its plane when it opens and closes the plane when it dismisses, so a closed overlay leaves no cells behind.
- Prompt: a 1-row `widgets.Reader` with `NoWrap`. Text style and cursor style come from the theme. The picker offers the reader only printable keys, Backspace, Delete, and `PasteEvent`. It does not offer Enter, Up, Down, Escape, or the open chord.
- List: a `widgets.Selector` whose items are the current filter results. Title is the overlay title. Selected style is `Styles().PaletteSelected`. Body style is `Styles().Palette`.
- Footer: a muted line, `enter run  esc close` for the palette.
- The picker does not call `Flush`. The app flushes after `Draw`.
- The picker does not call `Open` or `Close` on the screen.

### Public type

```go
package palette

type Palette struct { /* unexported */ }

func New(scr *daifuku.Screen, reg *command.Registry, th theme.Theme) *Palette

func (p *Palette) Open()
func (p *Palette) Close()
func (p *Palette) IsOpen() bool

// Offer consumes the event when the palette is open, and consumes Ctrl+P
// when it is closed. It returns true when the app should not handle the event.
func (p *Palette) Offer(ev daifuku.Event) bool

func (p *Palette) Draw()

// Chosen is the command confirmed by the last Enter. ok is false until
// a confirm happens. The app reads it, closes the palette, and calls Handler.
func (p *Palette) Chosen() (command.Command, bool)
```

Rules:

- Opening clears the query and shows `reg.Filter("")`.
- Each edit refilters. The highlight resets to the first result. An empty result list draws the prompt and a muted "no commands" row. Enter on an empty list does nothing.
- Enter sets `Chosen`, closes the overlay, and does not call `Handler`. The app calls `Handler` on its own goroutine and shows the error. The palette never executes the title as a shell command.
- Escape closes and clears `Chosen`.
- `Ctrl+P` while open closes without choosing.
- `Ctrl+P` while closed opens. The app should offer the event to the palette before the composer, so `Ctrl+P` is not typed into a message.
- Resize: on `ResizeEvent`, if open, resize and recenter the plane. Return false from `Offer` for resize so the app can also relayout. Document that choice and test it.
- Mouse is optional. If the screen was opened with `WithMouse`, a click on a row selects it and a click outside closes. If mouse tracking is off, ignore mouse events. Do not turn mouse tracking on from inside the palette.
- `Draw` on a closed palette is a no-op.
- A nil screen or nil registry returns a palette whose `Offer` returns false and whose `Draw` is a no-op. Do not panic in `Draw`. `New` may still document that both are required.

Title string: `Commands`. Apps that want `NuriX Palette` pass a setter, `SetTitle`, rather than a second widget.

### Key routing

| Key | Closed | Open |
|-----|--------|------|
| `Ctrl+P` | Open, consume | Close, consume |
| Escape | Not consumed | Close, consume |
| Up / Down / PgUp / PgDn / Home / End | Not consumed | Move list, consume |
| Enter | Not consumed | Confirm, consume |
| Printable, Backspace, Delete, paste | Not consumed | Edit query, consume |
| Anything else | Not consumed | Consume, so the app does not act under the overlay |

Consuming unknown keys while open is deliberate. The app's `q` must not quit while the palette is up.

### Multiplexer

The palette draws only through Daifuku. It does not write escape sequences. An app inside MochiMux, tmux, or screen uses the same code path: `daifuku.Open` on the pane tty, then `Offer` / `Draw` / `Flush`. No MochiMux-specific drawing belongs in this package. Notification of a command result, if an app wants one, is a separate call to `notify` and is not part of confirming a command.

---

## Tests

Headless tests use `daifuku.Open(daifuku.WithoutTTY, daifuku.WithSize(w, h), daifuku.WithInput(...), daifuku.WithOutput(...))` the way Daifuku's own tests do, or they drive `Offer` with synthesized events and read cells back with `Plane.Cell`. Do not require a real terminal in CI.

Cover:

- Closed palette ignores `q` and opens on `Ctrl+P`.
- Query `kick` leaves the matching command highlighted. Enter sets `Chosen` to that command and closes.
- Escape closes and `Chosen` is not ok.
- Empty filter result: Enter does not set `Chosen`.
- `Filter` is the registry's, not a second matcher. A description-only match still appears.
- Theme: a drawn cell in the overlay uses the theme background or palette background, not the zero style, for `tokyo-night`.
- Resize while open recenters and does not panic at 1×1, 8×6, and 80×24.
- `Handler` is not invoked by `Offer` or `Draw`.
- `command` still has no Daifuku import after this phase.

---

## Deliverables

- `palette` package and `internal/picker`.
- Tests that run with `CGO_ENABLED=0` and no real tty.
- README row: command palette widget, `Ctrl+P`.

---

## Non-goals

- Quick switcher (Phase 06). The picker can be introduced here and reused there.
- Running handlers, logging, or notifications.
- `Ctrl+Shift+P`.
- Mouse-only operation.
- Changing Daifuku.

---

## Acceptance criteria

- [ ] `Ctrl+P` opens the palette. Escape and a second `Ctrl+P` close it.
- [ ] Typing filters through `command.Registry.Filter`. Enter records the chosen command and does not call `Handler`.
- [ ] Drawing uses Daifuku planes and `theme.Styles()`. No lipgloss, no Bubble Tea, no raw ANSI in `palette` or `internal/picker`.
- [ ] The app still owns `Open`, `Flush`, and screen `Close`.
- [ ] Tests pass without a real terminal.
- [ ] Verification commands below pass.

---

## Verification

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

`gofmt -l .` prints nothing. Run `go mod download` before the `GOPROXY=off` build when the cache is cold. `go test -race` is not run with `CGO_ENABLED=0`.

Do not merge, tag, or release. Zach reviews and merges the pull request.

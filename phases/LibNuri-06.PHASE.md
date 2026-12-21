# LibNuri Phase 06 — Quick switcher on Daifuku

**Phase:** 06 of 09
**Depends on:** Phase 05 (`internal/picker`, palette key rules)
**Authoritative sources:** [phases/README.md](README.md), Phase 05 picker, NuriX Phase 8 (quick switcher titled `Jump`, `Ctrl+K`)

The quick switcher is required in every NuriNet suite app, beside the command palette. It jumps to an item the app supplies. It does not run commands.

---

## Goal

1. Add `github.com/IMetZach/LibNuri/switcher`.
2. Open it with `Ctrl+K`.
3. Reuse `internal/picker` so the palette and the switcher share one prompt, one list, and one theme mapping.
4. Let the app replace the item list each time the switcher opens, because rooms, chats, and buffers change.

---

## Prerequisites

- Phase 05 landed the picker, the 52-cell overlay, and the rule that widgets do not `Open`, `Flush`, or `Close` the screen.
- Daifuku `v0.2.0` remains sufficient. No new gap. Do not import Bubble Tea.
- `Ctrl+K` is `key.IsCtrl('k')` on Daifuku `v0.2.0`. `Cmd+K` is not a distinct Daifuku key on every terminal. The suite default in this plan is `Ctrl+K` only. Do not add a Daifuku keyboard-protocol prerequisite for `Cmd+K`.

---

## API

```go
package switcher

type Item struct {
    ID          string
    Title       string
    Description string
    Category    string
    Aliases     []string
}

type Switcher struct { /* unexported */ }

func New(scr *daifuku.Screen, th theme.Theme) *Switcher

func (s *Switcher) SetItems(items []Item)
func (s *Switcher) Open()
func (s *Switcher) Close()
func (s *Switcher) IsOpen() bool
func (s *Switcher) Offer(ev daifuku.Event) bool
func (s *Switcher) Draw()
func (s *Switcher) Chosen() (Item, bool)
func (s *Switcher) SetTitle(title string)
```

Default title: `Jump`.

`SetItems` copies the slice and each alias slice. The switcher does not call back into the app to discover items.

Filter: the same fuzzy fields as the command registry — ID, title, description, category, aliases — through `github.com/sahilm/fuzzy`. Empty query returns every item in the order `SetItems` received them. Do not import `command` from `switcher`. The item type is its own, so a room list does not pretend to be a command. The fuzzy helper can live in `internal/picker` or a tiny unexported function duplicated once; prefer one helper in `internal/picker` so ranking stays the same.

### Keys

Same routing table as the palette, with `Ctrl+K` in place of `Ctrl+P`:

| Key | Closed | Open |
|-----|--------|------|
| `Ctrl+K` | Open, consume | Close, consume |
| Escape | Not consumed | Close, consume |
| Arrows, paging, Home, End | Not consumed | Move, consume |
| Enter | Not consumed | Record `Chosen`, close, consume |
| Query editing | Not consumed | Consume |
| Other keys while open | Not consumed | Consume |

If both overlays are open, the app offers events to the one that is open. The app must not open both at once. Each widget ignores the other's chord while closed, so the app can offer every event to both. While the palette is open, `Ctrl+K` is consumed by the palette as "some other key" and does not open the switcher. While the switcher is open, `Ctrl+P` does not open the palette. Document that app-side order: offer to the open overlay first.

### Behavior

- `Open` clears the query and shows the current items.
- `SetItems` while open refilters with the current query and keeps the highlight if the chosen ID is still in the result. If it is not, highlight the first result.
- Enter on an empty list does nothing.
- `Chosen` is cleared on `Open` and on Escape.
- The switcher does not invoke anything. The app reads `Chosen` and jumps.
- Theme styles match the palette: palette background, selected row, muted footer `enter jump  esc close`.
- Resize and mouse rules match Phase 05.
- A 1×1 screen does not panic.

---

## Tests

- `Ctrl+K` opens. `Ctrl+P` does not open the switcher.
- Filter by title and by alias. Empty query returns items in input order.
- `SetItems` copies aliases. Mutating the caller's slice after `SetItems` does not change a later `Chosen`.
- Enter records the item and closes. Escape records nothing.
- `SetItems` while open keeps the highlight when the ID survives the filter.
- Drawn colors come from `tokyo-night` styles.
- `go list` for `switcher` does not import `command`, `bubbletea`, or `lipgloss`. It may import `daifuku`, `theme`, `sahilm/fuzzy`, and `internal/picker`.

---

## Deliverables

- `switcher` package.
- Picker filter helper shared with the palette if the palette's list is registry-specific today. After this phase, both overlays rank the same way.
- README row: quick switcher, `Ctrl+K`.

---

## Non-goals

- Knowing what a room, chat, or buffer is. The app maps its model to `Item`.
- Running commands.
- A third overlay (help, about, prompt). Those stay in the app until a later plan moves them.
- `Cmd+K` as a required chord.

---

## Acceptance criteria

- [ ] `Ctrl+K` opens the switcher and `Ctrl+P` does not.
- [ ] Items come only from `SetItems`. Fuzzy filter matches title and alias.
- [ ] Enter records the chosen item and invokes nothing.
- [ ] Palette and switcher share the picker. Neither writes raw ANSI.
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

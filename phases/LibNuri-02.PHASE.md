# LibNuri Phase 02 — Package audit, layout, and Daifuku boundary

**Phase:** 02 of 09
**Depends on:** Phase 01 (license and toolchain rules)
**Authoritative sources:** [phases/README.md](README.md), Daifuku `v0.2.0` (`docs/api.md`, `docs/widgets.md`, `style.go`, `widgets/selector.go`, `widgets/reader.go`), MochiMux notify wire format, NuriMeta `docs/libraries.md` (layout rules only)

This phase freezes the target layout and the breaking changes. It does not implement the new packages. Later phases implement exactly this layout unless a compile error forces a rename, which the pull request must explain.

---

## Goal

1. Audit `xdg/`, `theme/`, and `command/` against the revised architecture.
2. Name the packages that will exist when the rebuild is done.
3. List breaking API changes so NuriX and NuriMat can follow them.
4. Decide, against Daifuku `v0.2.0`, whether any capability is missing, and whether that gap belongs in Daifuku or in LibNuri.
5. State the Bubble Tea rule in concrete terms: this rebuild does not import it.

---

## Audit of the tree today

### `command`

`github.com/IMetZach/LibNuri/command` is a registry, not a widget.

- `Command` has `ID`, `Title`, `Description`, `Category`, `Aliases`, and `Handler func(ctx context.Context) error`.
- `Registry.Register` replaces an entry with the same ID.
- `All` returns a copy. `Get` looks up by ID. `Filter` fuzzy-matches ID, title, description, category, and aliases through `github.com/sahilm/fuzzy` (MIT). An empty query returns every command.
- Tests cover replace, missing ID, empty query, and a description match.
- Nothing draws, and nothing reads the keyboard. NuriX and NuriMat draw their own Bubble Tea overlays and import this registry.

Keep the registry headless. A Daifuku import here would force every caller, including a future headless MCP path, to link the TUI library.

### `theme`

`github.com/IMetZach/LibNuri/theme` embeds `themes/monokai-neon.toml` and decodes it with koanf into `lipgloss.Color` fields.

- `Default` is `"monokai-neon"`. `MonokaiNeon()` panics if the embed fails.
- `Builtin` and `Load` fall back to that theme. A missing color keeps the monokai-neon value. A file in the search path overrides the embed. An unknown name returns `MonokaiNeon()` and an error that names the theme.
- Roles are Monokai-shaped: background, foreground, comment, cyan, magenta, green, orange, yellow, purple, selection, border, status, roster, accent, palette.
- The Charmbracelet module graph (lipgloss, termenv, ansi, cellbuf) is the second TUI stack this rebuild removes.

### `xdg`

`github.com/IMetZach/LibNuri/xdg` resolves config, state, and cache homes, `ConfigDir` / `StateDir` / `CacheDir`, `SharedConfigDir` (`~/.config/nuri`), and `ExpandPath`.

- It does not create directories. Keep that.
- It treats any non-empty `XDG_*_HOME` as valid, including a relative path. The XDG Base Directory spec says a relative path is invalid and must be ignored. Phase 08 fixes that.
- `ExpandPath` expands `~` and `~/`, and joins any other relative path to the home directory. That behavior is tested and stays, with the comment kept honest.
- It does not implement `XDG_DATA_HOME` or `XDG_RUNTIME_DIR`. The notify client reads `MOCHIMUX_NOTIFY_SOCKET` and does not need a runtime-dir helper. Do not add data or runtime helpers in this rebuild.

---

## Target layout

```
command/          registry and fuzzy filter; no Daifuku import
palette/          command palette widget; imports command, theme, daifuku
switcher/         quick switcher widget; imports theme, daifuku
internal/picker/  shared prompt-and-list drawing used by palette and switcher
theme/            theme type, Tokyo Night embeds, Daifuku styles
xdg/              XDG homes and path expansion
notify/           MochiMux notification client; no Daifuku import
```

Rules, carried from NuriMeta's library notes and still right here:

- Name a package for the capability it owns. Phase numbers are not package names.
- One concern per file. Tests sit beside the file.
- `internal/picker` is not part of the public API. Apps import `palette` and `switcher`.
- Do not import `github.com/IMetZach/daifuku/internal/...`.
- Protocol clients stay in the app. LibNuri does not gain an XMPP or Matrix package.
- The app owns `daifuku.Open` and `Flush`. LibNuri widgets never call `Open` or `Close`. Daifuku allows one `Screen` per process.

Public imports when the rebuild is done:

| Import | Role |
|--------|------|
| `github.com/IMetZach/LibNuri/command` | Registry |
| `github.com/IMetZach/LibNuri/palette` | `Ctrl+P` overlay |
| `github.com/IMetZach/LibNuri/switcher` | `Ctrl+K` overlay |
| `github.com/IMetZach/LibNuri/theme` | Tokyo Night and user themes |
| `github.com/IMetZach/LibNuri/xdg` | Paths |
| `github.com/IMetZach/LibNuri/notify` | MochiMux socket client |

### Dependency policy for later phases

| Need | Module | License |
|------|--------|---------|
| Screen, planes, styles, keys | `github.com/IMetZach/daifuku` `v0.2.0` | MIT |
| Fuzzy filter | `github.com/sahilm/fuzzy` `v0.1.3` (already required) | MIT |
| User-theme TOML | `github.com/BurntSushi/toml` | MIT |

Pin Daifuku at the `v0.2.0` tag. Do not float on `main`. A later Daifuku tag is a separate bump with a reason.

Drop, once `theme` no longer references them: `github.com/charmbracelet/lipgloss` and the three `github.com/knadh/koanf` modules. koanf pulls fsnotify and mapstructure for a load-once TOML file. `BurntSushi/toml` is the parser MochiMux already uses. Do not add a file watcher.

`go mod tidy` must leave no Charmbracelet module in `go.mod` or `go.sum` after Phase 03.

---

## Daifuku v0.2.0, and what stays out of it

Daifuku `v0.2.0` is enough for every package in this plan. Bubble Tea is not a fallback for any of them.

What v0.2.0 already provides:

- `Screen`, planes, `SetString` / `SetCell`, z-order, passthrough, and `Flush` diffs. `CGO_ENABLED=0`. `go 1.27`. MIT.
- `Style` with `WithFG`, `WithBG`, `WithAttr`, and `RGB` / `Indexed`. That is the styling primitive `theme` will target. Lipgloss styles do not map onto it and should not be wrapped.
- `widgets.Selector`: a single-choice list on a caller-owned plane. `Offer` handles arrows, paging, Home, End, wheel, and clicks. Enter is not consumed.
- `widgets.Reader`: a text field. Printable keys, paste, Backspace, and Delete edit. On a 1-row plane with `NoWrap`, it is a prompt.
- `Key.IsCtrl` for `Ctrl+P` and `Ctrl+K` as C0 controls, on every profile, including tmux and screen. No Kitty keyboard negotiation is required for those two chords.
- Multiplexer profiles (`tmux`, `screen`) so an app running in a pane calls `daifuku.Open` on its tty. LibNuri does not emit its own ANSI.

Gaps, and where they belong:

| Gap | Where it belongs | Blocking? |
|-----|------------------|-----------|
| No command palette or quick switcher | LibNuri `palette` and `switcher`. These are suite UI, not terminal primitives | No |
| No fuzzy matcher | LibNuri `command`, `sahilm/fuzzy`. Daifuku's tree search is exact and is the wrong layer | No |
| No theme catalog | LibNuri `theme`. Daifuku stays a cell library | No |
| `Reader` consumes Enter, Up, and Down | LibNuri routes those keys to the list and does not `Offer` them to the reader. A single-line Reader option would be a small Daifuku convenience, not a prerequisite | No |
| `Selector` has `Add` / `Delete` and no `SetItems` | LibNuri builds a new selector when the filter changes, or deletes and re-adds. A `SetItems` method would be a small Daifuku convenience | No |
| Kitty keyboard protocol and xterm `modifyOtherKeys` are not negotiated. `Ctrl+Shift+P` is not distinct from `Ctrl+P` on many terminals | Daifuku `internal/input`, if the suite later wants that chord. Default bindings in this plan are `Ctrl+P` and `Ctrl+K`, which v0.2.0 already decodes | Not for this plan |
| No marquee widget | Not used. MochiMux owns notification display. LibNuri only writes the socket | No |

Extension rule for the implementation pull requests: if a missing behavior is a terminal primitive (input decoding, cell style, plane clipping, a generic single-line field), add it to Daifuku first and bump the tag. If it is suite policy (palette contents, Tokyo Night, `Ctrl+P`, the notify payload), add it to LibNuri. Do not import `github.com/charmbracelet/bubbletea`, `bubbles`, `lipgloss`, tcell, or notcurses to paper over a gap.

Bubble Tea fallback, stated so it is hard to miss: it is allowed only when Daifuku cannot represent the capability and a Daifuku change would not belong in a TUI library. Nothing in phases 03–08 meets that test. An implementation pull request that adds Bubble Tea without a new, specific gap is out of scope.

---

## Breaking API list

Later phases implement these. Phase 02's deliverable is the list, checked into this file, so the implementation does not invent a second shape.

| Item | Today | After the rebuild |
|------|-------|-------------------|
| License | GPL-3.0-or-later | MIT (Phase 01) |
| `theme.Default` | `monokai-neon` | `tokyo-night` |
| `theme.MonokaiNeon` | Exported fallback | Removed |
| `theme.Theme` fields | `lipgloss.Color` | `daifuku.Color`, plus `Styles()` of `daifuku.Style` |
| Missing-color base | monokai-neon | tokyo-night |
| Embedded themes | `monokai-neon` only | `tokyo-night`, `tokyo-night-storm`, `tokyo-night-light` |
| `command.Registry` | Unchanged shape | Stays. No Daifuku types |
| Palette UI | Not in this module | `palette.Palette` |
| Quick switcher | Not in this module | `switcher.Switcher` |
| `xdg` relative `XDG_*_HOME` | Accepted | Ignored, spec default used |
| Notifications | None | `notify.Send` |

`command.Command` field names stay. Apps that only call `Register`, `Filter`, `Get`, and `All` keep compiling against `command` after Phase 04. Apps that mention `lipgloss.Color`, `MonokaiNeon`, or `Default == "monokai-neon"` break at Phase 03 on purpose.

---

## Deliverables

- This phase file is the layout contract. No new Go packages in the phase-02 pull request unless a reviewer asks to land an empty package doc. Prefer to create packages in the phase that fills them.
- The Daifuku gap table above is the prerequisite list. No Daifuku change is required before Phase 03.
- The breaking-API table is what Phase 09 repeats for NuriX and NuriMat.

---

## Non-goals

- Writing widget, theme, or notify code.
- Importing Daifuku in this phase's pull request if that pull request is still plan-only. The implementation pull request for Phase 03 is the first one that adds the `require`.
- Designing a keybinding language. NuriMeta names that as future LibNuri work. It is not part of phases 01–09.
- A Bubble Tea compatibility shim.

---

## Acceptance criteria

- [ ] An implementer can name every public package and its imports from this file alone.
- [ ] The gap table names no blocking Daifuku change for `v0.2.0`.
- [ ] The Bubble Tea decision is explicit: not used.
- [ ] Breaking changes are listed before Phase 03 edits `theme`.
- [ ] Existing tests still pass. This phase does not change behavior if it lands as documentation only.

---

## Verification

If the phase-02 pull request is documentation only, the commands confirm the tree still builds:

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

`gofmt -l .` prints nothing. Run `go mod download` before the `GOPROXY=off` build when the cache is cold. `go test -race` is not run with `CGO_ENABLED=0`.

Do not merge, tag, or release. Zach reviews and merges the pull request.

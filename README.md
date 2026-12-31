# LibNuri

LibNuri is the shared Go library for the NuriNet suite. Apps import a package when more than one app can use it. Protocol clients stay in the app.

LibNuri is MIT. The license text is [LICENSE](LICENSE).

The TUI library is Daifuku, [`github.com/IMetZach/daifuku`](https://github.com/IMetZach/daifuku). Widgets draw through Daifuku. The library does not import Bubble Tea.

## Packages

| Import | What it is |
|--------|------------|
| `command` | Registry and fuzzy filter |
| `palette` | Command palette widget, `Ctrl+P` |
| `switcher` | Quick switcher widget, `Ctrl+K` |
| `theme` | Tokyo Night themes and Daifuku styles. Default `tokyo-night`. Also `tokyo-night-storm` and `tokyo-night-light` |
| `xdg` | XDG config, state, and cache directories, `~/.config/nuri`, and `~` expansion |
| `notify` | MochiMux client for `MOCHIMUX_NOTIFY_SOCKET` |
| `filebrowser` | File picker on Daifuku `widgets.FileBrowser`. Tokyo Night styles, inline and overlay, bookmarks, last-used paths |
| `ui` | Tokyo Night wrappers for Daifuku `ui`: Panel, Bar, ProgressBar, CheckList, ButtonBar, Viewport, TextInput, Select, Toggle, Form, Table, layout helpers, and a resize-safe Modal |
| `shell` | Framed app layout: full-width menu bar, optional info panel, workspace, optional output/progress, status bar |

Apps import `github.com/IMetZach/LibNuri/<package>`. `internal/picker` is shared drawing for the palette and the switcher. Apps do not import it.

`command.Registry` stores commands and fuzzy-filters them. It does not draw, bind keys, or call `Handler`. `palette.Palette` and `switcher.Switcher` take a `*daifuku.Screen` the app opened. The app owns `Open`, `Flush`, and `Screen.Close`. After Enter, the app reads `Chosen`. The palette does not call `Handler`. The switcher jumps only to items the app passed to `SetItems`.

`filebrowser.NewInline` draws into a plane the app owns. `filebrowser.NewOverlay` is a modal picker. Offer an open overlay before the composer. While it is open it consumes keys, including `Ctrl+P` and `Ctrl+K`. While it is closed it consumes nothing. Digits `1`–`9` jump to bookmarks: home, the working directory, then caller bookmarks. Last-used paths live under the app state directory when `Options.App` is set. Mouse tracking stays off unless the screen was opened with `WithMouse`.

`ui.NewPanel`, `ui.NewMenuBar`, `ui.NewStatusBar`, `ui.NewProgressBar`, `ui.NewCheckList`, `ui.NewButtonBar`, `ui.NewViewport`, `ui.NewTextInput`, `ui.NewSelect`, `ui.NewToggle`, `ui.NewForm`, and `ui.NewTable` apply Tokyo Night styles and return the Daifuku widgets. Style mappers (`PanelStyles`, `MenuBarStyles`, and the rest) are available when an app fills its own options. `ui.Split`, `ui.NewLayout`, and `ui.SyncPlanes` place rectangles and child planes; they have no theme colors. `ui.NewModal` wraps Daifuku's modal with Tokyo Night panel styles. Draw paints that themed frame, and Resize remounts a visible overlay after closing the previous plane. `InnerPlane` is the content plane clipped to the frame. Rebuild widgets bound to `Plane` or `InnerPlane` after a remount. Palette, switcher, and file-browser overlays use the same modal. Menu and status bars never print the theme name. Mouse events stay ignored unless the screen was opened with `WithMouse`.

`shell.New` lays out a full-width menu bar, an optional info panel, a framed workspace, an optional output or progress panel, and a full-width status bar. Those five bands are children of the screen root, created once with `ui.NewLayout` and moved in place on resize. A hidden optional band is clipped outside the root. The app draws into `Main`. With a registry, the shell owns the palette (`Ctrl+P`) and always owns the switcher (`Ctrl+K`). Offer events to the shell first. While a modal is visible, those chords are consumed and do not open the overlays. `Offer` does not forward keys to the menu bar; call `Menu().Offer` when the menu should handle Left, Right, Enter, or a click. `SetTheme` restyles the chrome and the overlays and keeps status-bar text, items, and the last chosen item. The menu bar shows the app title, not the theme name.

`theme.Load` reads a user TOML file, then the embed, then `tokyo-night`. Colors are `daifuku.Color`. `Theme.Styles()` returns Daifuku styles.

`xdg` returns paths. It does not create directories. An empty or relative `XDG_CONFIG_HOME`, `XDG_STATE_HOME`, or `XDG_CACHE_HOME` is ignored and the home-directory default is used.

## Changelog

Notable changes are in [CHANGELOG.md](CHANGELOG.md). The file follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Every pull request adds a bullet under **Unreleased**. A tagged release moves those bullets under a dated version heading. Agent and contributor notes are in [AGENTS.md](AGENTS.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

## Go version

The `go` line in `go.mod` is `go 1.27`, major.minor only, with no `toolchain` line. Do not bump LibNuri alone.

## Build and test

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

`gofmt -l .` prints nothing. Run `go mod download` before the `GOPROXY=off` build when the cache is cold. `go test -race` is not run with `CGO_ENABLED=0`.

GitHub Actions runs this verification set on Linux and macOS (`.github/workflows/test.yml`).

## Notifications

`notify.Send` and `notify.SendText` are a no-op outside MochiMux: they return nil and write nothing when `MOCHIMUX_NOTIFY_SOCKET` is unset or empty, or when the Unix socket cannot be dialed. The payload, including the trailing newline, is capped at 8 KiB. Title and body are never executed.

Daifuku: [https://github.com/IMetZach/daifuku](https://github.com/IMetZach/daifuku). MochiMux: [https://github.com/IMetZach/mochimux](https://github.com/IMetZach/mochimux).

## Migrating from the GPL tree

NuriX and NuriMat today import LibNuri for the registry, theme, and XDG paths, and they still draw with Bubble Tea and lipgloss. After this rebuild they need these changes. This repository does not change those apps.

| They currently use | They must change to |
|--------------------|---------------------|
| `theme.Default` `monokai-neon` | `tokyo-night` |
| `theme.MonokaiNeon()` | `theme.TokyoNight()` or `theme.Load` |
| `lipgloss.Color` fields on `theme.Theme` | `daifuku.Color` and `Theme.Styles()` |
| Their own palette overlay | `palette.Palette`, still registering commands on `command.Registry` |
| Their own quick switcher | `switcher.Switcher`, with app items passed to `SetItems` |
| Their own file dialog, if any | `filebrowser.NewInline` or `filebrowser.NewOverlay` |
| No notify client | `notify.Send` when a background event should reach MochiMux |
| GPL headers | MIT, in each app repository, on that app's own review |

`command.Registry` method names stay. `xdg` function names stay. Relative `XDG_*_HOME` values are ignored after Phase 08.

LibNuri does not ship a Bubble Tea adapter. An app that has not moved to Daifuku cannot consume `theme.Theme` after Phase 03. The app migration is a separate pull request in each app, reviewed by Zach.

NuriMeta still describes GPL, `monokai-neon`, and Bubble Tea in the 2026-12-08 bible. Updating that bible is also a separate review. This repository does not edit NuriMeta.

# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
LibNuri has no version tags yet. Until the first tag, every merged change
stays under **Unreleased**. Newest entries are listed first.

Each pull request adds a bullet under **Unreleased**. A tagged release
moves those bullets under a dated version heading and updates the compare
links at the bottom of this file.

## [Unreleased]

History below covers the repository from the initial commit on 2026-11-28
through `main` at `a1690e8` (2026-12-30), summarized from merged pull
requests #1–#21, #23, and #24. There is no GitHub pull request #22.

### Added

- This changelog, plus the running-log rule in `AGENTS.md` and `CONTRIBUTING.md`.
- Tokyo Night constructors for Daifuku `ui` Viewport, TextInput, Select, Toggle, Form, and Table, and layout aliases `Split`, `Grid`, `NewLayout`, and `SyncPlanes` (#19, 2026-12-22).
- `ui` Tokyo Night wrappers for Panel, Bar, ProgressBar, CheckList, ButtonBar, and a resize-safe Modal, and the `shell` five-band app frame with `Ctrl+P` and `Ctrl+K` (#17, 2026-12-22).
- `filebrowser`: inline and overlay picker on Daifuku `widgets.FileBrowser`, Tokyo Night styles, bookmarks, and last-used paths (#16, 2026-12-22).
- README, consumer notes for NuriX and NuriMat, and CI import checks that keep Bubble Tea and lipgloss out of the module (#14, 2026-12-21).
- `notify`: MochiMux client for `MOCHIMUX_NOTIFY_SOCKET`. A missing socket is a no-op. Payloads over 8 KiB fail. Title and body are never executed (#12, 2026-12-21).
- `switcher`: shared quick switcher overlay on `Ctrl+K` (#11, 2026-12-21).
- `palette`: shared command palette overlay on `Ctrl+P` (#10, 2026-12-21).
- Embedded Tokyo Night, Tokyo Night Storm, and Tokyo Night Light themes. Colors are `daifuku.Color`. `Theme.Styles()` returns Daifuku styles (#8, 2026-12-21).
- `theme` and `xdg` packages, and GitHub Actions tests on Linux and macOS (#3, 2026-11-28).
- `command`: shared palette registry with register, lookup, and fuzzy filter (#1, 2026-11-28).

### Changed

- Require `github.com/IMetZach/daifuku` v0.8.0. `shell.SetTheme` keeps the status bar's last chosen item (#24, 2026-12-30).
- Require Daifuku v0.7.0. Status-bar state is read through `Bar.Options()`. Palette and switcher lists hide the inner selector box (#23, 2026-12-30).
- `shell.SetTheme` keeps status text and restyles the palette and switcher in place. `shell.Offer` does not send keys to the menu bar; call `Menu().Offer` for that (#21, 2026-12-30).
- Require Daifuku v0.6.0. Palette, switcher, and file-browser overlays draw with a Tokyo Night modal. The picker prompt is `ui.TextInput` (#20, 2026-12-30).
- Require Daifuku v0.5.0. Shell bands are created once with `ui.NewLayout` and moved in place on resize (#19, 2026-12-22).
- Require Daifuku v0.4.0 for the new `ui` and `shell` packages (#17, 2026-12-22).
- Require Daifuku v0.3.0 for the file browser (#16, 2026-12-22).
- Require Daifuku v0.2.1, which fixes an event-channel shutdown race (#15, 2026-12-21).
- `xdg.ConfigHome`, `StateHome`, and `CacheHome` ignore an empty or relative `XDG_*_HOME` and use the home-directory default (#13, 2026-12-21).
- `command.Registry` copies aliases on read and write, ignores an empty ID, and adds `Unregister` and `Len` (#9, 2026-12-21).
- The default theme is `tokyo-night`. Theme files are parsed with `BurntSushi/toml` (#8, 2026-12-21).
- The license is MIT. Builds stay cgo-free and offline-capable. CI allows only MIT, BSD, Apache-2.0, and ISC dependencies (#6, 2026-12-21).
- The `go` line in `go.mod` is major.minor only (`go 1.27`), with no `toolchain` line. CI builds with `GOTOOLCHAIN=local` (#4, 2026-12-08).
- The `go` line moved from 1.24.5 to 1.27.4 (#2, 2026-11-28).

### Removed

- `monokai-neon`, `theme.MonokaiNeon`, lipgloss color fields, and the koanf theme loader (#8, 2026-12-21).
- The GPL-3.0-or-later license text (#6, 2026-12-21).

### Fixed

- File-browser tests compare paths with `filepath.EvalSymlinks`, so macOS `/var` and `/private/var` aliases of the same directory match (#18, 2026-12-22).

### Security

- `notify` writes title and body as literal text and does not run them as a command or open them as a path (#12, 2026-12-21).

[Unreleased]: https://github.com/IMetZach/LibNuri/compare/46fbacd...HEAD

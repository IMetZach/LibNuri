# LibNuri phases

Plan for rebuilding [LibNuri](https://github.com/IMetZach/LibNuri) on Daifuku under the revised NuriNet architecture. These files are the delivery checklist. They are not packages, directories of code, or release notes.

This directory is a plan only. Implementation lands in later pull requests. Zach reviews and merges those pull requests. Do not merge, tag, or release from a phase branch.

## Current tree

Inspected at `main` (`f1676ea`), after Phase 01.

| Path | Today |
|------|--------|
| `LICENSE` | MIT, `Copyright (c) 2026 Zach` |
| `go.mod` | `go 1.27`, no `toolchain` line. Direct modules: lipgloss, koanf (toml, file, v2), sahilm/fuzzy |
| `README.md` | Shared libraries; MIT; default theme `monokai-neon` |
| `command/` | Headless palette registry and fuzzy filter. No UI. No Daifuku import |
| `theme/` | Embedded `monokai-neon.toml`, loader, `lipgloss.Color` fields |
| `xdg/` | XDG config, state, and cache homes, `~/.config/nuri`, `~` expansion |
| `.github/workflows/test.yml` | `GOTOOLCHAIN=local`, major.minor `go` check, gofmt, `go mod tidy -diff`, `CGO_ENABLED=0` vet/test/build, offline build, empty cgo file list, permissive license check, `go test -race` |

There is no `notify/` package, no quick switcher, and no Daifuku dependency. Phase 02 records the layout contract, the Daifuku `v0.2.0` gap list, and the breaking-API list.

## Target

| Concern | Target |
|---------|--------|
| License | MIT, matching Daifuku and MochiMux (`Copyright (c) 2026 Zach`) |
| Toolchain | `go 1.27`, no patch, no `toolchain` line. `GOTOOLCHAIN=local`, `CGO_ENABLED=0` |
| Dependencies | Permissive only: MIT, BSD, Apache-2.0, ISC. No GPL, LGPL, or AGPL |
| TUI | Daifuku `github.com/IMetZach/daifuku` `v0.2.0`. Bubble Tea only if Daifuku cannot do the job |
| Theme | Default `tokyo-night`. Built-ins `tokyo-night-storm` and `tokyo-night-light` |
| Suite UI | Command palette (`Ctrl+P`) and quick switcher (`Ctrl+K`), both on Daifuku |
| Notifications | `notify/` client for `MOCHIMUX_NOTIFY_SOCKET` |
| Paths | `xdg/` stays the XDG helper and follows the Base Directory spec |

NuriMeta's bible, as of 2026-12-08, still records GPL-3.0-or-later, `monokai-neon`, and Bubble Tea. This plan follows the revised direction already used by Daifuku, MochiMux, and YakiPulse (MIT, Daifuku). Updating NuriMeta, NuriX, and NuriMat is a separate review. LibNuri does not change those repositories.

## Phases

| Phase | File | What it delivers |
|-------|------|------------------|
| 01 | [LibNuri-01.PHASE.md](LibNuri-01.PHASE.md) | MIT license, SPDX headers, toolchain and offline-build guardrails |
| 02 | [LibNuri-02.PHASE.md](LibNuri-02.PHASE.md) | Package audit, target layout, Daifuku gap list, breaking-API list |
| 03 | [LibNuri-03.PHASE.md](LibNuri-03.PHASE.md) | Tokyo Night theme mapped to Daifuku styles; lipgloss removed |
| 04 | [LibNuri-04.PHASE.md](LibNuri-04.PHASE.md) | Command registry kept headless; API and tests cleaned for the palette |
| 05 | [LibNuri-05.PHASE.md](LibNuri-05.PHASE.md) | Command palette widget on Daifuku, opened with `Ctrl+P` |
| 06 | [LibNuri-06.PHASE.md](LibNuri-06.PHASE.md) | Quick switcher widget on Daifuku, opened with `Ctrl+K` |
| 07 | [LibNuri-07.PHASE.md](LibNuri-07.PHASE.md) | MochiMux notification client |
| 08 | [LibNuri-08.PHASE.md](LibNuri-08.PHASE.md) | XDG helper audit and spec fixes |
| 09 | [LibNuri-09.PHASE.md](LibNuri-09.PHASE.md) | README, CI, and consumer notes for NuriX and NuriMat |

Phases 01 and 02 can be reviewed before any UI code. Phases 05 and 06 depend on 03 and 04. Phase 09 lands last.

## Verification used by every phase

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

`gofmt -l .` must print nothing. `GOPROXY=off` assumes modules are already in the module cache (`go mod download` first when the cache is cold). The race detector needs cgo in the toolchain. The library itself must still build and test with `CGO_ENABLED=0`, and `go list` must show no cgo files.

## Out of scope for this plan

- Merging, tagging, or releasing LibNuri
- Rewriting NuriX, NuriMat, NuriMeta, or MochiMux
- Moving the keybinding language into LibNuri
- Adding Bubble Tea, lipgloss, or a second TUI stack

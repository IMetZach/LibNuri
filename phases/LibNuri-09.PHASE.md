# LibNuri Phase 09 — README, CI, and consumer notes

**Phase:** 09 of 09
**Depends on:** Phases 01 through 08
**Authoritative sources:** [phases/README.md](README.md), the acceptance criteria of Phases 01–08, `.github/workflows/test.yml`

This phase makes the repository describe the library that now exists, and records what NuriX and NuriMat must change. It does not change those apps.

---

## Goal

1. Rewrite `README.md` for the MIT, Daifuku, Tokyo Night library.
2. Make CI run the full verification set from this plan.
3. Write consumer notes for the breaking changes.
4. Re-run every earlier acceptance check. Do not tag a release.

---

## README

The README states, in this order:

- LibNuri is the shared Go library for the NuriNet suite. Apps import a package when more than one app can use it. Protocol clients stay in the app.
- License is MIT. Link `LICENSE`.
- The TUI library is Daifuku, `github.com/IMetZach/daifuku`. Widgets draw through Daifuku. The library does not import Bubble Tea.
- Package table:

| Import | What it is |
|--------|------------|
| `command` | Registry and fuzzy filter |
| `palette` | Command palette widget, `Ctrl+P` |
| `switcher` | Quick switcher widget, `Ctrl+K` |
| `theme` | Tokyo Night themes and Daifuku styles. Default `tokyo-night`. Also `tokyo-night-storm` and `tokyo-night-light` |
| `xdg` | XDG config, state, and cache directories, `~/.config/nuri`, and `~` expansion |
| `notify` | MochiMux client for `MOCHIMUX_NOTIFY_SOCKET` |

- Go version: `go 1.27`, major.minor only, no `toolchain` line. Do not bump LibNuri alone.
- Build and test block, exactly the commands in the verification section.
- `notify` no-op outside MochiMux, 8 KiB cap, text is never executed.
- Link Daifuku at `https://github.com/IMetZach/daifuku` and MochiMux at `https://github.com/IMetZach/mochimux`.

Remove the sentence that says LibNuri is GPL-3.0-or-later. Remove `monokai-neon` as the default. Do not claim NuriX or NuriMat have already switched.

---

## CI

`.github/workflows/test.yml` runs on Linux and macOS, as it does today, and adds:

- `CGO_ENABLED=0` for vet, the non-race test, and build.
- `GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...` after modules are downloaded.
- `go test -race -count=1 ./...` without `CGO_ENABLED=0`.
- The major.minor `go` check and the `toolchain` rejection.
- `gofmt -l .` empty.
- `go mod tidy -diff`.
- The permissive license check from Phase 01.
- Empty cgo file list.
- Import checks:
  - `command` does not import `daifuku`, `bubbletea`, or `lipgloss`.
  - `notify` does not import `os/exec`, `daifuku`, or `bubbletea`.
  - No package imports `github.com/charmbracelet/bubbletea` or `github.com/charmbracelet/lipgloss`.

Windows is not a required CI matrix row for this phase. Daifuku supports Windows. If a later change wants a Windows job, the notify stub from Phase 07 is what makes `go test ./...` compile there. Do not add the job in this phase unless the existing workflow already has one. It does not.

---

## Consumer notes

Put these in the README under a short "Migrating from the GPL tree" section, or in the pull request description. They are notes, not a change to the app repositories.

NuriX and NuriMat today import LibNuri for the registry, theme, and XDG paths, and they still draw with Bubble Tea and lipgloss. After this rebuild:

| They currently use | They must change to |
|--------------------|---------------------|
| `theme.Default` `monokai-neon` | `tokyo-night` |
| `theme.MonokaiNeon()` | `theme.TokyoNight()` or `theme.Load` |
| `lipgloss.Color` fields on `theme.Theme` | `daifuku.Color` and `Theme.Styles()` |
| Their own palette overlay | `palette.Palette`, still registering commands on `command.Registry` |
| Their own quick switcher | `switcher.Switcher`, with app items passed to `SetItems` |
| No notify client | `notify.Send` when a background event should reach MochiMux |
| GPL headers | MIT, in each app repository, on that app's own review |

`command.Registry` method names stay. `xdg` function names stay. Relative `XDG_*_HOME` values are ignored after Phase 08.

LibNuri does not ship a Bubble Tea adapter. An app that has not moved to Daifuku cannot consume `theme.Theme` after Phase 03. The app migration is a separate pull request in each app, reviewed by Zach. This phase does not open those pull requests.

NuriMeta still describes GPL, `monokai-neon`, and Bubble Tea in the 2026-12-08 bible. Updating that bible is also a separate review. This phase does not edit NuriMeta.

---

## Final audit

Walk Phases 01–08 and confirm each acceptance list. Record any item that is still open in the pull request. Do not mark the rebuild done if a phase's acceptance list has an unchecked item.

Also confirm:

- `go.mod` is `go 1.27`, no `toolchain` line.
- Daifuku is `v0.2.0` unless a later phase recorded a newer tag and the reason.
- No GPL, LGPL, or AGPL module in `go list -m all`.
- `monokai-neon` is not the default and is not embedded.
- Palette and switcher both exist.
- `notify` no-ops without the socket.

---

## Deliverables

- README matches the rebuilt library.
- CI runs the verification set and the import checks.
- Consumer notes are in the README or the pull request.
- No version tag, no GitHub release, no merge by the implementer.

---

## Non-goals

- Porting NuriX or NuriMat.
- Editing NuriMeta.
- Publishing a module version.
- Adding a keybinding package.

---

## Acceptance criteria

- [ ] README names MIT, Daifuku, Tokyo Night, the palette, the switcher, and `notify`.
- [ ] CI runs every command in the verification section, plus the license check, the cgo file check, and the import checks.
- [ ] Consumer notes list the breaking theme API and the new packages.
- [ ] Phases 01–08 acceptance criteria still pass.
- [ ] The pull request is left open for Zach. Nothing is merged, tagged, or released by the implementer.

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

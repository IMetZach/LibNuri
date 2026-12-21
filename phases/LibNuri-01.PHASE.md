# LibNuri Phase 01 — MIT license and toolchain guardrails

**Phase:** 01 of 09
**Depends on:** nothing
**Authoritative sources:** [phases/README.md](README.md), Daifuku `CONTRIBUTING.md`, MochiMux `LICENSE`, this repository's `go.mod` and `.github/workflows/test.yml`

This phase changes the license and locks the build rules. It does not redesign packages, themes, or UI.

---

## Goal

1. Replace the repository license with the MIT text already used by Daifuku and MochiMux.
2. Mark every Go file `SPDX-License-Identifier: MIT`.
3. Keep `go 1.27` exactly as it is: major.minor only, no `toolchain` line.
4. Make offline, cgo-free builds a checked requirement, not a comment.
5. Record that every direct and transitive module must be MIT, BSD, Apache-2.0, or ISC.

---

## Current state

- Root `LICENSE` is the GNU GPL version 3 text (about 35 KB). `README.md` says "LibNuri is GPL-3.0-or-later."
- Every Go file starts with `Copyright (C) 2026 NuriNet contributors` and `SPDX-License-Identifier: GPL-3.0-or-later`.
- `go.mod` already says `go 1.27` and has no `toolchain` line. CI rejects a patch-level `go` directive and a `toolchain` line, and sets `GOTOOLCHAIN=local`.
- CI runs gofmt, `go mod tidy -diff`, `go vet`, and `go test -race`. It does not set `CGO_ENABLED=0`, does not run `GOPROXY=off go build`, and does not check dependency licenses.
- Direct modules today (`github.com/charmbracelet/lipgloss`, `github.com/knadh/koanf`, `github.com/sahilm/fuzzy`) and their known transitive modules are permissive. Phase 03 removes the Charmbracelet and koanf graph. This phase does not change `require` blocks.

NuriMeta `docs/license.md` still says the suite license is GPL-3.0-or-later. That bible is a separate repository. This phase does not edit it. The LibNuri license change is the revised ecosystem rule (Daifuku, MochiMux, and YakiPulse are already MIT). Call the NuriMeta mismatch out in the pull request so Zach can update the bible on his own review.

---

## Scope

### LICENSE

Replace `LICENSE` with the MIT license text, byte-for-byte the same body Daifuku and MochiMux ship:

```
MIT License

Copyright (c) 2026 Zach
```

followed by the standard MIT permission and warranty paragraphs. Do not keep the GPL text beside it. Do not add a second `COPYING` file.

### Source headers

Every `*.go` file, including tests, starts with:

```
// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT
```

Drop the GPL SPDX line. Do not leave a dual license.

### README

The license sentence becomes: LibNuri is MIT. The license text is `LICENSE`. Do not rewrite the package table in this phase beyond that sentence and a pointer that the default theme and TUI library change in later phases. Avoid describing the new theme as if it already exists.

### go.mod

Leave the `go` line as `go 1.27`. Do not add a patch. Do not add `toolchain`. Do not add `godebug`. Do not bump the line in LibNuri alone. A suite-wide Go bump still happens in NuriMeta's go-version procedure, across every module together.

### CI additions

Extend `.github/workflows/test.yml` without weakening the checks that already exist:

- Keep `GOTOOLCHAIN: local` at workflow scope.
- Keep the major.minor `go` directive check and the `toolchain` rejection.
- Export `CGO_ENABLED=0` for `go vet`, `go test` (the non-race run), and `go build`.
- Add `GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...` after the module cache is warm. `actions/setup-go` with `go-version-file: go.mod` downloads modules; the offline build runs after that download, not before.
- Add a license check. Prefer the same tool Daifuku uses, installed with `go install` and not added to `go.mod`:

```bash
go install github.com/google/go-licenses@v1.6.0
go-licenses check ./... \
  --allowed_licenses=MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0,ISC
```

`go-licenses` itself is Apache-2.0 and is a CI tool, not a library dependency. GPL, LGPL, AGPL, MPL, and a missing license fail the job. Daifuku's CI also allows MIT-0, 0BSD, Unlicense, and Zlib. LibNuri's rule for this rebuild is the shorter set the revised suite asked for: MIT, BSD, Apache-2.0, ISC. Do not widen it in this phase.

Also fail the build if any package reports cgo files:

```bash
test -z "$(go list -f '{{join .CgoFiles ","}}' ./...)"
```

### Race detector

`go test -race ./...` stays. Do not prefix it with `CGO_ENABLED=0`. The race detector links the race runtime through cgo even when the program imports no C. A failure of `CGO_ENABLED=0 go test -race` is expected and is not a reason to import C or to drop the cgo-free test. Both runs stay:

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
```

---

## Deliverables

- `LICENSE` is the MIT text, copyright "Copyright (c) 2026 Zach".
- SPDX headers on every Go file are MIT.
- `README.md` states MIT.
- CI enforces `go 1.27` without a patch or `toolchain` line, `CGO_ENABLED=0` test/vet/build, an offline build, an empty cgo file list, and the permissive-license check.
- `go.mod` `require` block is unchanged in this phase.

---

## Non-goals

- Adding `github.com/IMetZach/daifuku`.
- Editing `theme`, `command`, or `xdg` behavior.
- Editing NuriMeta, NuriX, or NuriMat.
- Tagging a release or opening a GitHub release.
- Vendoring modules.

---

## Acceptance criteria

- [ ] `LICENSE` matches the Daifuku/MochiMux MIT text, including `Copyright (c) 2026 Zach`.
- [ ] `rg 'GPL' --glob '!phases/**'` finds no license claim in source, README, or workflow files. Phase documents may mention GPL when describing the change.
- [ ] Every `*.go` file carries `SPDX-License-Identifier: MIT` and does not carry `GPL-3.0-or-later`.
- [ ] `awk '/^go /{print; exit}' go.mod` prints `go 1.27`.
- [ ] `grep -E '^toolchain ' go.mod` prints nothing.
- [ ] `go list -f '{{join .CgoFiles ","}}' ./...` is empty.
- [ ] The license check accepts the current module graph and would reject a GPL, LGPL, or AGPL module.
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

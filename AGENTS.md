# Agent notes — LibNuri

## Project

- **Module:** `github.com/IMetZach/LibNuri`
- **Suite:** NuriNet — https://github.com/IMetZach/NuriNet
- **License:** MIT. Every new Go file starts with the copyright line and `SPDX-License-Identifier: MIT`.
- **TUI:** Daifuku (`github.com/IMetZach/daifuku`). Do not import Bubble Tea or lipgloss.
- **Default theme:** `tokyo-night`

This repository is a Go library. Apps import a package. Protocol clients stay in the app.

## Changelog

`CHANGELOG.md` is a running log in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format.

- **Unreleased** stays at the top. Newest entries are listed first.
- Every pull request adds a short bullet under **Unreleased**, in the right category (`Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`).
- A tagged release moves the **Unreleased** bullets under a new version heading with the release date, then leaves **Unreleased** empty at the top.
- Update the compare links at the bottom of the file when a version is tagged. Do not invent a tag or a compare URL for a version that does not exist.
- Do not rewrite history that a release already recorded unless a later change corrects a factual error.
- Do not add a workflow, script, or release hook that overwrites `CHANGELOG.md`. `.github/workflows/test.yml` is the only workflow, and it must keep treating the file as source.

## Go version

The `go` line in `go.mod` is major.minor only (never a patch) and the same in every NuriNet module. Do not add a `toolchain` line. Never bump it in this repository alone. CI builds with `GOTOOLCHAIN=local`. See [conventions.md](https://github.com/IMetZach/NuriMeta/blob/main/docs/conventions.md#go-version).

## Tests

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

Do not merge, tag, or release unless Zach asks.

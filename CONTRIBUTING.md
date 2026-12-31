# Contributing

LibNuri is MIT. See [LICENSE](LICENSE). New Go files start with:

```go
// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT
```

## Changelog

Keep a running log in [CHANGELOG.md](CHANGELOG.md). The format is [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

1. Open `CHANGELOG.md`. **Unreleased** is the first heading.
2. Add one or more short bullets for what a consumer of the library would notice. Put each bullet under `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security`. Newest bullets go first in that category.
3. Commit the changelog in the same pull request as the change.
4. When a version is tagged, move every **Unreleased** bullet under a heading `## [VERSION] - YYYY-MM-DD`, add an empty **Unreleased** section above it, and set the compare links at the bottom of the file.

Do not backfill a released heading from memory. Do not replace `CHANGELOG.md` from a workflow or a generated release note. The test workflow in `.github/workflows/test.yml` does not write this file.

LibNuri has no tags yet. Until the first tag, history stays under **Unreleased**.

## Go version

The `go` line in `go.mod` is major.minor only (for example `go 1.27`), never a patch, and never a `toolchain` line. The same line is used in every NuriNet module. Do not bump LibNuri alone. Build and test with `GOTOOLCHAIN=local`.

## Tests

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

`gofmt -l .` must print nothing. GitHub Actions runs this set on Linux and macOS.

# LibNuri

Shared Go libraries for the NuriNet suite.

Apps import a package from here when more than one of them can use it. Protocol clients stay in the app. Names, layout, and license rules live in [NuriMeta](https://github.com/IMetZach/NuriMeta).

## Packages

| Import | What it is |
|--------|------------|
| `github.com/IMetZach/LibNuri/command` | Command registry and fuzzy filter. The palette widget lives in `palette` |
| `github.com/IMetZach/LibNuri/palette` | Command palette widget on Daifuku. Opens with `Ctrl+P` |
| `github.com/IMetZach/LibNuri/switcher` | Quick switcher widget on Daifuku. Opens with `Ctrl+K` |
| `github.com/IMetZach/LibNuri/theme` | Theme type and loader. The default built-in is `tokyo-night`. `tokyo-night-storm` and `tokyo-night-light` are also embedded, so a packaged binary needs no theme files |
| `github.com/IMetZach/LibNuri/xdg` | XDG config, state, and cache directories, the shared `~/.config/nuri` directory, and `~` expansion |
| `github.com/IMetZach/LibNuri/notify` | MochiMux notification client for `MOCHIMUX_NOTIFY_SOCKET`. No-op outside MochiMux |

## Go version

The `go` line in `go.mod` is major.minor only (for example `go 1.27`), never a patch, and must match every other NuriNet module. Do not add a `toolchain` line. See [conventions.md](https://github.com/IMetZach/NuriMeta/blob/main/docs/conventions.md#go-version). Never bump this line in LibNuri alone.

## Tests

```bash
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go test ./...
```

GitHub Actions runs the same with `GOTOOLCHAIN=local` on Linux and macOS for every push and pull request (`.github/workflows/test.yml`), and rejects a patch-level `go` directive or a `toolchain` line.

LibNuri is MIT. The license text is [LICENSE](LICENSE).

The command palette, the quick switcher, and the notification client are in this tree.

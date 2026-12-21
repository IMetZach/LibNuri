# LibNuri Phase 08 — XDG helper cleanup

**Phase:** 08 of 09
**Depends on:** Phase 01
**Authoritative sources:** [phases/README.md](README.md), `xdg/xdg.go`, `xdg/xdg_test.go`, XDG Base Directory Specification (config, state, and cache homes)

`xdg` stays a small path helper. This phase fixes the spec mismatch and leaves the rest of the API alone.

---

## Goal

1. Ignore a relative `XDG_CONFIG_HOME`, `XDG_STATE_HOME`, or `XDG_CACHE_HOME` and use the default, as the spec requires.
2. Keep the public function names apps already call.
3. Keep `ExpandPath` behavior that the tests already lock.
4. Do not grow the package into a config loader, a directory creator, or a MochiMux path helper.

---

## Current API

```go
const Suite = "nuri"

func ConfigHome() string
func StateHome() string
func CacheHome() string
func ConfigDir(app string) string
func StateDir(app string) string
func CacheDir(app string) string
func SharedConfigDir() string
func ExpandPath(path string) (string, error)
```

Defaults, when the env var is unset or empty:

| Function | Default |
|----------|---------|
| `ConfigHome` | `$HOME/.config` |
| `StateHome` | `$HOME/.local/state` |
| `CacheHome` | `$HOME/.cache` |

`ConfigDir(app)` is `ConfigHome()/app`. `SharedConfigDir()` is `ConfigDir("nuri")`. Theme files shared by the suite live under `~/.config/nuri/themes` by convention. This package returns the directory. It does not read themes. `theme.Load` takes the directory list from the app.

If `os.UserHomeDir` fails and the env var is unset, the current code returns the fallback relative path (`.config`, and so on). Keep that. Do not panic.

---

## Spec fix

The Base Directory spec says every path in these variables must be absolute. A relative path is invalid and the implementation must ignore it.

Today `home` returns any non-empty env value:

```go
if v := os.Getenv(env); v != "" {
    return v
}
```

Change it to:

```go
if v := os.Getenv(env); v != "" && filepath.IsAbs(v) {
    return v
}
```

An empty value already falls through to the default. A relative value now does the same. Add tests:

- `XDG_CONFIG_HOME=relative/config` with `HOME` set to a temp dir returns `filepath.Join(home, ".config")`, not `relative/config`.
- The same for state and cache.
- An absolute env value still wins, including a path that does not exist. The helper does not stat the directory.

This is a behavior change for a mis-set environment. Document it in the package comment.

---

## ExpandPath

Keep the tested cases:

| Input | Result |
|-------|--------|
| `""` and whitespace | `""` |
| `~` | home |
| `~/NuriNet` | home + `NuriNet` |
| `NuriNet/NuriX` | home + that relative path |
| `/var/tmp/../x` | `/var/x` |

Do not start resolving `~user`. `~other` is not a home-directory lookup. If the path is `~other`, the current code treats it as relative and joins it under home. Leave that behavior and do not add a user lookup. Mention it in the package comment so a caller does not expect `~other` to mean another account.

`ExpandPath` does not expand environment variables inside the path. `$HOME/x` stays a relative path and is joined under home. Do not add shell expansion.

---

## What not to add

- `XDG_DATA_HOME`, `XDG_DATA_DIRS`, `XDG_RUNTIME_DIR`. Nothing in this rebuild needs them. `notify` reads `MOCHIMUX_NOTIFY_SOCKET`.
- `os.MkdirAll`. Callers create directories when they write.
- Reading `config.toml` or theme files.
- Windows-specific known-folder logic. The functions stay path joins. On Windows, `UserHomeDir` and `filepath.Join` are enough for this helper to compile. Do not special-case `%APPDATA%` in this phase.

---

## Tests

Keep the existing three tests and add the relative-env cases. `t.Setenv` stays the way tests isolate the environment. Do not read the real home directory.

---

## Deliverables

- Spec-correct `XDG_*_HOME` handling.
- Package comment that states the relative-path rule and the `ExpandPath` rules.
- Tests for the new cases. Existing tests still pass, with the relative-env expectation updated if any test relied on the old behavior. The current tests use absolute env values or empty values, so they should not need that update.

---

## Non-goals

- Creating directories.
- Theme loading.
- Notify socket discovery.
- A breaking rename of `SharedConfigDir` or `Suite`.

---

## Acceptance criteria

- [ ] Absolute `XDG_CONFIG_HOME`, `XDG_STATE_HOME`, and `XDG_CACHE_HOME` still win.
- [ ] Empty and relative values use the home-directory default.
- [ ] `ExpandPath` cases in the table above still hold.
- [ ] The package does not create directories and does not import Daifuku.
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

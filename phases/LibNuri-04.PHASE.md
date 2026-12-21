# LibNuri Phase 04 — Command registry cleanup

**Phase:** 04 of 09
**Depends on:** Phase 01. Independent of the theme work in Phase 03, and may land beside it.
**Authoritative sources:** [phases/README.md](README.md), `command/command.go`, Phase 02 layout

The registry stays a data type. The palette widget is Phase 05. This phase makes the registry safe for that widget to sit on, without pulling Daifuku into `command`.

---

## Goal

1. Keep `Register`, `Get`, `All`, and `Filter` working as they do today.
2. Close the small API gaps the palette and the apps will hit.
3. Prove the package still has no TUI import.
4. Leave fuzzy matching on `github.com/sahilm/fuzzy` (MIT).

---

## Current behavior to preserve

From `command/command.go` and `command_test.go`:

- `Register` appends, or replaces in place when `ID` matches. Order of other commands stays.
- `All` returns a copy. Mutating the slice must not change the registry. Mutating a `Command` inside the returned slice is a shallow copy of the struct; `Aliases` still shares the backing array. Document that, and copy `Aliases` in `All` and `Get` so a caller cannot change the registry's alias list through the returned value.
- `Get` returns the zero `Command` and false for an unknown ID.
- `Filter("")` and `Filter("   ")` return every command, in registration order.
- `Filter` matches across ID, title, description, category, and aliases, joined with spaces, using `fuzzy.Find`. Result order is fuzzy rank, not registration order.
- `Handler` is stored and not invoked by the registry.

---

## API cleanups

These are the breaking or additive changes. Do them in this phase so Phase 05 does not invent a second command type.

### Keep

```go
type Command struct {
    ID          string
    Title       string
    Description string
    Category    string
    Aliases     []string
    Handler     func(ctx context.Context) error
}
```

Field names stay. Apps that composite this struct keep compiling.

### Add

- `Registry.Unregister(id string) bool` removes one command and reports whether it was present. The palette needs a way to drop a command that no longer applies. Today the only remove path is "replace", which cannot delete.
- `Registry.Len() int`.
- `Filter` treats a nil registry as empty rather than panicking. `Register` on nil may still panic; document that callers use `NewRegistry`.

### Tighten

- `Register` ignores a command whose `ID` is empty or whitespace. Return nothing; the method stays a non-error API. Add a test. An empty ID cannot be looked up and would collapse distinct commands into one slot.
- `Filter` copies aliases the same way `All` does.
- Do not sort `Filter("")` differently from `All()`. They stay equal for the same registry.
- Do not call `Handler` from `Filter`, `Get`, or `All`.

### Do not add

- Key names, Bubble Tea messages, or `daifuku.Key` in this package.
- A global registry. Each app constructs its own.
- Shell execution of `Title` or `Description`.

Fuzzy matching stays. Replacing `sahilm/fuzzy` with a hand-rolled scorer is out of scope unless the license check fails. It is MIT and already in `go.mod`.

---

## Tests

Extend `command_test.go`:

- Replace-by-ID still keeps a stable order of the other IDs.
- `Unregister` removes one ID, returns false for a missing ID, and leaves the rest in order.
- Empty ID is not stored. A second empty ID does not replace a real command.
- `All` and `Get` alias slices are independent of the registry. Appending to the returned alias slice does not change a later `Get`.
- `Filter` still finds by description and by alias.
- `Filter` on a registry with no commands returns an empty non-panic result.
- Nil registry: `All`, `Get`, `Filter`, `Len`, and `Unregister` do not panic.
- A test file in `command` does not import `daifuku`, `bubbletea`, or `lipgloss`. A small `go/packages` or import-list test is optional; `go list -f '{{join .Imports "\n"}}' github.com/IMetZach/LibNuri/command` in CI is enough if Phase 09 adds it. This phase's acceptance check can be that command.

---

## Deliverables

- `command` API as specified, tests updated, package comment still describes a registry.
- No new dependency.
- README row for `command` still says registry and fuzzy filter, and points at `palette` for the widget once Phase 05 exists. Until then, do not claim the widget is in `command`.

---

## Non-goals

- Drawing the palette.
- Binding `Ctrl+P`.
- Running `Handler`.
- Moving app command lists out of NuriX and NuriMat. Those apps register their own commands.

---

## Acceptance criteria

- [ ] Existing replace, empty-query, and description-filter behavior still holds.
- [ ] `Unregister` and the empty-ID rule are tested.
- [ ] Returned alias slices do not alias the registry's backing array.
- [ ] `go list -f '{{join .Imports "\n"}}' .` inside `command` does not list `daifuku`, `bubbletea`, or `lipgloss`.
- [ ] `github.com/sahilm/fuzzy` remains the only third-party import in the package.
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

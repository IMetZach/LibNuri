# LibNuri Phase 07 — MochiMux notification client

**Phase:** 07 of 09
**Depends on:** Phase 01. Does not depend on the widgets.
**Authoritative sources:** [phases/README.md](README.md), MochiMux `internal/notify/notify.go` (`ParsePayload`, `MaxPayload`), MochiMux Phase 05 and Phase 07 (socket path in `MOCHIMUX_NOTIFY_SOCKET`)

Apps inside a MochiMux pane discover the notify socket through the environment. This package is the client. MochiMux owns the queue, the region, and playback. LibNuri does not draw notifications.

---

## Goal

1. Add `github.com/IMetZach/LibNuri/notify`.
2. Write one JSON object `{"title":"...","body":"..."}` or a plain-text line to the Unix socket named by `MOCHIMUX_NOTIFY_SOCKET`.
3. Enforce an 8 KiB maximum payload.
4. No-op when the process is not running under MochiMux.
5. Never execute the title or the body.

---

## Wire format

Match MochiMux `ParsePayload`:

- One connection may carry one message. Write one payload and close.
- JSON form: `{"title":"Build","body":"ok"}` followed by a newline. A single JSON object is accepted with or without the newline. Always send the newline so a later multi-message write stays unambiguous.
- Plain-text form: one line, no JSON, used as the body with an empty title. `SendText` writes this form.
- Payload is the bytes written, including the newline. If that length is greater than `8 << 10`, do not dial. Return `ErrTooLarge`.
- Empty title and empty body: return `ErrEmpty` and do not dial. Whitespace-only is empty, matching the server's trim.
- The client does not parse a response. MochiMux does not send one. A successful write is success.

Do not import MochiMux. The wire format is copied as a documented contract, not as a Go dependency. MochiMux's module is an application, not a library.

---

## API

```go
package notify

const (
    EnvSocket  = "MOCHIMUX_NOTIFY_SOCKET"
    MaxPayload = 8 << 10
)

var (
    ErrEmpty    = errors.New("notify: empty payload")
    ErrTooLarge = errors.New("notify: payload exceeds 8 KiB")
)

type Message struct {
    Title string
    Body  string
}

// Send writes one JSON notification.
// If MOCHIMUX_NOTIFY_SOCKET is unset or empty, Send returns nil and writes nothing.
// If the socket cannot be dialed, Send returns nil and writes nothing.
// Send never runs Title or Body.
func Send(ctx context.Context, msg Message) error

// SendText writes one plain-text line. Same no-op rules as Send.
func SendText(ctx context.Context, body string) error
```

### No-op rules

"Not running under MochiMux" means:

- `MOCHIMUX_NOTIFY_SOCKET` is unset or empty, or
- `net.Dialer.DialContext` to that path fails (missing file, connection refused, permission denied, not a socket).

Those cases return nil. The app is not required to check the environment first. A failed dial is not logged by the library. The app may log if it wants; the library stays silent so a desktop session outside MochiMux is quiet.

These cases are errors, not no-ops:

- Payload empty or over 8 KiB. The caller asked to send something the protocol rejects.
- Context canceled or deadline exceeded before or during the write. Return the context error.
- Dial succeeded and the write failed. Return the write error. The socket existed; the message did not land.

Dial timeout: if the context has no deadline, apply a 2 second timeout for the dial and the write. A hung socket must not block the UI thread forever. The app should still call `Send` from a goroutine if it is on the event loop.

### Never execute text

- No `os/exec`, no shell, no `syscall.Exec`.
- Do not interpret title or body as a path, a URL to open, or a command name.
- JSON encoding uses `encoding/json`. A body that contains quotes is escaped, not concatenated into a shell string.
- Tests include a body such as `$(reboot)` and `; rm -rf /` and assert the bytes on the socket are the literal text, and that no child process was started. The test can check that the package source does not import `os/exec` with a `go list` import check.

### Platforms

Unix (`linux`, `darwin`, and the other `unix` build tags): dial `unix`.

Non-Unix, including Windows: `Send` and `SendText` return nil when the env var is set, because this client speaks a Unix socket and MochiMux's notify path is a Unix socket. Do not add a TCP notify path. The package must still compile with `CGO_ENABLED=0` on Windows. A build-tagged stub is enough.

Do not add `xdg` as a dependency. The socket path comes from the environment MochiMux injects. Do not guess `$XDG_RUNTIME_DIR/mochimux-<uid>/notify`.

---

## Tests

Use a temporary Unix listener in the test. Do not use a real MochiMux server.

- Unset env: `Send` returns nil, listener is not required.
- Empty env: same.
- Env set to a path that does not exist: nil.
- JSON round trip: listener reads the bytes, `json.Unmarshal` gets title and body, including a quote and a newline in the body (the newline is escaped inside JSON; the payload is still one line).
- `SendText` writes the body and a newline, not JSON.
- Payload of exactly 8 KiB including the newline is accepted. One byte more returns `ErrTooLarge` and the listener reads nothing.
- Empty message returns `ErrEmpty`.
- Canceled context returns the context error when the env points at a live listener that does not read... if the write completes immediately, cancel before the call and assert the error.
- Source import check: `notify` does not import `os/exec`, `daifuku`, or `bubbletea`.

---

## Deliverables

- `notify` package and tests.
- README row: MochiMux notification client, `MOCHIMUX_NOTIFY_SOCKET`, no-op outside MochiMux.
- No new third-party module. Standard library only.

---

## Non-goals

- Drawing the notification region. That is MochiMux.
- Queue, playback, `play-notifications`, or desktop notifiers (`notify-send`, D-Bus).
- Discovering the socket by scanning runtime directories.
- Executing or opening notification text.
- A `mochimux` CLI wrapper.

---

## Acceptance criteria

- [ ] JSON and plain text match the MochiMux wire format, including the 8 KiB cap.
- [ ] Unset env, empty env, and a missing socket return nil.
- [ ] Oversized and empty payloads return errors and write nothing.
- [ ] Title and body are never executed. The package does not import `os/exec`.
- [ ] The package builds with `CGO_ENABLED=0` and has no third-party import.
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

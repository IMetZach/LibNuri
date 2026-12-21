// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

//go:build unix

package notify

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSendMissingSocketNoop(t *testing.T) {
	t.Setenv(EnvSocket, filepath.Join(t.TempDir(), "missing"))
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatalf("missing socket: %v", err)
	}
	if err := SendText(context.Background(), "hello"); err != nil {
		t.Fatalf("missing socket text: %v", err)
	}
}

func TestSendRegularFileNoop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-socket")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvSocket, path)
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatalf("regular file: %v", err)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	path, got := serveOnce(t)
	t.Setenv(EnvSocket, path)

	msg := Message{Title: `say "hi"`, Body: "line1\nline2 \"quoted\""}
	if err := Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	payload := waitPayload(t, got)
	if len(payload) == 0 || payload[len(payload)-1] != '\n' {
		t.Fatalf("payload %q", payload)
	}
	if strings.Count(string(payload), "\n") != 1 {
		t.Fatalf("JSON payload is not one line: %q", payload)
	}
	var wire wireMessage
	if err := json.Unmarshal(payload[:len(payload)-1], &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Title != msg.Title || wire.Body != msg.Body {
		t.Fatalf("got %+v want %+v", wire, msg)
	}
}

func TestSendTextWritesPlainLine(t *testing.T) {
	path, got := serveOnce(t)
	t.Setenv(EnvSocket, path)
	if err := SendText(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	payload := waitPayload(t, got)
	if string(payload) != "hello\n" {
		t.Fatalf("text payload %q", payload)
	}
	if strings.HasPrefix(strings.TrimSpace(string(payload)), "{") {
		t.Fatal("SendText wrote JSON")
	}
}

func TestExactAndOversizeOnSocket(t *testing.T) {
	path, got := serveOnce(t)
	t.Setenv(EnvSocket, path)

	body := strings.Repeat("a", MaxPayload-1)
	if err := SendText(context.Background(), body); err != nil {
		t.Fatal(err)
	}
	payload := waitPayload(t, got)
	if len(payload) != MaxPayload {
		t.Fatalf("exact payload len %d", len(payload))
	}

	path, got = serveOnce(t)
	t.Setenv(EnvSocket, path)
	msg := Message{Title: "t", Body: strings.Repeat("x", jsonBodyLenForExactPayload(t))}
	if err := Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	payload = waitPayload(t, got)
	if len(payload) != MaxPayload {
		t.Fatalf("exact JSON payload len %d", len(payload))
	}

	path, acc := serveAccept(t)
	t.Setenv(EnvSocket, path)
	if err := SendText(context.Background(), strings.Repeat("a", MaxPayload)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversize: %v", err)
	}
	select {
	case <-acc:
		t.Fatal("listener accepted a connection for an oversized payload")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestLiteralShellTextIsNotExecuted(t *testing.T) {
	path, got := serveOnce(t)
	t.Setenv(EnvSocket, path)

	body := `$(reboot); rm -rf /`
	if err := Send(context.Background(), Message{Title: "$(reboot)", Body: body}); err != nil {
		t.Fatal(err)
	}
	payload := waitPayload(t, got)
	var wire wireMessage
	if err := json.Unmarshal(payload[:len(payload)-1], &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Title != "$(reboot)" || wire.Body != body {
		t.Fatalf("literal text changed: %+v", wire)
	}

	path, got = serveOnce(t)
	t.Setenv(EnvSocket, path)
	if err := SendText(context.Background(), body); err != nil {
		t.Fatal(err)
	}
	payload = waitPayload(t, got)
	if string(payload) != body+"\n" {
		t.Fatalf("plain literal %q", payload)
	}
}

func TestTitleOnlyAndBodyOnly(t *testing.T) {
	path, got := serveOnce(t)
	t.Setenv(EnvSocket, path)
	if err := Send(context.Background(), Message{Title: "Build"}); err != nil {
		t.Fatal(err)
	}
	payload := waitPayload(t, got)
	var wire wireMessage
	if err := json.Unmarshal(payload[:len(payload)-1], &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Title != "Build" || wire.Body != "" {
		t.Fatalf("title only: %+v", wire)
	}

	path, got = serveOnce(t)
	t.Setenv(EnvSocket, path)
	if err := Send(context.Background(), Message{Body: "ok"}); err != nil {
		t.Fatal(err)
	}
	payload = waitPayload(t, got)
	if err := json.Unmarshal(payload[:len(payload)-1], &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Title != "" || wire.Body != "ok" {
		t.Fatalf("body only: %+v", wire)
	}
}

func TestDoesNotGuessRuntimeDir(t *testing.T) {
	runtime, err := os.MkdirTemp("/tmp", "ln")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(runtime) })
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	t.Setenv(EnvSocket, "")
	guess := filepath.Join(runtime, "n")
	ln, err := net.Listen("unix", guess)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted := make(chan struct{})
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			conn.Close()
			close(accepted)
		}
	}()
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-accepted:
		t.Fatal("Send dialed a guessed runtime socket")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestCanceledContextLiveListener(t *testing.T) {
	path, acc := serveAccept(t)
	t.Setenv(EnvSocket, path)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Send(ctx, Message{Title: "Build", Body: "ok"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Send: %v", err)
	}
	select {
	case <-acc:
		t.Fatal("canceled Send dialed the listener")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestDeadlineExceeded(t *testing.T) {
	path, _ := serveOnce(t)
	t.Setenv(EnvSocket, path)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if err := Send(ctx, Message{Title: "Build", Body: "ok"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired deadline: %v", err)
	}
}

func TestPermissionDeniedNoop(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can dial a mode 000 socket")
	}
	path := shortSocketPath(t)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvSocket, path)
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatalf("permission denied: %v", err)
	}
}

func TestWriteErrorAfterDial(t *testing.T) {
	path := shortSocketPath(t)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	peerCh := make(chan net.Conn, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			peerCh <- nil
			return
		}
		peerCh <- conn
	}()

	orig := unixDial
	unixDial = func(ctx context.Context, path string) (net.Conn, error) {
		conn, err := orig(ctx, path)
		if err != nil {
			return nil, err
		}
		peer := <-peerCh
		if peer == nil {
			conn.Close()
			return nil, errors.New("accept failed")
		}
		_ = peer.Close()
		return conn, nil
	}
	t.Cleanup(func() { unixDial = orig })

	t.Setenv(EnvSocket, path)
	err = SendText(context.Background(), "hello")
	if err == nil {
		t.Fatal("write after a closed peer returned nil")
	}
	if errors.Is(err, ErrEmpty) || errors.Is(err, ErrTooLarge) {
		t.Fatalf("unexpected payload error: %v", err)
	}
}

func shortSocketPath(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ln")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return filepath.Join(dir, "n")
}

func serveOnce(t *testing.T) (string, <-chan []byte) {
	t.Helper()
	path := shortSocketPath(t)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan []byte, 1)
	go func() {
		defer ln.Close()
		conn, err := ln.Accept()
		if err != nil {
			got <- nil
			return
		}
		defer conn.Close()
		data, _ := io.ReadAll(conn)
		got <- data
	}()
	t.Cleanup(func() { ln.Close() })
	return path, got
}

func serveAccept(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	path := shortSocketPath(t)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	acc := make(chan struct{})
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		conn.Close()
		close(acc)
	}()
	t.Cleanup(func() { ln.Close() })
	return path, acc
}

func waitPayload(t *testing.T, got <-chan []byte) []byte {
	t.Helper()
	select {
	case payload := <-got:
		if payload == nil {
			t.Fatal("listener got no payload")
		}
		return payload
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for notify payload")
	}
	return nil
}

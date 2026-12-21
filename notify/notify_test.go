// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package notify

import (
	"context"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSendUnsetEnvNoop(t *testing.T) {
	t.Setenv(EnvSocket, "placeholder")
	if err := os.Unsetenv(EnvSocket); err != nil {
		t.Fatal(err)
	}
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatalf("unset env: %v", err)
	}
	if err := SendText(context.Background(), "hello"); err != nil {
		t.Fatalf("unset env text: %v", err)
	}
}

func TestSendEmptyEnvNoop(t *testing.T) {
	t.Setenv(EnvSocket, "")
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatalf("empty env: %v", err)
	}
	if err := SendText(context.Background(), "hello"); err != nil {
		t.Fatalf("empty env text: %v", err)
	}
}

func TestEmptyPayload(t *testing.T) {
	t.Setenv(EnvSocket, filepath.Join(t.TempDir(), "missing"))
	cases := []Message{
		{},
		{Title: "   ", Body: "\t\n"},
		{Title: "\n", Body: ""},
	}
	for _, msg := range cases {
		if err := Send(context.Background(), msg); !errors.Is(err, ErrEmpty) {
			t.Fatalf("Send(%+v) = %v, want ErrEmpty", msg, err)
		}
	}
	for _, body := range []string{"", "   ", "\t", "\n"} {
		if err := SendText(context.Background(), body); !errors.Is(err, ErrEmpty) {
			t.Fatalf("SendText(%q) = %v, want ErrEmpty", body, err)
		}
	}
}

func TestTooLargePayload(t *testing.T) {
	t.Setenv(EnvSocket, filepath.Join(t.TempDir(), "missing"))
	if err := SendText(context.Background(), strings.Repeat("a", MaxPayload)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("SendText oversize: %v", err)
	}
	if err := Send(context.Background(), Message{Title: "t", Body: strings.Repeat("b", MaxPayload)}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Send oversize: %v", err)
	}
}

func TestCanceledContextBeforeSend(t *testing.T) {
	t.Setenv(EnvSocket, filepath.Join(t.TempDir(), "notify"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Send(ctx, Message{Title: "Build", Body: "ok"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Send: %v", err)
	}
	if err := SendText(ctx, "hello"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled SendText: %v", err)
	}
}

func TestEncodeJSONEscapesAndFits(t *testing.T) {
	payload, err := encodeJSON(Message{Title: `say "hi"`, Body: "line1\nline2"})
	if err != nil {
		t.Fatal(err)
	}
	if payload[len(payload)-1] != '\n' {
		t.Fatal("JSON payload missing trailing newline")
	}
	if strings.Count(string(payload), "\n") != 1 {
		t.Fatalf("JSON payload is not one line: %q", payload)
	}
	var got wireMessage
	if err := json.Unmarshal(payload[:len(payload)-1], &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != `say "hi"` || got.Body != "line1\nline2" {
		t.Fatalf("round trip: %+v", got)
	}

	exact, err := encodeJSON(Message{Title: "t", Body: strings.Repeat("x", jsonBodyLenForExactPayload(t))})
	if err != nil {
		t.Fatal(err)
	}
	if len(exact) != MaxPayload {
		t.Fatalf("exact JSON payload len %d", len(exact))
	}
	if _, err := encodeJSON(Message{Title: "t", Body: strings.Repeat("x", jsonBodyLenForExactPayload(t)+1)}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("JSON one byte over: %v", err)
	}
}

func TestEncodeTextOneLine(t *testing.T) {
	payload, err := encodeText("hello")
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != "hello\n" {
		t.Fatalf("text payload %q", payload)
	}
	payload, err = encodeText(strings.Repeat("a", MaxPayload-1))
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) != MaxPayload {
		t.Fatalf("exact text payload len %d", len(payload))
	}
}

func TestNotifyImports(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", "{{join .Imports \"\\n\"}}", ".")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, imp := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if imp == "" {
			continue
		}
		if strings.Contains(imp, "os/exec") || strings.Contains(imp, "daifuku") || strings.Contains(imp, "bubbletea") || strings.Contains(imp, "xdg") {
			t.Fatalf("notify imports %s", imp)
		}
		if strings.Contains(imp, ".") {
			t.Fatalf("notify has a non-stdlib import %s", imp)
		}
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			path := strings.Trim(spec.Path.Value, `"`)
			if path == "os/exec" || strings.Contains(path, "daifuku") || strings.Contains(path, "bubbletea") {
				t.Fatalf("%s imports %s", name, path)
			}
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		for _, banned := range []string{"os/exec", "syscall.Exec", "exec.Command"} {
			if strings.Contains(text, banned) {
				t.Fatalf("%s contains %s", name, banned)
			}
		}
	}
}

func jsonBodyLenForExactPayload(t *testing.T) int {
	t.Helper()
	empty, err := json.Marshal(wireMessage{Title: "t", Body: ""})
	if err != nil {
		t.Fatal(err)
	}
	n := MaxPayload - (len(empty) + 1)
	if n < 1 {
		t.Fatal("JSON overhead exceeds MaxPayload")
	}
	return n
}

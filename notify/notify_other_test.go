// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

//go:build !unix

package notify

import (
	"context"
	"testing"
)

func TestNonUnixSendNoopWhenEnvSet(t *testing.T) {
	t.Setenv(EnvSocket, `C:\mochimux\notify`)
	if err := Send(context.Background(), Message{Title: "Build", Body: "ok"}); err != nil {
		t.Fatalf("non-unix Send: %v", err)
	}
	if err := SendText(context.Background(), "hello"); err != nil {
		t.Fatalf("non-unix SendText: %v", err)
	}
}

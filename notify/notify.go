// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package notify is the MochiMux notification client.
//
// Apps inside a MochiMux pane discover the notify socket through
// MOCHIMUX_NOTIFY_SOCKET. Send writes one JSON object
// {"title":"...","body":"..."} and a newline. SendText writes one
// plain-text line. The payload, including that newline, must be at most
// MaxPayload bytes. MochiMux owns the queue, the region, and playback.
// This package does not draw notifications and does not parse a response.
//
// Send and SendText return nil and write nothing when the process is not
// running under MochiMux: the environment variable is unset or empty, or
// the Unix socket cannot be dialed. Empty payloads and payloads over
// 8 KiB are errors. Title and body are never executed, opened, or treated
// as a path. The socket path comes only from the environment; this
// package does not guess an XDG runtime directory.
//
// On non-Unix platforms, including Windows, Send and SendText return nil
// when the environment variable is set, because MochiMux's notify path is
// a Unix socket. There is no TCP notify path.
//
// If the context has no deadline, dial and write use a 2 second timeout
// so a hung socket cannot block forever. Call Send from a goroutine when
// the caller is on a UI event loop.
package notify

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

const (
	// EnvSocket is the environment variable MochiMux injects into each pane.
	EnvSocket = "MOCHIMUX_NOTIFY_SOCKET"
	// MaxPayload is the largest notify-socket payload, including the newline.
	MaxPayload = 8 << 10

	defaultTimeout = 2 * time.Second
)

var (
	// ErrEmpty is returned when title and body have no notification text.
	ErrEmpty = errors.New("notify: empty payload")
	// ErrTooLarge is returned when the encoded payload exceeds MaxPayload.
	ErrTooLarge = errors.New("notify: payload exceeds 8 KiB")
)

// Message is one JSON notification. Title or Body may be empty, but not both.
type Message struct {
	Title string
	Body  string
}

type wireMessage struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Send writes one JSON notification to MOCHIMUX_NOTIFY_SOCKET.
// If the variable is unset or empty, Send returns nil and writes nothing.
// If the socket cannot be dialed, Send returns nil and writes nothing.
// Send never runs Title or Body.
func Send(ctx context.Context, msg Message) error {
	payload, err := encodeJSON(msg)
	if err != nil {
		return err
	}
	return send(ctx, payload)
}

// SendText writes one plain-text line. The line is the body; the title is
// empty. No-op rules match Send.
func SendText(ctx context.Context, body string) error {
	payload, err := encodeText(body)
	if err != nil {
		return err
	}
	return send(ctx, payload)
}

func encodeJSON(msg Message) ([]byte, error) {
	if emptyText(msg.Title) && emptyText(msg.Body) {
		return nil, ErrEmpty
	}
	b, err := json.Marshal(wireMessage{Title: msg.Title, Body: msg.Body})
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if len(b) > MaxPayload {
		return nil, ErrTooLarge
	}
	return b, nil
}

func encodeText(body string) ([]byte, error) {
	if emptyText(body) {
		return nil, ErrEmpty
	}
	if len(body)+1 > MaxPayload {
		return nil, ErrTooLarge
	}
	payload := make([]byte, 0, len(body)+1)
	payload = append(payload, body...)
	payload = append(payload, '\n')
	return payload, nil
}

func emptyText(s string) bool {
	return strings.TrimSpace(s) == ""
}

func send(ctx context.Context, payload []byte) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	path := os.Getenv(EnvSocket)
	if path == "" {
		return nil
	}
	return writeSocket(ctx, path, payload)
}

func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, defaultTimeout)
}

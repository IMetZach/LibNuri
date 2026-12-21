// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

//go:build unix

package notify

import (
	"context"
	"net"
	"time"
)

// unixDial dials the notify socket. Tests replace it to force a write error.
var unixDial = func(ctx context.Context, path string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", path)
}

func writeSocket(ctx context.Context, path string, payload []byte) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	conn, err := unixDial(ctx, path)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Missing file, connection refused, permission denied, or not a
		// socket: the process is not talking to a live MochiMux notify
		// listener. Stay silent.
		return nil
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.SetDeadline(time.Now())
		case <-stop:
		}
	}()

	_, err = conn.Write(payload)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	return nil
}

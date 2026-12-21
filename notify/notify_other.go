// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

//go:build !unix

package notify

import "context"

func writeSocket(ctx context.Context, path string, payload []byte) error {
	// MochiMux notify is a Unix socket. Non-Unix builds compile and no-op.
	_ = ctx
	_ = path
	_ = payload
	return nil
}

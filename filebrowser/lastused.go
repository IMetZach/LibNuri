// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/IMetZach/LibNuri/xdg"
)

const lastUsedDir = "filebrowser"

// LastUsed returns the path remembered for app and context. ok is false
// when nothing is stored, the file cannot be read, or app is empty.
// context empty is the default context.
func LastUsed(app, context string) (path string, ok bool) {
	file, err := lastUsedFile(app, context)
	if err != nil {
		return "", false
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	path = strings.TrimSpace(string(raw))
	if path == "" {
		return "", false
	}
	return path, true
}

// Remember stores path as the last-used location for app and context.
// Directories are stored as-is. A file stores its parent directory so
// the next open lists the folder the file came from. An empty app
// returns an error. The state directory is created with mode 0700 and
// the file is written with mode 0600. xdg itself does not create
// directories; Remember does, because it is writing state.
func Remember(app, context, path string) error {
	file, err := lastUsedFile(app, context)
	if err != nil {
		return err
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return os.ErrInvalid
	}
	if info, statErr := os.Stat(path); statErr == nil && !info.IsDir() {
		path = filepath.Dir(path)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(path+"\n"), 0o600)
}

func lastUsedFile(app, context string) (string, error) {
	app = sanitizeKey(app)
	if app == "" {
		return "", os.ErrInvalid
	}
	context = sanitizeKey(context)
	if context == "" {
		context = "default"
	}
	return filepath.Join(xdg.StateDir(app), lastUsedDir, context), nil
}

func sanitizeKey(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/IMetZach/LibNuri/xdg"
)

const (
	bookmarkHome = "home"
	bookmarkCwd  = "cwd"
	maxBookmarks = 9
)

// Bookmark is one quick-jump target. Label is the name drawn on the
// bookmark row. Path is expanded with xdg.ExpandPath before a jump.
type Bookmark struct {
	Label string
	Path  string
}

// Home is the home-directory bookmark.
func Home() Bookmark {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "~"
	}
	return Bookmark{Label: bookmarkHome, Path: home}
}

// Cwd is the process working-directory bookmark.
func Cwd() Bookmark {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	return Bookmark{Label: bookmarkCwd, Path: wd}
}

// DefaultBookmarks is home, then the working directory.
func DefaultBookmarks() []Bookmark {
	return []Bookmark{Home(), Cwd()}
}

func mergeBookmarks(extra []Bookmark) []Bookmark {
	out := make([]Bookmark, 0, 2+len(extra))
	seen := map[string]bool{}
	add := func(b Bookmark) {
		label := strings.TrimSpace(b.Label)
		path := strings.TrimSpace(b.Path)
		if label == "" || path == "" {
			return
		}
		key := strings.ToLower(label)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, Bookmark{Label: label, Path: path})
	}
	add(Home())
	add(Cwd())
	for _, b := range extra {
		add(b)
	}
	if len(out) > maxBookmarks {
		out = out[:maxBookmarks]
	}
	return out
}

func expandBookmark(path string) (string, error) {
	expanded, err := xdg.ExpandPath(path)
	if err != nil {
		return "", err
	}
	if expanded == "" {
		return "", os.ErrInvalid
	}
	if !filepath.IsAbs(expanded) {
		abs, err := filepath.Abs(expanded)
		if err != nil {
			return "", err
		}
		expanded = abs
	}
	return expanded, nil
}

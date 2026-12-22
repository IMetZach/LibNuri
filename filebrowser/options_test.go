// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func TestOptionHelpersModesAndExtensions(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)

	files := NewInline(plane, Files().withRoot(dir).WithExtensions("go"))
	files.Open()
	files.Draw()
	text := planeText(plane)
	if !strings.Contains(text, "keep.go") || strings.Contains(text, "note.txt") {
		t.Fatalf("files+ext\n%s", text)
	}
	if !strings.Contains(text, "sub") {
		t.Fatalf("directories should stay listed\n%s", text)
	}
	focusName(t, files, "sub")
	files.Offer(key(daifuku.KeyEnter))
	if filepath.Base(files.Path()) != "sub" {
		t.Fatal("file mode should open a directory")
	}
	if _, _, done := files.Result(); done {
		t.Fatal("opening a directory confirmed")
	}

	dirs := NewInline(plane, Dirs().withRoot(dir))
	dirs.Open()
	focusName(t, dirs, "note.txt")
	dirs.Offer(key(daifuku.KeyEnter))
	if _, _, done := dirs.Result(); done {
		t.Fatal("directory mode confirmed a file")
	}
	focusName(t, dirs, "sub")
	dirs.Offer(key(daifuku.KeyEnter))
	path, confirmed, done := dirs.Result()
	if !done || !confirmed || filepath.Base(path) != "sub" {
		t.Fatalf("dir confirm %s %v %v", path, confirmed, done)
	}

	both := NewInline(plane, Both().withRoot(dir))
	both.Open()
	if !both.Offer(runeKey(' ')) {
		t.Fatal("space")
	}
	path, confirmed, done = both.Result()
	if !done || !confirmed || path != dir {
		t.Fatalf("space cwd %s %v %v", path, confirmed, done)
	}
}

func TestWithExtensionsCopiesSlice(t *testing.T) {
	exts := []string{"go", "txt"}
	opts := Files().WithExtensions(exts...)
	exts[0] = "md"
	if opts.Extensions[0] != "go" {
		t.Fatalf("helper kept caller slice: %v", opts.Extensions)
	}
}

func TestFilterHelper(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)
	b := NewInline(plane, Files().withRoot(dir).WithFilter(func(e Entry) bool {
		return e.Name != "sub"
	}))
	b.Open()
	b.Draw()
	text := planeText(plane)
	if strings.Contains(text, "sub") {
		t.Fatalf("filter left sub\n%s", text)
	}
	if !strings.Contains(text, "note.txt") {
		t.Fatalf("filter hid a file\n%s", text)
	}
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/LibNuri/xdg"
	"github.com/IMetZach/daifuku"
)

func TestLastUsedRoundTripPerAppAndContext(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)

	dirA := t.TempDir()
	dirB := t.TempDir()
	file := filepath.Join(dirA, "note.txt")
	writeFile(t, file, "n")

	if _, ok := LastUsed("nurix", "upload"); ok {
		t.Fatal("empty store returned a path")
	}
	if err := Remember("nurix", "upload", file); err != nil {
		t.Fatal(err)
	}
	if err := Remember("nurimat", "avatar", dirB); err != nil {
		t.Fatal(err)
	}

	got, ok := LastUsed("nurix", "upload")
	if !ok || got != dirA {
		t.Fatalf("file remember stored %q ok=%v, want parent %q", got, ok, dirA)
	}
	got, ok = LastUsed("nurimat", "avatar")
	if !ok || got != dirB {
		t.Fatalf("dir remember %q ok=%v", got, ok)
	}
	if _, ok := LastUsed("nurix", "avatar"); ok {
		t.Fatal("contexts leaked")
	}

	info, err := os.Stat(filepath.Join(xdg.StateDir("nurix"), lastUsedDir, "upload"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %o", info.Mode().Perm())
	}
}

func TestLastUsedEmptyAppAndContextDefault(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if err := Remember("", "upload", t.TempDir()); err == nil {
		t.Fatal("empty app should fail")
	}
	dir := t.TempDir()
	if err := Remember("nurix", "", dir); err != nil {
		t.Fatal(err)
	}
	got, ok := LastUsed("nurix", "")
	if !ok || got != dir {
		t.Fatalf("default context %q ok=%v", got, ok)
	}
}

func TestOpenUsesLastUsedWhenRootEmpty(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	remembered := t.TempDir()
	writeFile(t, filepath.Join(remembered, "saved.txt"), "s")
	if err := Remember("nurix", "upload", remembered); err != nil {
		t.Fatal(err)
	}

	_, plane := inlinePlane(t, 48, 12, false)
	opts := Files()
	opts.App = "nurix"
	opts.Context = "upload"
	opts.Theme = theme.TokyoNight()
	b := NewInline(plane, opts)
	b.Open()
	if b.Path() != remembered {
		t.Fatalf("open path %s, want last-used %s", b.Path(), remembered)
	}

	explicit := testDir(t)
	opts.Root = explicit
	c := NewInline(plane, opts)
	c.Open()
	if c.Path() != explicit {
		t.Fatalf("explicit root lost to last-used: %s", c.Path())
	}
}

func TestConfirmRemembersDirectory(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)
	opts := Files().withRoot(dir)
	opts.App = "nurix"
	opts.Context = "upload"
	b := NewInline(plane, opts)
	b.Open()
	focusName(t, b, "note.txt")
	b.Offer(key(daifuku.KeyEnter))
	path, confirmed, done := b.Result()
	if !done || !confirmed || filepath.Base(path) != "note.txt" {
		t.Fatalf("confirm %s %v %v", path, confirmed, done)
	}
	got, ok := LastUsed("nurix", "upload")
	if !ok || got != dir {
		t.Fatalf("remembered %q ok=%v, want %s", got, ok, dir)
	}
}

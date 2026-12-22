// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultBookmarksAreHomeThenCwd(t *testing.T) {
	got := DefaultBookmarks()
	if len(got) != 2 {
		t.Fatalf("len %d", len(got))
	}
	if got[0].Label != "home" || got[1].Label != "cwd" {
		t.Fatalf("labels %+v", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Path != home {
		t.Fatalf("home %q, want %q", got[0].Path, home)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got[1].Path != wd {
		t.Fatalf("cwd %q, want %q", got[1].Path, wd)
	}
}

func TestMergeBookmarksKeepsCallerEntries(t *testing.T) {
	extra := filepath.Join(t.TempDir(), "shots")
	if err := os.Mkdir(extra, 0o755); err != nil {
		t.Fatal(err)
	}
	merged := mergeBookmarks([]Bookmark{
		{Label: "home", Path: "/ignored"},
		{Label: "shots", Path: extra},
		{Label: "", Path: extra},
	})
	if len(merged) != 3 {
		t.Fatalf("merged %+v", merged)
	}
	if merged[0].Label != "home" || merged[1].Label != "cwd" || merged[2].Label != "shots" {
		t.Fatalf("order %+v", merged)
	}
	if merged[2].Path != extra {
		t.Fatalf("caller path %q", merged[2].Path)
	}
}

func TestDigitJumpAndCallerBookmark(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	work := t.TempDir()
	shots := t.TempDir()
	writeFile(t, filepath.Join(home, "from-home.txt"), "h")
	writeFile(t, filepath.Join(work, "from-cwd.txt"), "c")
	writeFile(t, filepath.Join(shots, "pic.png"), "p")

	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })

	_, plane := inlinePlane(t, 48, 12, false)
	opts := Files().withRoot(work)
	opts.Bookmarks = []Bookmark{{Label: "shots", Path: shots}}
	b := NewInline(plane, opts)
	b.Open()

	marks := b.Bookmarks()
	if len(marks) != 3 || marks[2].Label != "shots" {
		t.Fatalf("bookmarks %+v", marks)
	}

	if !b.Offer(runeKey('1')) {
		t.Fatal("1 was not consumed")
	}
	if b.Path() != home {
		t.Fatalf("jump home %s, want %s", b.Path(), home)
	}

	if !b.Offer(runeKey('2')) {
		t.Fatal("2 was not consumed")
	}
	if b.Path() != work {
		t.Fatalf("jump cwd %s, want %s", b.Path(), work)
	}

	if !b.Offer(runeKey('3')) {
		t.Fatal("3 was not consumed")
	}
	if b.Path() != shots {
		t.Fatalf("jump shots %s, want %s", b.Path(), shots)
	}

	if err := b.JumpBookmark(0); err != nil {
		t.Fatal(err)
	}
	if b.Path() != home {
		t.Fatalf("JumpBookmark home %s", b.Path())
	}
}

func TestFilterKeepsDigits(t *testing.T) {
	dir := testDir(t)
	_, plane := inlinePlane(t, 48, 12, false)
	b := NewInline(plane, Files().withRoot(dir))
	b.Open()
	if !b.Offer(runeKey('/')) || !b.Filtering() {
		t.Fatal("slash")
	}
	if !b.Offer(runeKey('1')) {
		t.Fatal("digit in filter")
	}
	if b.Query() != "1" {
		t.Fatalf("query %q", b.Query())
	}
	if b.Path() != dir {
		t.Fatalf("filter digit jumped to %s", b.Path())
	}
}

func TestOverlayDrawsBookmarkRow(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	b.Draw()
	text := overlayText(b)
	if !strings.Contains(text, "1 home") || !strings.Contains(text, "2 cwd") {
		t.Fatalf("bookmark row missing\n%s", text)
	}
}

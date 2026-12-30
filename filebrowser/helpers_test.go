// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

// samePath reports whether two filesystem paths name the same location.
// On macOS, t.TempDir and os.Getwd can disagree on the /var vs /private/var
// symlink, so the comparison uses EvalSymlinks rather than string equality.
func samePath(t *testing.T, got, want string) {
	t.Helper()
	if resolvePath(t, got) != resolvePath(t, want) {
		t.Fatalf("path %s, want %s", got, want)
	}
}

func resolvePath(t *testing.T, path string) string {
	t.Helper()
	if path == "" {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("EvalSymlinks %s: %v", path, err)
	}
	return resolved
}

func testDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "note.txt"), "n")
	writeFile(t, filepath.Join(dir, "keep.go"), "g")
	writeFile(t, filepath.Join(dir, "sub", "inside.txt"), "i")
	return dir
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func openScreen(t *testing.T, w, h int) *daifuku.Screen {
	t.Helper()
	return openScreenOpts(t, w, h, false)
}

func openScreenMouse(t *testing.T, w, h int) *daifuku.Screen {
	t.Helper()
	return openScreenOpts(t, w, h, true)
}

func openScreenOpts(t *testing.T, w, h int, mouse bool) *daifuku.Screen {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pr.Close()
		pw.Close()
	})
	opts := []daifuku.Option{
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(w, h),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
	}
	if mouse {
		opts = append(opts, daifuku.WithMouse(daifuku.MouseButtons))
	}
	scr, err := daifuku.Open(opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { scr.Close() })
	return scr
}

func inlinePlane(t *testing.T, w, h int, mouse bool) (*daifuku.Screen, *daifuku.Plane) {
	t.Helper()
	scr := openScreenOpts(t, w, h, mouse)
	plane := scr.NewPlane(0, 0, w, h)
	if plane == nil {
		t.Fatal("plane")
	}
	return scr, plane
}

func runeKey(r rune) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r}}
}

func ctrl(r rune) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: daifuku.KeyRune, Rune: r, Mod: daifuku.ModCtrl}}
}

func key(c daifuku.KeyCode) daifuku.KeyEvent {
	return daifuku.KeyEvent{Key: daifuku.Key{Code: c}}
}

func planeText(p *daifuku.Plane) string {
	if p == nil {
		return ""
	}
	w, h := p.Size()
	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cell, ok := p.Cell(x, y)
			if !ok || cell.Text == "" {
				b.WriteByte(' ')
				continue
			}
			b.WriteString(cell.Text)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func overlayText(b *Browser) string {
	if b == nil {
		return ""
	}
	return planeText(b.Plane()) + planeText(b.marks) + planeText(b.list) + planeText(b.foot)
}

func focusName(t *testing.T, b *Browser, name string) {
	t.Helper()
	b.Offer(key(daifuku.KeyHome))
	for i := 0; i < 64; i++ {
		e, ok := b.Selected()
		if ok && e.Name == name {
			return
		}
		b.Offer(key(daifuku.KeyDown))
	}
	t.Fatalf("could not focus %s", name)
}

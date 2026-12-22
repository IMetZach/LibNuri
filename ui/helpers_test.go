// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/IMetZach/daifuku"
)

func openScreen(t *testing.T, w, h int) *daifuku.Screen {
	t.Helper()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pr.Close()
		pw.Close()
	})
	scr, err := daifuku.Open(
		daifuku.WithInput(pr),
		daifuku.WithOutput(&bytes.Buffer{}),
		daifuku.WithSize(w, h),
		daifuku.WithoutTTY(),
		daifuku.WithProfile("kitty"),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { scr.Close() })
	return scr
}

func openPlane(t *testing.T, w, h int) (*daifuku.Screen, *daifuku.Plane) {
	t.Helper()
	scr := openScreen(t, w, h)
	plane := scr.NewPlane(0, 0, w, h)
	if plane == nil {
		t.Fatal("plane")
	}
	return scr, plane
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

func planeRow(p *daifuku.Plane, y int) string {
	if p == nil {
		return ""
	}
	w, h := p.Size()
	if y < 0 || y >= h {
		return ""
	}
	var b strings.Builder
	for x := 0; x < w; x++ {
		cell, ok := p.Cell(x, y)
		if !ok || cell.Text == "" {
			b.WriteByte(' ')
			continue
		}
		b.WriteString(cell.Text)
	}
	return b.String()
}

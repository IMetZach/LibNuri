// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package paint holds the clip and pad helpers shared by LibNuri overlays.
// Width is measured with daifuku.StringWidth. Apps do not import this package.
package paint

import (
	"strings"

	"github.com/IMetZach/daifuku"
)

// Clip shortens s so its display width is at most cols. A non-positive
// width or an empty string returns "". Combining marks stay with the
// preceding kept rune.
func Clip(s string, cols int) string {
	if cols <= 0 || s == "" {
		return ""
	}
	if daifuku.StringWidth(s) <= cols {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		w := daifuku.StringWidth(string(r))
		if w < 1 {
			if n > 0 {
				b.WriteRune(r)
			}
			continue
		}
		if n+w > cols {
			break
		}
		b.WriteRune(r)
		n += w
	}
	return b.String()
}

// Pad clips s to cols and then fills the remainder with spaces so the
// result is exactly cols cells wide. A non-positive width returns "".
func Pad(s string, cols int) string {
	if cols <= 0 {
		return ""
	}
	s = Clip(s, cols)
	w := daifuku.StringWidth(s)
	if w < cols {
		s += strings.Repeat(" ", cols-w)
	}
	return s
}

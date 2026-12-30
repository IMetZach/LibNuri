// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package paint

import "testing"

func TestClipAndPadUseDisplayWidth(t *testing.T) {
	if got := Clip("abcdef", 3); got != "abc" {
		t.Fatalf("clip %q", got)
	}
	if got := Clip("ab", 0); got != "" {
		t.Fatalf("clip empty width %q", got)
	}
	if got := Pad("ab", 4); got != "ab  " {
		t.Fatalf("pad %q", got)
	}
	if got := Pad("abcdef", 3); got != "abc" {
		t.Fatalf("pad clip %q", got)
	}
}

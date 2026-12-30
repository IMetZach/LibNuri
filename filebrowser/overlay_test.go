package filebrowser

import (
	"strings"
	"testing"
)

func TestOverlayDrawsThemedPanelWithoutThemeName(t *testing.T) {
	dir := testDir(t)
	scr := openScreen(t, 80, 24)
	b := NewOverlay(scr, Files().withRoot(dir))
	b.Open()
	b.Draw()
	text := overlayText(b)
	if !strings.Contains(text, "┌") || !strings.Contains(text, "Files") {
		t.Fatalf("missing panel frame or title:\n%s", text)
	}
	if !strings.Contains(text, "1 home") {
		t.Fatalf("bookmarks missing:\n%s", text)
	}
	if strings.Contains(strings.ToLower(text), "tokyo") {
		t.Fatalf("theme name painted:\n%s", text)
	}
}

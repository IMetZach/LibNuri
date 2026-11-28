// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestMonokaiNeonIsEmbedded(t *testing.T) {
	m := MonokaiNeon()
	want := map[string][2]lipgloss.Color{
		"background":       {m.Background, "#272822"},
		"foreground":       {m.Foreground, "#F8F8F2"},
		"cyan":             {m.Cyan, "#66D9EF"},
		"magenta":          {m.Magenta, "#F92672"},
		"status_bg":        {m.StatusBG, "#1B1C18"},
		"palette_selected": {m.PaletteSelected, "#66D9EF"},
	}
	if m.Name != Default {
		t.Fatalf("name %q", m.Name)
	}
	for key, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %q, want %q", key, pair[0], pair[1])
		}
	}
}

func TestLoadDefaultWithoutFiles(t *testing.T) {
	for _, name := range []string{"", Default} {
		got, err := Load(name, []string{t.TempDir(), ""})
		if err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		if got != MonokaiNeon() {
			t.Fatalf("%q: %+v", name, got)
		}
	}
	if _, ok := Builtin(""); !ok {
		t.Fatal("empty name is the default built-in")
	}
}

func TestLoadFileOverridesAndKeepsMissingColors(t *testing.T) {
	user, shared := t.TempDir(), t.TempDir()
	write(t, shared, "dusk.toml", "name = \"dusk-shared\"\n[colors]\ncyan = \"#000001\"\n")
	write(t, user, "dusk.toml", "name = \"dusk\"\n[colors]\ncyan = \"#123456\"\n")
	got, err := Load("dusk", []string{user, shared})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "dusk" || got.Cyan != "#123456" {
		t.Fatalf("first directory wins: %+v", got)
	}
	if got.Background != MonokaiNeon().Background {
		t.Fatalf("missing color keeps monokai-neon: %q", got.Background)
	}
}

func TestLoadFileReplacesBuiltin(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, Default+".toml", "[colors]\naccent = \"#ABCDEF\"\n")
	got, err := Load(Default, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if got.Accent != "#ABCDEF" || got.Name != Default {
		t.Fatalf("%+v", got)
	}
}

func TestLoadUnknownFallsBack(t *testing.T) {
	got, err := Load("missing", []string{t.TempDir()})
	if err == nil {
		t.Fatal("want an error that names the theme")
	}
	if got != MonokaiNeon() {
		t.Fatalf("fallback: %+v", got)
	}
}

func TestLoadBadFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "broken.toml", "[colors\n")
	if _, err := Load("broken", []string{dir}); err == nil {
		t.Fatal("want a parse error")
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

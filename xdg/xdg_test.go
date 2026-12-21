// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package xdg

import (
	"path/filepath"
	"testing"
)

func TestHomesFollowEnvironment(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x/config")
	t.Setenv("XDG_STATE_HOME", "/x/state")
	t.Setenv("XDG_CACHE_HOME", "/x/cache")
	cases := map[string][2]string{
		"config": {ConfigDir("nurix"), "/x/config/nurix"},
		"state":  {StateDir("nurimat"), "/x/state/nurimat"},
		"cache":  {CacheDir("nurix"), "/x/cache/nurix"},
		"shared": {SharedConfigDir(), "/x/config/nuri"},
	}
	for name, c := range cases {
		if c[0] != filepath.FromSlash(c[1]) {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
}

func TestHomesDefaultUnderHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	cases := map[string][2]string{
		"config": {ConfigHome(), filepath.Join(home, ".config")},
		"state":  {StateHome(), filepath.Join(home, ".local", "state")},
		"cache":  {CacheHome(), filepath.Join(home, ".cache")},
	}
	for name, c := range cases {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
}

func TestHomesIgnoreRelativeEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/config")
	t.Setenv("XDG_STATE_HOME", "relative/state")
	t.Setenv("XDG_CACHE_HOME", "relative/cache")
	cases := map[string][2]string{
		"config": {ConfigHome(), filepath.Join(home, ".config")},
		"state":  {StateHome(), filepath.Join(home, ".local", "state")},
		"cache":  {CacheHome(), filepath.Join(home, ".cache")},
	}
	for name, c := range cases {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
}

func TestHomesAbsoluteEnvironmentWins(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(home, "missing-config")
	state := filepath.Join(home, "missing-state")
	cache := filepath.Join(home, "missing-cache")
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_CACHE_HOME", cache)
	cases := map[string][2]string{
		"config": {ConfigHome(), config},
		"state":  {StateHome(), state},
		"cache":  {CacheHome(), cache},
	}
	for name, c := range cases {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
}

func TestExpandPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cases := map[string]string{
		"":              "",
		"   ":           "",
		"~":             home,
		"~/NuriNet":     filepath.Join(home, "NuriNet"),
		"NuriNet/NuriX": filepath.Join(home, "NuriNet", "NuriX"),
		"/var/tmp/../x": "/var/x",
		"~other":        filepath.Join(home, "~other"),
		"$HOME/x":       filepath.Join(home, "$HOME", "x"),
	}
	for in, want := range cases {
		got, err := ExpandPath(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if got != want {
			t.Errorf("ExpandPath(%q) = %q, want %q", in, got, want)
		}
	}
}

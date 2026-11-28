// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

// Package xdg resolves the XDG config, state, and cache directories that
// NuriNet apps share.
package xdg

import (
	"os"
	"path/filepath"
	"strings"
)

// Suite is the directory name for config every NuriNet app reads,
// such as ~/.config/nuri/themes.
const Suite = "nuri"

// ConfigHome returns $XDG_CONFIG_HOME or ~/.config.
func ConfigHome() string { return home("XDG_CONFIG_HOME", ".config") }

// StateHome returns $XDG_STATE_HOME or ~/.local/state.
func StateHome() string { return home("XDG_STATE_HOME", filepath.Join(".local", "state")) }

// CacheHome returns $XDG_CACHE_HOME or ~/.cache.
func CacheHome() string { return home("XDG_CACHE_HOME", ".cache") }

// ConfigDir is ~/.config/<app>.
func ConfigDir(app string) string { return filepath.Join(ConfigHome(), app) }

// StateDir is ~/.local/state/<app>.
func StateDir(app string) string { return filepath.Join(StateHome(), app) }

// CacheDir is ~/.cache/<app>.
func CacheDir(app string) string { return filepath.Join(CacheHome(), app) }

// SharedConfigDir is ~/.config/nuri.
func SharedConfigDir() string { return ConfigDir(Suite) }

// ExpandPath resolves ~ and a relative path against the home directory.
// An empty path stays empty.
func ExpandPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if path == "~" {
		return userHome, nil
	}
	path = strings.TrimPrefix(path, "~/")
	return filepath.Clean(filepath.Join(userHome, path)), nil
}

func home(env, fallback string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return fallback
	}
	return filepath.Join(userHome, fallback)
}

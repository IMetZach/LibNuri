// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package xdg resolves the XDG config, state, and cache directories that
// NuriNet apps share.
//
// ConfigHome, StateHome, and CacheHome return $XDG_CONFIG_HOME,
// $XDG_STATE_HOME, and $XDG_CACHE_HOME when those values are absolute.
// The Base Directory spec requires an absolute path. An empty or relative
// value is ignored and the default under the home directory is used:
// ~/.config, ~/.local/state, and ~/.cache. A relative value used to be
// returned as-is. If the home directory cannot be resolved and the env
// var is unset, empty, or relative, the fallback is the relative default
// (.config, and so on). The helper does not create directories and does
// not stat the path, so an absolute env value wins even when that
// directory does not exist.
//
// ExpandPath trims space. An empty result stays empty. ~ expands to the
// home directory. ~/... expands under home. Any other relative path,
// including ~other, is joined under home. ~other is not a lookup of
// another account. Environment variables inside the path are not
// expanded; $HOME/x is treated as a relative path and joined under home.
// An absolute path is cleaned and returned as-is.
package xdg

import (
	"os"
	"path/filepath"
	"strings"
)

// Suite is the directory name for config every NuriNet app reads,
// such as ~/.config/nuri/themes.
const Suite = "nuri"

// ConfigHome returns an absolute $XDG_CONFIG_HOME, or ~/.config.
func ConfigHome() string { return home("XDG_CONFIG_HOME", ".config") }

// StateHome returns an absolute $XDG_STATE_HOME, or ~/.local/state.
func StateHome() string { return home("XDG_STATE_HOME", filepath.Join(".local", "state")) }

// CacheHome returns an absolute $XDG_CACHE_HOME, or ~/.cache.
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
	if v := os.Getenv(env); v != "" && filepath.IsAbs(v) {
		return v
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return fallback
	}
	return filepath.Join(userHome, fallback)
}

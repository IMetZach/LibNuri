// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package shell is the reusable framed layout for NuriNet apps.
//
// A Shell draws a full-width Tokyo Night menu bar, an optional info
// panel, a framed workspace, an optional output or progress panel, and a
// full-width status bar. The five bands are children of the screen root,
// created once with ui.NewLayout. Resize moves those planes in place.
// A hidden optional band is clipped outside the root instead of closed.
// The app draws into Main, the content plane inside the workspace frame.
//
// The menu bar shows Options.Title and menu items. It never shows the
// active theme name. The theme is a background setting. SetTheme
// restyles the bars, panels, palette, and switcher, and keeps status-bar
// text, items, and the last chosen item. It does not write the theme
// name into chrome.
//
// When Options.Registry is set, the shell owns a command palette
// (Ctrl+P). It always owns a quick switcher (Ctrl+K). Offer events to
// the shell before the workspace. ResizeEvent returns false so the app
// can also redraw. While a modal set with SetModal is visible, Ctrl+P
// and Ctrl+K are consumed and do not open those overlays. Other keys
// return false so the app can offer them to the modal content.
//
// Offer does not forward keys or clicks to the menu Bar. Left, Right,
// Enter, Space, and menu clicks stay available to the workspace. Call
// Menu().Offer when the menu should handle those events.
//
// The app owns daifuku.Open, Flush, and Screen.Close. The shell does
// not call those. Close releases the shell planes and hides overlays.
package shell

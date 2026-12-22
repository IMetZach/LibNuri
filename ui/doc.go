// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package ui wraps Daifuku v0.4 ui primitives with Tokyo Night styles.
//
// Constructors take a theme.Theme and apply tokyo-night, tokyo-night-storm,
// or tokyo-night-light colors. A zero theme uses tokyo-night. Returned
// Panel, Bar, ProgressBar, CheckList, and ButtonBar values are the Daifuku
// widgets, already styled. Call Draw on the current plane size after a
// resize. The caller owns the plane, Open, Flush, and Screen.Close.
//
// Modal is a LibNuri type. Daifuku's Modal.Draw paints a default panel and
// ignores theme styles, so this wrapper draws a themed panel instead.
// Resize remounts a visible overlay and closes the previous plane first.
// After Show or Resize, Plane and InnerPlane are new handles. Widgets
// bound to the old plane must be rebuilt.
//
// Menu and status constructors never write the theme name into a bar.
// The active theme is a background setting.
package ui

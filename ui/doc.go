// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package ui wraps Daifuku v0.8 ui primitives with Tokyo Night styles.
//
// Constructors take a theme.Theme and apply tokyo-night, tokyo-night-storm,
// or tokyo-night-light colors. A zero theme uses tokyo-night. Returned
// Panel, Bar, ProgressBar, CheckList, ButtonBar, Viewport, TextInput,
// Select, Toggle, Form, and Table values are the Daifuku widgets, already
// styled. Call Draw on the current plane size after a resize. The caller
// owns the plane, Open, Flush, and Screen.Close.
//
// Layout, Split, Grid, and SyncPlanes are aliases of the Daifuku layout
// helpers. They place rectangles and planes and have no theme colors.
//
// Modal is a LibNuri type. It passes Tokyo Night panel styles into
// Daifuku's modal, whose Draw paints that themed frame. Resize remounts
// a visible overlay and closes the previous plane first. After Show or
// Resize, Plane and InnerPlane are new handles. InnerPlane is the
// content plane clipped to InnerRect. Widgets bound to the old plane
// must be rebuilt.
//
// Menu and status constructors never write the theme name into a bar.
// The active theme is a background setting.
//
// Mouse events stay ignored unless the screen was opened with WithMouse.
// These wrappers do not turn mouse tracking on.
package ui

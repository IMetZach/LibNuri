// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/IMetZach/LibNuri/theme"
	"github.com/IMetZach/daifuku"
	dui "github.com/IMetZach/daifuku/ui"
)

// ProgressBarOptions configures a themed progress bar. ShowPercent writes
// a trailing percentage on a determinate bar. Status is optional text
// drawn on the bar.
type ProgressBarOptions struct {
	ShowPercent bool
	Status      string
}

// ProgressBarStyles maps a theme onto Filled, Empty, and Text.
func ProgressBarStyles(th theme.Theme) dui.ProgressBarOptions {
	th = resolveTheme(th)
	return dui.ProgressBarOptions{
		Filled: onBG(th.Background, th.Green),
		Empty:  onBG(th.Muted, th.MutedStrong),
		Text:   onBG(th.Bright, th.Background).WithAttr(daifuku.Bold),
	}
}

// NewProgressBar builds a Tokyo Night progress bar on plane. The initial
// value is 0.
func NewProgressBar(plane *daifuku.Plane, th theme.Theme, opts ProgressBarOptions) (*ProgressBar, error) {
	styled := ProgressBarStyles(th)
	styled.ShowPercent = opts.ShowPercent
	styled.Status = opts.Status
	return dui.NewProgressBar(plane, styled)
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package filebrowser

import (
	"github.com/IMetZach/daifuku/widgets"
)

// Mode is which listing entries the picker can confirm.
type Mode = widgets.FileSelectMode

const (
	// SelectFiles confirms files. Enter on a directory opens it.
	SelectFiles = widgets.FileSelectFiles
	// SelectDirs confirms directories. Right opens a directory.
	SelectDirs = widgets.FileSelectDirs
	// SelectBoth confirms files or directories. Right opens a directory.
	SelectBoth = widgets.FileSelectBoth
)

// Filter reports whether an entry should stay in the listing.
type Filter = widgets.FileFilter

// Entry is one row of a listing.
type Entry = widgets.FileEntry

// Files returns options that confirm a file.
func Files() Options {
	return Options{Mode: SelectFiles}
}

// Dirs returns options that confirm a directory.
func Dirs() Options {
	return Options{Mode: SelectDirs}
}

// Both returns options that confirm a file or a directory.
func Both() Options {
	return Options{Mode: SelectBoth}
}

// WithExtensions keeps files whose names end in one of exts. Directories
// stay listed so the picker can still navigate. An empty list shows every
// file. A missing leading dot is added.
func (o Options) WithExtensions(exts ...string) Options {
	o.Extensions = append([]string(nil), exts...)
	return o
}

// WithFilter keeps entries the predicate accepts. Directories that fail
// the filter are omitted, matching widgets.FileFilter.
func (o Options) WithFilter(f Filter) Options {
	o.Filter = f
	return o
}

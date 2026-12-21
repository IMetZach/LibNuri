// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

// Package command is the shared command registry for NuriNet apps.
//
// The registry is a data type. It stores commands, looks them up, and
// fuzzy-filters them. It does not draw a palette, bind keys, or invoke
// Handler. Apps construct their own Registry with NewRegistry.
//
// Matching uses github.com/sahilm/fuzzy over ID, title, description,
// category, and aliases joined with spaces. An empty or whitespace query
// returns every command in registration order, the same slice All returns.
package command

import (
	"context"
	"slices"
	"strings"

	"github.com/sahilm/fuzzy"
)

// Command is a registrable action for the command palette.
type Command struct {
	ID          string
	Title       string
	Description string
	Category    string
	Aliases     []string
	Handler     func(ctx context.Context) error
}

// Registry holds palette commands.
type Registry struct {
	cmds []Command
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Register adds a command. A later registration with the same ID replaces the
// earlier one in place, so the other commands keep their order.
//
// A command whose ID is empty or whitespace is ignored. An empty ID cannot be
// looked up and would collapse distinct commands into one slot.
//
// Register on a nil registry panics. Construct a registry with NewRegistry.
func (r *Registry) Register(c Command) {
	if strings.TrimSpace(c.ID) == "" {
		return
	}
	c = cloneCommand(c)
	for i, existing := range r.cmds {
		if existing.ID == c.ID {
			r.cmds[i] = c
			return
		}
	}
	r.cmds = append(r.cmds, c)
}

// Unregister removes the command with the given ID. It reports whether that
// command was present. The remaining commands keep their order.
// A nil registry is treated as empty.
func (r *Registry) Unregister(id string) bool {
	if r == nil {
		return false
	}
	for i, c := range r.cmds {
		if c.ID == id {
			r.cmds = append(r.cmds[:i], r.cmds[i+1:]...)
			return true
		}
	}
	return false
}

// Len returns the number of registered commands.
// A nil registry is treated as empty.
func (r *Registry) Len() int {
	if r == nil {
		return 0
	}
	return len(r.cmds)
}

// All returns a copy of the registered commands in registration order.
// Mutating the returned slice does not change the registry. Each command's
// Aliases slice is copied, so appending to or editing a returned alias list
// does not change a later Get or All.
// A nil registry is treated as empty.
func (r *Registry) All() []Command {
	if r == nil {
		return []Command{}
	}
	out := make([]Command, len(r.cmds))
	for i, c := range r.cmds {
		out[i] = cloneCommand(c)
	}
	return out
}

// Get returns a command by ID. An unknown ID returns the zero Command and false.
// The returned Aliases slice is a copy of the registry's list.
// A nil registry is treated as empty.
func (r *Registry) Get(id string) (Command, bool) {
	if r == nil {
		return Command{}, false
	}
	for _, c := range r.cmds {
		if c.ID == id {
			return cloneCommand(c), true
		}
	}
	return Command{}, false
}

// Filter returns commands matching query. An empty or whitespace query returns
// every command in registration order. Matching is fuzzy over the id, title,
// description, category, and aliases. Result order for a non-empty query is
// fuzzy rank, not registration order.
//
// Returned commands copy Aliases the same way All does. Filter does not call
// Handler. A nil registry is treated as empty.
func (r *Registry) Filter(query string) []Command {
	query = strings.TrimSpace(query)
	all := r.All()
	if query == "" {
		return all
	}
	targets := make([]string, len(all))
	for i, c := range all {
		parts := []string{c.ID, c.Title, c.Description, c.Category}
		parts = append(parts, c.Aliases...)
		targets[i] = strings.Join(parts, " ")
	}
	matches := fuzzy.Find(query, targets)
	out := make([]Command, 0, len(matches))
	for _, match := range matches {
		out = append(out, all[match.Index])
	}
	return out
}

func cloneCommand(c Command) Command {
	c.Aliases = slices.Clone(c.Aliases)
	return c
}

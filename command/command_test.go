// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package command

import (
	"context"
	"slices"
	"testing"
)

func TestRegistryReplaceAndFilter(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join room", Description: "Join a room by id or alias", Aliases: []string{"enter"}})
	reg.Register(Command{ID: "kick", Title: "Kick", Description: "Remove a user from the open room"})
	reg.Register(Command{ID: "join", Title: "Join", Description: "Join a room by id or alias"})
	if len(reg.All()) != 2 {
		t.Fatalf("len %d", len(reg.All()))
	}
	got, ok := reg.Get("join")
	if !ok || got.Title != "Join" {
		t.Fatalf("replaced: %+v %v", got, ok)
	}
	if _, ok := reg.Get("missing"); ok {
		t.Fatal("missing id")
	}
	if len(reg.Filter("")) != 2 || len(reg.Filter("   ")) != 2 {
		t.Fatal("empty query")
	}
	found := reg.Filter("kick")
	if len(found) != 1 || found[0].ID != "kick" {
		t.Fatalf("filter: %+v", found)
	}
	found = reg.Filter("alias")
	if len(found) != 1 || found[0].ID != "join" {
		t.Fatalf("description: %+v", found)
	}
}

func TestReplaceKeepsOrder(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join"})
	reg.Register(Command{ID: "kick", Title: "Kick"})
	reg.Register(Command{ID: "part", Title: "Part"})
	reg.Register(Command{ID: "kick", Title: "Kick user"})

	got := ids(reg.All())
	want := []string{"join", "kick", "part"}
	if !slices.Equal(got, want) {
		t.Fatalf("order %v, want %v", got, want)
	}
	cmd, ok := reg.Get("kick")
	if !ok || cmd.Title != "Kick user" {
		t.Fatalf("replaced kick: %+v %v", cmd, ok)
	}
}

func TestUnregister(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join"})
	reg.Register(Command{ID: "kick", Title: "Kick"})
	reg.Register(Command{ID: "part", Title: "Part"})

	if !reg.Unregister("kick") {
		t.Fatal("expected kick to be present")
	}
	if reg.Unregister("missing") {
		t.Fatal("missing id should report false")
	}
	if reg.Unregister("kick") {
		t.Fatal("second unregister of kick should report false")
	}
	got := ids(reg.All())
	want := []string{"join", "part"}
	if !slices.Equal(got, want) {
		t.Fatalf("order %v, want %v", got, want)
	}
	if _, ok := reg.Get("kick"); ok {
		t.Fatal("kick still registered")
	}
	if reg.Len() != 2 {
		t.Fatalf("len %d", reg.Len())
	}
}

func TestEmptyIDIgnored(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join"})
	reg.Register(Command{ID: "", Title: "Empty"})
	reg.Register(Command{ID: "   ", Title: "Whitespace"})
	reg.Register(Command{ID: "", Title: "Second empty"})

	if reg.Len() != 1 {
		t.Fatalf("len %d", reg.Len())
	}
	got, ok := reg.Get("join")
	if !ok || got.Title != "Join" {
		t.Fatalf("join replaced: %+v %v", got, ok)
	}
	if _, ok := reg.Get(""); ok {
		t.Fatal("empty id stored")
	}
	if _, ok := reg.Get("   "); ok {
		t.Fatal("whitespace id stored")
	}
}

func TestAliasSlicesAreIndependent(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join", Aliases: []string{"enter", "j"}})

	all := reg.All()
	if len(all) != 1 {
		t.Fatalf("all %d", len(all))
	}
	all[0].Aliases = append(all[0].Aliases, "from-all")
	all[0].Aliases[0] = "mutated-all"

	got, ok := reg.Get("join")
	if !ok {
		t.Fatal("missing join")
	}
	got.Aliases = append(got.Aliases, "from-get")
	got.Aliases[0] = "mutated-get"

	again, ok := reg.Get("join")
	if !ok {
		t.Fatal("missing join after mutation")
	}
	want := []string{"enter", "j"}
	if !slices.Equal(again.Aliases, want) {
		t.Fatalf("aliases %v, want %v", again.Aliases, want)
	}
	if !slices.Equal(reg.All()[0].Aliases, want) {
		t.Fatalf("all aliases %v, want %v", reg.All()[0].Aliases, want)
	}

	filtered := reg.Filter("enter")
	if len(filtered) != 1 {
		t.Fatalf("filter %v", filtered)
	}
	filtered[0].Aliases = append(filtered[0].Aliases, "from-filter")
	filtered[0].Aliases[0] = "mutated-filter"
	again, _ = reg.Get("join")
	if !slices.Equal(again.Aliases, want) {
		t.Fatalf("filter aliases leaked: %v", again.Aliases)
	}
}

func TestRegisterCopiesAliases(t *testing.T) {
	aliases := []string{"enter"}
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join", Aliases: aliases})
	aliases[0] = "changed"
	aliases = append(aliases, "extra")

	got, ok := reg.Get("join")
	if !ok {
		t.Fatal("missing join")
	}
	if !slices.Equal(got.Aliases, []string{"enter"}) {
		t.Fatalf("aliases %v", got.Aliases)
	}
}

func TestFilterByDescriptionAndAlias(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join room", Description: "Enter a channel", Aliases: []string{"warp"}})
	reg.Register(Command{ID: "kick", Title: "Kick", Description: "Remove a user from the open room"})

	found := reg.Filter("channel")
	if len(found) != 1 || found[0].ID != "join" {
		t.Fatalf("description: %+v", found)
	}
	found = reg.Filter("warp")
	if len(found) != 1 || found[0].ID != "join" {
		t.Fatalf("alias: %+v", found)
	}
}

func TestFilterEmptyRegistry(t *testing.T) {
	reg := NewRegistry()
	got := reg.Filter("kick")
	if got == nil {
		t.Fatal("expected empty non-nil result")
	}
	if len(got) != 0 {
		t.Fatalf("filter: %+v", got)
	}
	if len(reg.Filter("")) != 0 || len(reg.Filter("   ")) != 0 {
		t.Fatal("empty query on empty registry")
	}
}

func TestFilterEmptyQueryMatchesAll(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join", Aliases: []string{"enter"}})
	reg.Register(Command{ID: "kick", Title: "Kick"})

	all := reg.All()
	empty := reg.Filter("")
	spaces := reg.Filter("   ")
	if !equalCommands(all, empty) {
		t.Fatalf("Filter(\"\") = %+v, All = %+v", empty, all)
	}
	if !equalCommands(all, spaces) {
		t.Fatalf("Filter(\"   \") = %+v, All = %+v", spaces, all)
	}
}

func TestNilRegistry(t *testing.T) {
	var reg *Registry

	if got := reg.All(); got == nil || len(got) != 0 {
		t.Fatalf("All: %+v", got)
	}
	if cmd, ok := reg.Get("join"); ok || cmd.ID != "" {
		t.Fatalf("Get: %+v %v", cmd, ok)
	}
	if got := reg.Filter(""); got == nil || len(got) != 0 {
		t.Fatalf("Filter empty: %+v", got)
	}
	if got := reg.Filter("kick"); got == nil || len(got) != 0 {
		t.Fatalf("Filter: %+v", got)
	}
	if reg.Len() != 0 {
		t.Fatalf("Len %d", reg.Len())
	}
	if reg.Unregister("join") {
		t.Fatal("Unregister on nil")
	}
}

func TestHandlerNotInvoked(t *testing.T) {
	called := false
	reg := NewRegistry()
	reg.Register(Command{
		ID:    "join",
		Title: "Join",
		Handler: func(ctx context.Context) error {
			called = true
			return nil
		},
	})

	_ = reg.All()
	_, _ = reg.Get("join")
	_ = reg.Filter("")
	_ = reg.Filter("join")
	_ = reg.Len()
	_ = reg.Unregister("missing")
	if called {
		t.Fatal("handler invoked")
	}
	got, ok := reg.Get("join")
	if !ok || got.Handler == nil {
		t.Fatal("handler not stored")
	}
}

func ids(cmds []Command) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.ID
	}
	return out
}

func equalCommands(a, b []Command) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Title != b[i].Title || a[i].Description != b[i].Description || a[i].Category != b[i].Category {
			return false
		}
		if !slices.Equal(a[i].Aliases, b[i].Aliases) {
			return false
		}
	}
	return true
}

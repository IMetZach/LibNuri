// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package picker

import (
	"slices"
	"testing"

	"github.com/IMetZach/LibNuri/command"
)

func TestRankEmptyQueryKeepsInputOrder(t *testing.T) {
	targets := []string{"join Join room", "kick Kick", "part Part"}
	for _, query := range []string{"", "   "} {
		got := Rank(query, targets)
		want := []int{0, 1, 2}
		if !slices.Equal(got, want) {
			t.Fatalf("Rank(%q) = %v, want %v", query, got, want)
		}
	}
}

func TestRankMatchesTitleAndAliasFields(t *testing.T) {
	targets := []string{
		JoinFields("lobby", "Lobby", "The front room", "rooms", "entrance"),
		JoinFields("random", "Random", "Off-topic", "rooms"),
	}
	got := Rank("lobby", targets)
	if len(got) != 1 || got[0] != 0 {
		t.Fatalf("title: %v", got)
	}
	got = Rank("entrance", targets)
	if len(got) != 1 || got[0] != 0 {
		t.Fatalf("alias: %v", got)
	}
	got = Rank("topic", targets)
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("description: %v", got)
	}
}

func TestRankNoMatchIsEmpty(t *testing.T) {
	got := Rank("zzzz", []string{"lobby Lobby"})
	if got == nil {
		t.Fatal("expected empty non-nil result")
	}
	if len(got) != 0 {
		t.Fatalf("Rank = %v", got)
	}
}

func TestRankAgreesWithCommandFilter(t *testing.T) {
	reg := command.NewRegistry()
	reg.Register(command.Command{ID: "join", Title: "Join room", Description: "Join a room by id or alias", Aliases: []string{"enter"}})
	reg.Register(command.Command{ID: "kick", Title: "Kick", Description: "Remove a user from the open room"})
	all := reg.All()
	targets := make([]string, len(all))
	for i, c := range all {
		parts := []string{c.ID, c.Title, c.Description, c.Category}
		parts = append(parts, c.Aliases...)
		targets[i] = JoinFields(parts...)
	}
	for _, query := range []string{"", "   ", "kick", "alias", "enter", "zzzz"} {
		filtered := reg.Filter(query)
		order := Rank(query, targets)
		if len(filtered) != len(order) {
			t.Fatalf("query %q: filter %d rank %d", query, len(filtered), len(order))
		}
		for i, idx := range order {
			if filtered[i].ID != all[idx].ID {
				t.Fatalf("query %q pos %d: filter %s rank %s", query, i, filtered[i].ID, all[idx].ID)
			}
		}
	}
}

func TestRankNilTargets(t *testing.T) {
	if got := Rank("", nil); got == nil || len(got) != 0 {
		t.Fatalf("empty query: %v", got)
	}
	if got := Rank("kick", nil); got == nil || len(got) != 0 {
		t.Fatalf("query: %v", got)
	}
}

// Copyright (c) 2026 Zach
// SPDX-License-Identifier: MIT

package picker

import (
	"strings"

	"github.com/sahilm/fuzzy"
)

// Rank returns the indexes of targets that match query, in fuzzy rank
// order. An empty or whitespace query returns every index in input order.
// Matching uses github.com/sahilm/fuzzy, the same library and empty-query
// rule as command.Registry.Filter, so the palette and the switcher rank
// the same way.
func Rank(query string, targets []string) []int {
	query = strings.TrimSpace(query)
	if query == "" {
		out := make([]int, len(targets))
		for i := range targets {
			out[i] = i
		}
		return out
	}
	matches := fuzzy.Find(query, targets)
	out := make([]int, 0, len(matches))
	for _, match := range matches {
		out = append(out, match.Index)
	}
	return out
}

// JoinFields joins fuzzy fields with spaces, matching the command registry.
func JoinFields(fields ...string) string {
	return strings.Join(fields, " ")
}

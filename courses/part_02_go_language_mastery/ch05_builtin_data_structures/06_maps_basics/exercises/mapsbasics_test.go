package mapsbasics

import (
	"maps"
	"slices"
	"testing"
)

func TestWordFrequency(t *testing.T) {
	got := WordFrequency([]string{"go", "map", "go", "slice", "map", "go"})
	want := map[string]int{"go": 3, "map": 2, "slice": 1}

	if !maps.Equal(got, want) {
		t.Fatalf("WordFrequency() = %v, want %v", got, want)
	}
}

func TestLookupScoreCommaOK(t *testing.T) {
	scores := map[string]int{
		"alice": 0, // score légitime égal à la valeur zéro
		"bob":   42,
	}

	tests := []struct {
		name      string
		player    string
		wantScore int
		wantOK    bool
	}{
		{name: "present with zero value", player: "alice", wantScore: 0, wantOK: true},
		{name: "present with non-zero value", player: "bob", wantScore: 42, wantOK: true},
		{name: "absent key", player: "charlie", wantScore: 0, wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotScore, gotOK := LookupScore(scores, tc.player)
			if gotScore != tc.wantScore || gotOK != tc.wantOK {
				t.Fatalf("LookupScore(%q) = (%d, %v), want (%d, %v)",
					tc.player, gotScore, gotOK, tc.wantScore, tc.wantOK)
			}
		})
	}
}

func TestUniquePreserveOrder(t *testing.T) {
	got := UniquePreserveOrder([]string{"c", "a", "b", "a", "c", "d"})
	want := []string{"c", "a", "b", "d"}
	if !slices.Equal(got, want) {
		t.Fatalf("UniquePreserveOrder() = %v, want %v", got, want)
	}
}

func TestSortedEntriesDeterministic(t *testing.T) {
	m := map[string]int{"delta": 4, "alpha": 1, "charlie": 3, "bravo": 2}
	want := []Entry{
		{Key: "alpha", Value: 1},
		{Key: "bravo", Value: 2},
		{Key: "charlie", Value: 3},
		{Key: "delta", Value: 4},
	}

	// Exécuter plusieurs fois pour confirmer l'indépendance vis-à-vis de la randomisation.
	for range 20 {
		got := SortedEntries(m)
		if !slices.Equal(got, want) {
			t.Fatalf("SortedEntries() = %v, want %v", got, want)
		}
	}
}

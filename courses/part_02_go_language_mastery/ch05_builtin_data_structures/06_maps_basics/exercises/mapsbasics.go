package mapsbasics

import (
	"maps"
	"slices"
)

// Entry représente une paire clé-valeur utilisée pour un export déterministe.
type Entry struct {
	Key   string
	Value int
}

// WordFrequency compte le nombre d'occurrences de chaque mot.
func WordFrequency(words []string) map[string]int {
	freq := make(map[string]int, len(words))
	for _, w := range words {
		freq[w]++
	}
	return freq
}

// LookupScore utilise l'idiome comma ok pour distinguer un score égal à 0 d'une clé absente.
func LookupScore(scores map[string]int, player string) (int, bool) {
	score, ok := scores[player]
	return score, ok
}

// UniquePreserveOrder supprime les doublons tout en conservant l'ordre de première apparition
// grâce à un ensemble map[T]struct{}.
func UniquePreserveOrder[T comparable](in []T) []T {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[T]struct{}, len(in))
	out := make([]T, 0, len(in))
	for _, v := range in {
		if _, exists := seen[v]; exists {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// SortedEntries retourne les entrées de m triées par ordre lexicographique des clés,
// indépendamment de l'ordre d'itération aléatoire des maps.
func SortedEntries(m map[string]int) []Entry {
	keys := slices.Sorted(maps.Keys(m))
	out := make([]Entry, 0, len(keys))
	for _, k := range keys {
		out = append(out, Entry{Key: k, Value: m[k]})
	}
	return out
}

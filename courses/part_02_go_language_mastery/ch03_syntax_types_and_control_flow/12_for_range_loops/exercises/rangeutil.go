package rangeutil

import (
	"fmt"
	"maps"
	"slices"
)

// ScaleInPlace multiplie chaque élément du slice en place par factor.
// Utilise l'indice car la seconde variable de for range est une copie.
func ScaleInPlace(nums []int, factor int) {
	for i := range nums {
		nums[i] *= factor
	}
}

// SortedEntries formate les paires clé=valeur d'une map dans l'ordre alphabétique
// déterministe des clés, indépendamment de l'ordre aléatoire de for range sur map.
func SortedEntries(m map[string]int) []string {
	keys := slices.Sorted(maps.Keys(m))
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%s=%d", k, m[k]))
	}
	return out
}

// RepeatValue construit un slice de longueur n rempli avec val,
// en utilisant la boucle for range sur un entier (Go 1.22+).
func RepeatValue(val string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for range n {
		out = append(out, val)
	}
	return out
}

// RuneOffsets retourne pour chaque rune de s son offset en octets dans la chaîne UTF-8.
func RuneOffsets(s string) []int {
	var offsets []int
	for i := range s {
		offsets = append(offsets, i)
	}
	return offsets
}

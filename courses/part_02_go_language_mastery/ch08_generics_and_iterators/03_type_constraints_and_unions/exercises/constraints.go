package constraints

import (
	"cmp"
	"fmt"
)

// Signed regroupe tous les types entiers signés et leurs types nommés dérivés (~T).
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Float regroupe les types flottants et leurs types nommés dérivés (~T).
type Float interface {
	~float32 | ~float64
}

// Number est l'union des contraintes Signed et Float.
type Number interface {
	Signed | Float
}

// Sum additionne les éléments d'un slice de nombres (y compris les types nommés).
func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

// Clamp borne v dans l'intervalle [lo, hi] pour tout type ordonné.
// Utilise cmp.Less pour assurer un comportement cohérent même avec les flottants.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if cmp.Less(v, lo) {
		return lo
	}
	if cmp.Less(hi, v) {
		return hi
	}
	return v
}

// Unique supprime les doublons tout en préservant l'ordre d'apparition
// et le type exact du slice (S ~[]E).
func Unique[S ~[]E, E comparable](items S) S {
	if items == nil {
		return nil
	}
	seen := make(map[E]struct{}, len(items))
	out := make(S, 0, len(items))
	for _, v := range items {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// FormatAll convertit un slice de valeurs implémentant fmt.Stringer en []string.
func FormatAll[T fmt.Stringer](items []T) []string {
	if items == nil {
		return nil
	}
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.String()
	}
	return out
}

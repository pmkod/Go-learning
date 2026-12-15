package structures

import "slices"

// Stack est une pile LIFO générique dont la valeur zéro est directement utilisable.
type Stack[T any] struct {
	items []T
}

// Push empile un élément au sommet de la pile.
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop retire et retourne l'élément au sommet de la pile.
// Retourne (zero, false) si la pile est vide.
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	idx := len(s.items) - 1
	val := s.items[idx]
	var zero T
	s.items[idx] = zero // évite de retenir une référence en mémoire dans le backing array
	s.items = s.items[:idx]
	return val, true
}

// Peek retourne l'élément au sommet sans le retirer.
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Len retourne le nombre d'éléments actuellement dans la pile.
func (s *Stack[T]) Len() int {
	return len(s.items)
}

// ToSlice retourne une copie des éléments (du bas vers le sommet) sans exposer le slice interne.
func (s *Stack[T]) ToSlice() []T {
	return slices.Clone(s.items)
}

// MapStack illustre le contournement idiomatique de l'absence de méthodes génériques :
// une fonction libre transforme un Stack[T] en un nouveau Stack[U].
func MapStack[T, U any](s *Stack[T], fn func(T) U) *Stack[U] {
	out := &Stack[U]{
		items: make([]U, len(s.items)),
	}
	for i, v := range s.items {
		out.items[i] = fn(v)
	}
	return out
}

// Set est un ensemble de clés comparables basé sur map[K]struct{}.
type Set[K comparable] map[K]struct{}

// NewSet construit un Set initialisé avec les éléments fournis.
// K est inféré automatiquement dès qu'au moins un argument est fourni.
func NewSet[K comparable](elems ...K) Set[K] {
	s := make(Set[K], len(elems))
	for _, e := range elems {
		s[e] = struct{}{}
	}
	return s
}

// Add insère k dans l'ensemble.
func (s Set[K]) Add(k K) {
	s[k] = struct{}{}
}

// Remove supprime k de l'ensemble.
func (s Set[K]) Remove(k K) {
	delete(s, k)
}

// Contains indique si k appartient à l'ensemble.
func (s Set[K]) Contains(k K) bool {
	_, ok := s[k]
	return ok
}

// Union retourne un nouvel ensemble contenant les éléments présents dans s ou other.
func (s Set[K]) Union(other Set[K]) Set[K] {
	res := make(Set[K], len(s)+len(other))
	for k := range s {
		res[k] = struct{}{}
	}
	for k := range other {
		res[k] = struct{}{}
	}
	return res
}

// Intersection retourne un nouvel ensemble contenant les éléments présents dans s et other.
func (s Set[K]) Intersection(other Set[K]) Set[K] {
	small, large := s, other
	if len(other) < len(s) {
		small, large = other, s
	}
	res := make(Set[K])
	for k := range small {
		if large.Contains(k) {
			res[k] = struct{}{}
		}
	}
	return res
}

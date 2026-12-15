package iterators

import (
	"iter"
	"slices"
)

// Range retourne un itérateur paresseux sur les entiers dans l'intervalle [start, end).
func Range(start, end int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; i < end; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// Filter retourne un itérateur paresseux ne conservant que les éléments satisfaisant keep.
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Map transforme paresseusement chaque élément de seq via fn.
func Map[T, U any](seq iter.Seq[T], fn func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(fn(v)) {
				return
			}
		}
	}
}

// Take limite un itérateur aux n premiers éléments et stoppe la source dès que n est atteint.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count >= n {
				return
			}
		}
	}
}

// Zip combine deux séquences en paires (A, B) à l'aide de iter.Pull.
// Il s'arrête dès que l'une des deux séquences est épuisée ou que l'appelant fait break.
func Zip[A, B any](seqA iter.Seq[A], seqB iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		nextA, stopA := iter.Pull(seqA)
		defer stopA()
		nextB, stopB := iter.Pull(seqB)
		defer stopB()

		for {
			a, okA := nextA()
			b, okB := nextB()
			if !okA || !okB {
				return
			}
			if !yield(a, b) {
				return
			}
		}
	}
}

// CollectEvensSquared compose un pipeline paresseux puis le matérialise avec slices.Collect.
func CollectEvensSquared(start, end, limit int) []int {
	evens := Filter(Range(start, end), func(n int) bool { return n%2 == 0 })
	squared := Map(evens, func(n int) int { return n * n })
	return slices.Collect(Take(squared, limit))
}

// Package calc fournit des opérations statistiques simples pour illustrer la chaîne d'outils Go.
package calc

import "errors"

// ErrEmptySlice est retournée lorsqu'une slice vide est fournie à Average.
var ErrEmptySlice = errors.New("slice vide : impossible de calculer la moyenne")

// Average calcule la moyenne arithmétique d'une slice de nombres flottants.
// Elle retourne ErrEmptySlice si values est vide.
func Average(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, ErrEmptySlice
	}

	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values)), nil
}

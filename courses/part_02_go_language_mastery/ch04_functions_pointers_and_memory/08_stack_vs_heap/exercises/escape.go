package stackvsheap

// Record représente une petite structure de données (32 octets sur 64 bits).
type Record struct {
	ID    int64
	Score float64
	Tag   string
}

// ComputeOnStack alloue r localement et retourne sa valeur (pas son adresse).
// r reste sur la pile (aucun échappement vers le tas).
func ComputeOnStack(id int64, score float64) Record {
	r := Record{ID: id, Score: score, Tag: "ok"}
	return r
}

// ReturnPointerEscapes retourne l'adresse d'une variable locale.
// Comme le pointeur survit à l'appel, r s'échappe sur le tas ("moved to heap: r").
func ReturnPointerEscapes(id int64, score float64) *Record {
	r := Record{ID: id, Score: score, Tag: "ok"}
	return &r
}

// DownwardPointerDoesNotEscape crée une variable locale et passe son adresse
// à une fonction qui ne la conserve pas au-delà de l'appel.
// Le compilateur peut garder r sur la pile.
func DownwardPointerDoesNotEscape(id int64) int64 {
	r := Record{ID: id, Score: 1.5, Tag: "local"}
	bumpScore(&r, 2.5)
	return r.ID + int64(r.Score)
}

//go:noinline
func bumpScore(r *Record, delta float64) {
	r.Score += delta
}

// LargeSliceEscapes alloue une slice dépassant le seuil d'allocation sur la pile
// du compilateur (64 KiB) : le tableau sous-jacent s'échappe sur le tas.
func LargeSliceEscapes() int {
	buf := make([]byte, 128*1024)
	buf[0] = 1
	return len(buf)
}

// FixedSmallSliceOnStack alloue une petite slice de taille constante connue à la compilation
// qui ne sort pas de la fonction : elle reste sur la pile.
func FixedSmallSliceOnStack() int {
	buf := make([]int, 16)
	for i := range buf {
		buf[i] = i
	}
	return buf[15]
}

// ClosureCapturesEscapes retourne une closure qui capture et modifie une variable locale.
// La variable count survit à l'appel et s'échappe sur le tas.
func ClosureCapturesEscapes(start int) func() int {
	count := start
	return func() int {
		count++
		return count
	}
}

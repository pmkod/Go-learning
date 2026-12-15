package slicepitfalls

import "encoding/json"

// ExtractHeader copie uniquement les n premiers octets dans un nouveau backing array
// afin de ne pas retenir un grand tampon payload en mémoire.
func ExtractHeader(payload []byte, n int) []byte {
	if n <= 0 || len(payload) == 0 {
		return nil
	}
	if n > len(payload) {
		n = len(payload)
	}
	header := make([]byte, n)
	copy(header, payload[:n])
	return header
}

// IsolatedPrefix retourne une sous-slice des n premiers éléments dont la capacité
// est bornée à n (expression à 3 indices), empêchant tout append d'écraser s[n:].
func IsolatedPrefix[T any](s []T, n int) []T {
	if n <= 0 {
		return s[:0:0]
	}
	if n > len(s) {
		n = len(s)
	}
	return s[:n:n]
}

// TruncatePointers réduit s à n éléments et remet à nil les pointeurs retirés
// dans le backing array afin de permettre leur collecte par le GC.
func TruncatePointers[T any](s []*T, n int) []*T {
	if n < 0 {
		n = 0
	}
	if n >= len(s) {
		return s
	}
	clear(s[n:])
	return s[:n]
}

// MarshalItemsJSON sérialise items en JSON en garantissant un tableau vide "[]"
// plutôt que "null" lorsque la slice est nil.
func MarshalItemsJSON(items []string) ([]byte, error) {
	if items == nil {
		items = []string{}
	}
	return json.Marshal(items)
}

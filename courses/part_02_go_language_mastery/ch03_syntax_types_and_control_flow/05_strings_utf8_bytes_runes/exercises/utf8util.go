package utf8util

import (
	"strings"
	"unicode/utf8"
)

// Stats regroupe le nombre d'octets et de points de code Unicode (runes) d'une chaîne.
type Stats struct {
	Bytes int
	Runes int
	Valid bool
}

// Inspect retourne les métriques UTF-8 de la chaîne s.
func Inspect(s string) Stats {
	return Stats{
		Bytes: len(s),
		Runes: utf8.RuneCountInString(s),
		Valid: utf8.ValidString(s),
	}
}

// TruncateRunes tronque s à au plus maxRunes points de code Unicode sans jamais
// couper au milieu d'une séquence UTF-8 multi-octets.
func TruncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}

// ReverseRunes inverse l'ordre des points de code Unicode (runes) de s.
func ReverseRunes(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// JoinWithBuilder concatène les morceaux séparés par sep en utilisant strings.Builder.
func JoinWithBuilder(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	totalLen := len(sep) * (len(parts) - 1)
	for _, p := range parts {
		totalLen += len(p)
	}

	var b strings.Builder
	b.Grow(totalLen)
	for i, p := range parts {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(p)
	}
	return b.String()
}

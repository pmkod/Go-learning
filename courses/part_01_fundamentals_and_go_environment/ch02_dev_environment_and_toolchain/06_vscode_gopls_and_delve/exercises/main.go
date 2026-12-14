package main

import "fmt"

// Summary regroupe les statistiques des valeurs strictement supérieures à un seuil.
type Summary struct {
	Count int
	Sum   int
	Max   int
}

func summarizeAbove(values []int, threshold int) Summary {
	var s Summary
	for _, v := range values {
		if v <= threshold {
			continue
		}
		if s.Count == 0 || v > s.Max {
			s.Max = v
		}
		s.Sum += v
		s.Count++
	}
	return s
}

func main() {
	readings := []int{4, 12, 7, 25, 9, 18}
	summary := summarizeAbove(readings, 10)
	fmt.Printf("count=%d sum=%d max=%d\n", summary.Count, summary.Sum, summary.Max)
}

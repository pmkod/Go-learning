package main

import (
	"fmt"
	"os"

	"example.com/toolchain/calc"
)

func main() {
	samples := []float64{12.5, 17.5, 20.0}
	avg, err := calc.Average(samples)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erreur :", err)
		os.Exit(1)
	}
	fmt.Printf("Moyenne de %v = %.2f\n", samples, avg)
}

package main

import (
	"fmt"
	"runtime"
)

func main() {
	// 1. Typage statique avec inférence locale (:=)
	items := 100_000
	data := make([]int, items) // Allocation sur le tas (slice de 100 000 entiers)
	for i := range data {
		data[i] = i
	}

	// 2. Inspection du runtime et du Garbage Collector
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	// On libère la référence puis on déclenche un cycle GC manuellement (à des fins d'observation uniquement).
	data = nil
	runtime.GC()

	runtime.ReadMemStats(&after)

	fmt.Printf("Cœurs logiques (NumCPU) : %d\n", runtime.NumCPU())
	fmt.Printf("Goroutines actives      : %d\n", runtime.NumGoroutine())
	fmt.Printf("Tas alloué avant GC     : %d Ko\n", before.HeapAlloc/1024)
	fmt.Printf("Tas alloué après GC     : %d Ko\n", after.HeapAlloc/1024)
	fmt.Printf("Cycles GC exécutés      : %d\n", after.NumGC)
}

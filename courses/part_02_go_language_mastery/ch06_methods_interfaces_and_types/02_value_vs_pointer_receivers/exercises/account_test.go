package methodsets

import (
	"sync"
	"testing"
)

func TestAccountConcurrentDeposits(t *testing.T) {
	acc := &Account{}
	const workers = 8
	const depositsPerWorker = 100

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range depositsPerWorker {
				acc.Deposit(10)
			}
		}()
	}
	wg.Wait()

	want := int64(workers * depositsPerWorker * 10)
	if got := acc.Balance(); got != want {
		t.Fatalf("Balance() = %d, attendu %d", got, want)
	}
}

func TestAccountIgnoresNonPositiveDeposits(t *testing.T) {
	var acc Account // variable adressable : acc.Deposit(...) est réécrit en (&acc).Deposit(...)
	acc.Deposit(50)
	acc.Deposit(0)
	acc.Deposit(-20)

	if got := acc.Balance(); got != 50 {
		t.Fatalf("Balance() = %d, attendu 50", got)
	}
}

func TestPointValueReceiverIsImmutable(t *testing.T) {
	origin := Point{X: 1, Y: 2}
	moved := origin.Translate(3, -1)

	if origin != (Point{X: 1, Y: 2}) {
		t.Fatalf("origin a été modifié : %+v", origin)
	}
	if moved != (Point{X: 4, Y: 1}) {
		t.Fatalf("moved = %+v, attendu {X:4 Y:1}", moved)
	}
}

func TestStackPointerReceiverMutatesSliceHeader(t *testing.T) {
	var st Stack
	st.Push(10)
	st.Push(20)

	v, ok := st.Pop()
	if !ok || v != 20 {
		t.Fatalf("Pop() = (%d, %v), attendu (20, true)", v, ok)
	}
	v, ok = st.Pop()
	if !ok || v != 10 {
		t.Fatalf("Pop() = (%d, %v), attendu (10, true)", v, ok)
	}
	if _, ok := st.Pop(); ok {
		t.Fatalf("Pop() sur pile vide devrait retourner ok=false")
	}
}

package structures

import (
	"fmt"
	"slices"
	"testing"
)

func TestStackZeroValueAndLIFO(t *testing.T) {
	var s Stack[int] // valeur zéro directement utilisable

	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on empty stack returned ok=true, want false")
	}
	if _, ok := s.Peek(); ok {
		t.Fatal("Peek on empty stack returned ok=true, want false")
	}

	s.Push(10)
	s.Push(20)
	s.Push(30)

	if s.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", s.Len())
	}

	top, ok := s.Peek()
	if !ok || top != 30 {
		t.Fatalf("Peek() = (%d, %v), want (30, true)", top, ok)
	}

	for _, want := range []int{30, 20, 10} {
		got, ok := s.Pop()
		if !ok || got != want {
			t.Fatalf("Pop() = (%d, %v), want (%d, true)", got, ok, want)
		}
	}

	if s.Len() != 0 {
		t.Fatalf("Len() after draining = %d, want 0", s.Len())
	}
}

func TestStackToSliceIsolation(t *testing.T) {
	var s Stack[string]
	s.Push("a")
	s.Push("b")

	snap := s.ToSlice()
	snap[0] = "mutated"

	if got := s.ToSlice(); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("internal stack mutated via ToSlice: got %v", got)
	}
}

func TestMapStack(t *testing.T) {
	var nums Stack[int]
	nums.Push(1)
	nums.Push(2)
	nums.Push(3)

	labels := MapStack(&nums, func(n int) string {
		return fmt.Sprintf("item-%d", n)
	})

	want := []string{"item-1", "item-2", "item-3"}
	if got := labels.ToSlice(); !slices.Equal(got, want) {
		t.Fatalf("MapStack() = %v, want %v", got, want)
	}
}

func TestSetOperations(t *testing.T) {
	// Inférence de type : K = string
	a := NewSet("go", "http", "sql")
	b := NewSet("sql", "grpc", "go")

	if !a.Contains("http") || a.Contains("grpc") {
		t.Fatalf("unexpected Contains results on set a: %v", a)
	}

	inter := a.Intersection(b)
	if len(inter) != 2 || !inter.Contains("go") || !inter.Contains("sql") {
		t.Fatalf("Intersection() = %v, want {go, sql}", inter)
	}

	union := a.Union(b)
	if len(union) != 4 || !union.Contains("http") || !union.Contains("grpc") {
		t.Fatalf("Union() = %v, want 4 elements", union)
	}

	union.Remove("http")
	if union.Contains("http") {
		t.Fatal("Remove('http') did not delete key")
	}

	// Instanciation explicite nécessaire quand aucun argument n'est passé
	empty := NewSet[int]()
	empty.Add(42)
	if !empty.Contains(42) {
		t.Fatal("expected 42 in explicitly instantiated Set[int]")
	}
}

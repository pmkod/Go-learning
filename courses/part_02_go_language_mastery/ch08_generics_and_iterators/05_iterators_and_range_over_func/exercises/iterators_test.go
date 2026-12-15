package iterators

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

func TestCollectEvensSquared(t *testing.T) {
	got := CollectEvensSquared(1, 1000, 4)
	want := []int{4, 16, 36, 64} // 2^2, 4^2, 6^2, 8^2
	if !slices.Equal(got, want) {
		t.Fatalf("CollectEvensSquared() = %v, want %v", got, want)
	}
}

func TestLazyEvaluationStopsEarly(t *testing.T) {
	produced := 0
	countingSeq := func(yield func(int) bool) {
		for i := 1; i <= 1_000_000; i++ {
			produced++
			if !yield(i) {
				return
			}
		}
	}

	evens := Filter(countingSeq, func(n int) bool { return n%2 == 0 })
	got := slices.Collect(Take(evens, 3))
	want := []int{2, 4, 6}

	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if produced != 6 {
		t.Fatalf("produced %d items from source, want exactly 6 (lazy stop)", produced)
	}
}

func TestTakeEdgeCases(t *testing.T) {
	t.Run("n <= 0 yields nothing", func(t *testing.T) {
		got := slices.Collect(Take(Range(0, 10), 0))
		if len(got) != 0 {
			t.Fatalf("Take(0) = %v, want empty", got)
		}
	})

	t.Run("early break from caller", func(t *testing.T) {
		var collected []int
		for v := range Take(Range(10, 20), 5) {
			collected = append(collected, v)
			if v == 12 {
				break
			}
		}
		want := []int{10, 11, 12}
		if !slices.Equal(collected, want) {
			t.Fatalf("collected = %v, want %v", collected, want)
		}
	})
}

func TestZipAndPullCleanup(t *testing.T) {
	cleanedA := false
	seqA := iter.Seq[string](func(yield func(string) bool) {
		defer func() { cleanedA = true }()
		for _, s := range []string{"a", "b", "c", "d"} {
			if !yield(s) {
				return
			}
		}
	})

	seqB := slices.Values([]int{1, 2})

	var pairs []string
	for k, v := range Zip(seqA, seqB) {
		pairs = append(pairs, fmt.Sprintf("%s:%d", k, v))
	}

	want := []string{"a:1", "b:2"}
	if !slices.Equal(pairs, want) {
		t.Fatalf("Zip() = %v, want %v", pairs, want)
	}
	if !cleanedA {
		t.Fatal("expected defer cleanup in seqA to run via iter.Pull stop()")
	}
}

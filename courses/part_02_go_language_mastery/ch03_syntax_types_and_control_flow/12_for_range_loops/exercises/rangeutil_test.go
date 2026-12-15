package rangeutil

import (
	"slices"
	"testing"
)

func TestScaleInPlace(t *testing.T) {
	nums := []int{1, -2, 5}
	ScaleInPlace(nums, 3)
	want := []int{3, -6, 15}
	if !slices.Equal(nums, want) {
		t.Fatalf("ScaleInPlace = %v, want %v", nums, want)
	}
}

func TestSortedEntries(t *testing.T) {
	m := map[string]int{
		"zeta":  3,
		"alpha": 1,
		"beta":  2,
	}
	got := SortedEntries(m)
	want := []string{"alpha=1", "beta=2", "zeta=3"}
	if !slices.Equal(got, want) {
		t.Fatalf("SortedEntries = %v, want %v", got, want)
	}
}

func TestRepeatValue(t *testing.T) {
	if got := RepeatValue("go", 0); got != nil {
		t.Fatalf("RepeatValue(0) = %v, want nil", got)
	}
	if got := RepeatValue("go", -2); got != nil {
		t.Fatalf("RepeatValue(-2) = %v, want nil", got)
	}
	got := RepeatValue("go", 3)
	want := []string{"go", "go", "go"}
	if !slices.Equal(got, want) {
		t.Fatalf("RepeatValue(3) = %v, want %v", got, want)
	}
}

func TestRuneOffsets(t *testing.T) {
	// 'c'=1, 'a'=1, 'f'=1, 'é'=2, ' '=1, '🚀'=4 -> offsets 0, 1, 2, 3, 5, 6
	got := RuneOffsets("café 🚀")
	want := []int{0, 1, 2, 3, 5, 6}
	if !slices.Equal(got, want) {
		t.Fatalf("RuneOffsets = %v, want %v", got, want)
	}
}

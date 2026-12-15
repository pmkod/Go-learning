package constraints

import (
	"slices"
	"testing"
	"time"
)

type Cents int64
type Tags []string

func TestSum(t *testing.T) {
	t.Run("int slice", func(t *testing.T) {
		got := Sum([]int{1, 2, 3, 4})
		if got != 10 {
			t.Fatalf("Sum() = %d, want 10", got)
		}
	})

	t.Run("float64 slice", func(t *testing.T) {
		got := Sum([]float64{1.5, 2.25, 0.25})
		if got != 4.0 {
			t.Fatalf("Sum() = %v, want 4.0", got)
		}
	})

	t.Run("named underlying type via ~int64", func(t *testing.T) {
		prices := []Cents{199, 250, 51}
		got := Sum(prices)
		if got != Cents(500) {
			t.Fatalf("Sum(Cents) = %d, want 500", got)
		}
	})

	t.Run("empty slice returns zero value", func(t *testing.T) {
		if got := Sum([]int(nil)); got != 0 {
			t.Fatalf("Sum(nil) = %d, want 0", got)
		}
	})
}

func TestClamp(t *testing.T) {
	tests := []struct {
		name      string
		v, lo, hi int
		want      int
	}{
		{name: "below range", v: -5, lo: 0, hi: 10, want: 0},
		{name: "inside range", v: 7, lo: 0, hi: 10, want: 7},
		{name: "above range", v: 42, lo: 0, hi: 10, want: 10},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Clamp(tc.v, tc.lo, tc.hi); got != tc.want {
				t.Fatalf("Clamp(%d, %d, %d) = %d, want %d", tc.v, tc.lo, tc.hi, got, tc.want)
			}
		})
	}

	t.Run("strings ordered", func(t *testing.T) {
		if got := Clamp("z", "a", "m"); got != "m" {
			t.Fatalf("Clamp(string) = %q, want %q", got, "m")
		}
	})

	t.Run("named ordered type time.Duration", func(t *testing.T) {
		got := Clamp(10*time.Second, time.Second, 5*time.Second)
		if got != 5*time.Second {
			t.Fatalf("Clamp(Duration) = %v, want 5s", got)
		}
	})
}

func TestUnique(t *testing.T) {
	t.Run("preserves named slice type", func(t *testing.T) {
		in := Tags{"go", "sql", "go", "http", "sql"}
		var got Tags = Unique(in)
		want := Tags{"go", "sql", "http"}
		if !slices.Equal(got, want) {
			t.Fatalf("Unique() = %v, want %v", got, want)
		}
	})

	t.Run("nil slice remains nil", func(t *testing.T) {
		var in []int
		if got := Unique(in); got != nil {
			t.Fatalf("Unique(nil) = %v, want nil", got)
		}
	})
}

func TestFormatAll(t *testing.T) {
	durations := []time.Duration{500 * time.Millisecond, 2 * time.Second}
	got := FormatAll(durations)
	want := []string{"500ms", "2s"}
	if !slices.Equal(got, want) {
		t.Fatalf("FormatAll() = %v, want %v", got, want)
	}
}

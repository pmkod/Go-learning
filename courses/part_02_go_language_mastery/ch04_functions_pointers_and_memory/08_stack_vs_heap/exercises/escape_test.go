package stackvsheap

import "testing"

func TestStackVsHeapFunctions(t *testing.T) {
	r1 := ComputeOnStack(1, 9.5)
	if r1.ID != 1 || r1.Score != 9.5 || r1.Tag != "ok" {
		t.Fatalf("ComputeOnStack() = %+v, attendu ID=1 Score=9.5 Tag=ok", r1)
	}

	r2 := ReturnPointerEscapes(2, 8.0)
	if r2 == nil || r2.ID != 2 || r2.Score != 8.0 {
		t.Fatalf("ReturnPointerEscapes() = %+v, attendu ID=2 Score=8.0", r2)
	}

	if got := DownwardPointerDoesNotEscape(10); got != 14 {
		t.Fatalf("DownwardPointerDoesNotEscape(10) = %d, attendu 14", got)
	}

	if got := LargeSliceEscapes(); got != 128*1024 {
		t.Fatalf("LargeSliceEscapes() = %d, attendu %d", got, 128*1024)
	}

	if got := FixedSmallSliceOnStack(); got != 15 {
		t.Fatalf("FixedSmallSliceOnStack() = %d, attendu 15", got)
	}

	inc := ClosureCapturesEscapes(5)
	if got := inc(); got != 6 {
		t.Fatalf("inc() #1 = %d, attendu 6", got)
	}
	if got := inc(); got != 7 {
		t.Fatalf("inc() #2 = %d, attendu 7", got)
	}
}

var recordSink *Record

func TestAllocations(t *testing.T) {
	allocsStack := testing.AllocsPerRun(100, func() {
		_ = ComputeOnStack(1, 2.0)
	})
	if allocsStack != 0 {
		t.Errorf("ComputeOnStack a alloué %.0f fois sur le tas, attendu 0", allocsStack)
	}

	allocsDownward := testing.AllocsPerRun(100, func() {
		_ = DownwardPointerDoesNotEscape(10)
	})
	if allocsDownward != 0 {
		t.Errorf("DownwardPointerDoesNotEscape a alloué %.0f fois sur le tas, attendu 0", allocsDownward)
	}

	allocsFixed := testing.AllocsPerRun(100, func() {
		_ = FixedSmallSliceOnStack()
	})
	if allocsFixed != 0 {
		t.Errorf("FixedSmallSliceOnStack a alloué %.0f fois sur le tas, attendu 0", allocsFixed)
	}

	allocsHeap := testing.AllocsPerRun(100, func() {
		recordSink = ReturnPointerEscapes(1, 2.0)
	})
	if allocsHeap < 1 {
		t.Errorf("ReturnPointerEscapes a alloué %.0f fois, attendu >= 1", allocsHeap)
	}
}

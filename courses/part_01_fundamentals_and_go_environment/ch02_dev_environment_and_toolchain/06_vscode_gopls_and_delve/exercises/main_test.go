package main

import "testing"

func TestSummarizeAbove(t *testing.T) {
	got := summarizeAbove([]int{4, 12, 7, 25, 9, 18}, 10)
	want := Summary{Count: 3, Sum: 55, Max: 25}
	if got != want {
		t.Errorf("summarizeAbove = %+v, attendu %+v", got, want)
	}
}

package slicepitfalls

import (
	"slices"
	"testing"
	"unsafe"
)

func TestExtractHeaderDoesNotShareBackingArray(t *testing.T) {
	payload := make([]byte, 1024)
	copy(payload, []byte("HEADER-DATA-PAYLOAD"))

	header := ExtractHeader(payload, 6)
	if string(header) != "HEADER" {
		t.Fatalf("ExtractHeader() = %q, want %q", header, "HEADER")
	}
	if cap(header) != 6 {
		t.Fatalf("cap(header) = %d, want 6 (ne doit pas retenir les 1024 octets)", cap(header))
	}
	if unsafe.SliceData(header) == unsafe.SliceData(payload) {
		t.Fatal("header partage le même backing array que payload")
	}

	// Modifier payload ne doit pas affecter header.
	payload[0] = 'X'
	if header[0] != 'H' {
		t.Fatalf("header[0] = %q après mutation de payload, want 'H'", header[0])
	}
}

func TestIsolatedPrefixPreventsAppendOverwrite(t *testing.T) {
	base := []int{10, 20, 30, 40, 50}
	prefix := IsolatedPrefix(base, 2)

	if len(prefix) != 2 || cap(prefix) != 2 {
		t.Fatalf("len=%d cap=%d, want len=2 cap=2", len(prefix), cap(prefix))
	}

	extended := append(prefix, 999)
	if !slices.Equal(extended, []int{10, 20, 999}) {
		t.Fatalf("extended = %v, want [10 20 999]", extended)
	}
	if !slices.Equal(base, []int{10, 20, 30, 40, 50}) {
		t.Fatalf("base a été corrompu par append sur prefix : %v", base)
	}
}

func TestTruncatePointersClearsDiscardedTail(t *testing.T) {
	type record struct{ id int }

	backing := []*record{{id: 1}, {id: 2}, {id: 3}, {id: 4}}
	s := backing

	s = TruncatePointers(s, 2)
	if len(s) != 2 {
		t.Fatalf("len(s) = %d, want 2", len(s))
	}
	if s[0].id != 1 || s[1].id != 2 {
		t.Fatalf("éléments conservés incorrects : %+v", s)
	}

	// Vérifier que les pointeurs libérés dans le backing array sont bien à nil.
	if backing[2] != nil || backing[3] != nil {
		t.Fatalf("fuite de pointeurs dans le backing array : backing[2]=%v backing[3]=%v", backing[2], backing[3])
	}
}

func TestMarshalItemsJSONNilVsEmpty(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{name: "nil slice becomes []", input: nil, want: "[]"},
		{name: "empty slice stays []", input: []string{}, want: "[]"},
		{name: "non-empty slice", input: []string{"go", "slices"}, want: `["go","slices"]`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MarshalItemsJSON(tc.input)
			if err != nil {
				t.Fatalf("MarshalItemsJSON() error = %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("MarshalItemsJSON() = %s, want %s", got, tc.want)
			}
		})
	}
}

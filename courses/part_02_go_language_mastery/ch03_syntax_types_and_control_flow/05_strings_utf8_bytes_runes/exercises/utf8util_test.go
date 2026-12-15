package utf8util

import (
	"testing"
	"unicode/utf8"
)

func TestInspect(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Stats
	}{
		{
			name: "ascii simple",
			in:   "Go",
			want: Stats{Bytes: 2, Runes: 2, Valid: true},
		},
		{
			name: "accents et emoji",
			in:   "café 🚀",
			want: Stats{Bytes: 10, Runes: 6, Valid: true},
		},
		{
			name: "octets utf8 invalides",
			in:   string([]byte{0xff, 0xfe}),
			want: Stats{Bytes: 2, Runes: 2, Valid: false},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Inspect(tc.in)
			if got != tc.want {
				t.Fatalf("Inspect(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestTruncateRunes(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		maxRunes int
		want     string
	}{
		{name: "zero", in: "été", maxRunes: 0, want: ""},
		{name: "negatif", in: "été", maxRunes: -2, want: ""},
		{name: "coupe sur accents", in: "été chaud", maxRunes: 3, want: "été"},
		{name: "coupe sur emoji", in: "Go 🚀🔥!", maxRunes: 4, want: "Go 🚀"},
		{name: "plus grand que la longueur", in: "café", maxRunes: 10, want: "café"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := TruncateRunes(tc.in, tc.maxRunes)
			if got != tc.want {
				t.Fatalf("TruncateRunes(%q, %d) = %q, want %q", tc.in, tc.maxRunes, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Fatalf("TruncateRunes(%q, %d) a produit de l'UTF-8 invalide: %x", tc.in, tc.maxRunes, got)
			}
		})
	}
}

func TestReverseRunes(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: ""},
		{in: "golang", want: "gnalog"},
		{in: "café", want: "éfac"},
		{in: "a🚀b", want: "b🚀a"},
	}

	for _, tc := range tests {
		if got := ReverseRunes(tc.in); got != tc.want {
			t.Errorf("ReverseRunes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestJoinWithBuilder(t *testing.T) {
	got := JoinWithBuilder([]string{"go", "utf8", "café"}, " / ")
	want := "go / utf8 / café"
	if got != want {
		t.Fatalf("JoinWithBuilder = %q, want %q", got, want)
	}
	if empty := JoinWithBuilder(nil, ","); empty != "" {
		t.Fatalf("JoinWithBuilder(nil) = %q, want empty", empty)
	}
}

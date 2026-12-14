package greet

import "testing"

func TestMessage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "nom renseigné", in: "Monde", want: "Bonjour, Monde !"},
		{name: "nom vide", in: "", want: "Bonjour, ingénieur Go !"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Message(tc.in)
			if got != tc.want {
				t.Errorf("Message(%q) = %q, attendu %q", tc.in, got, tc.want)
			}
		})
	}
}

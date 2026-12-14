package calc

import (
	"errors"
	"testing"
)

func TestAverage(t *testing.T) {
	tests := []struct {
		name    string
		values  []float64
		want    float64
		wantErr error
	}{
		{
			name:   "valeurs positives",
			values: []float64{10, 20, 30},
			want:   20,
		},
		{
			name:   "une seule valeur",
			values: []float64{42.5},
			want:   42.5,
		},
		{
			name:    "slice vide",
			values:  nil,
			wantErr: ErrEmptySlice,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Average(tc.values)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Average(%v) erreur = %v, attendu %v", tc.values, err, tc.wantErr)
			}
			if tc.wantErr == nil && got != tc.want {
				t.Errorf("Average(%v) = %v, attendu %v", tc.values, got, tc.want)
			}
		})
	}
}

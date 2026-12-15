package deferpatterns

import (
	"errors"
	"reflect"
	"testing"
)

func TestLIFOTrace(t *testing.T) {
	got := LIFOTrace()
	want := []string{"start", "end", "defer-3", "defer-2", "defer-1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LIFOTrace() = %v, attendu %v", got, want)
	}
}

func TestArgEvaluationVsClosure(t *testing.T) {
	imm, cls := ArgEvaluationVsClosure()
	if imm != 10 {
		t.Errorf("immediateVal = %d, attendu 10", imm)
	}
	if cls != 42 {
		t.Errorf("closureVal = %d, attendu 42", cls)
	}
}

func TestWriteWithSafeClose(t *testing.T) {
	errWrite := errors.New("échec écriture")
	errClose := errors.New("échec fermeture")

	tests := []struct {
		name      string
		writeErr  error
		closeErr  error
		wantWrite bool
		wantClose bool
	}{
		{name: "succès complet", writeErr: nil, closeErr: nil},
		{name: "erreur écriture seule", writeErr: errWrite, closeErr: nil, wantWrite: true},
		{name: "erreur fermeture seule", writeErr: nil, closeErr: errClose, wantClose: true},
		{name: "erreur écriture et fermeture", writeErr: errWrite, closeErr: errClose, wantWrite: true, wantClose: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := &Resource{Name: tc.name, CloseErr: tc.closeErr}
			err := WriteWithSafeClose(res, func() error { return tc.writeErr })

			if !res.Closed {
				t.Fatalf("la ressource n'a pas été fermée")
			}
			if got := errors.Is(err, errWrite); got != tc.wantWrite {
				t.Errorf("errors.Is(err, errWrite) = %v, attendu %v (err=%v)", got, tc.wantWrite, err)
			}
			if got := errors.Is(err, errClose); got != tc.wantClose {
				t.Errorf("errors.Is(err, errClose) = %v, attendu %v (err=%v)", got, tc.wantClose, err)
			}
		})
	}
}

func TestProcessAllClosesPerIteration(t *testing.T) {
	r1 := &Resource{Name: "r1"}
	r2 := &Resource{Name: "r2"}
	r3 := &Resource{Name: "r3"}

	var closedBeforeCurrent []bool
	err := ProcessAll([]*Resource{r1, r2, r3}, func(curr *Resource) error {
		if curr == r2 {
			closedBeforeCurrent = append(closedBeforeCurrent, r1.Closed)
		}
		if curr == r3 {
			closedBeforeCurrent = append(closedBeforeCurrent, r1.Closed && r2.Closed)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("ProcessAll() erreur inattendue : %v", err)
	}
	if !reflect.DeepEqual(closedBeforeCurrent, []bool{true, true}) {
		t.Fatalf("les ressources précédentes doivent être fermées avant l'itération suivante : %v", closedBeforeCurrent)
	}
	if !r3.Closed {
		t.Fatalf("la dernière ressource r3 n'a pas été fermée")
	}
}

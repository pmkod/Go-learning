package typednil

import (
	"bytes"
	"testing"
)

func TestValidateBrokenDemonstratesTypedNilTrap(t *testing.T) {
	// Même avec une entrée valide, ValidateBroken retourne une interface non-nil
	// contenant (type dynamique = *ValidationError, valeur dynamique = nil).
	err := ValidateBroken("alice")
	if err == nil {
		t.Fatal("attendu : err != nil à cause du typed nil")
	}

	valErr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("type dynamique attendu *ValidationError, obtenu %T", err)
	}
	if valErr != nil {
		t.Fatalf("valeur dynamique attendue nil, obtenue %+v", valErr)
	}
}

func TestValidateFixedReturnsTrueNil(t *testing.T) {
	if err := ValidateFixed("alice"); err != nil {
		t.Fatalf("ValidateFixed(\"alice\") = %v, attendu nil", err)
	}
	if err := ValidateFixed(""); err == nil {
		t.Fatal("ValidateFixed(\"\") = nil, attendu une erreur")
	}
}

func TestWriteOptionalWithTrueNil(t *testing.T) {
	if err := WriteOptional(nil, "ok"); err != nil {
		t.Fatalf("WriteOptional(nil, ...) = %v, attendu nil", err)
	}

	var buf bytes.Buffer
	if err := WriteOptional(&buf, "rapport"); err != nil {
		t.Fatalf("WriteOptional(&buf, ...) = %v, attendu nil", err)
	}
	if buf.String() != "rapport" {
		t.Fatalf("buf = %q, attendu %q", buf.String(), "rapport")
	}
}

func TestComparingUncomparableInterfacesPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("comparer deux interfaces contenant []int doit provoquer un panic")
		}
	}()

	var a any = []int{1, 2}
	var b any = []int{1, 2}
	_ = (a == b)
}

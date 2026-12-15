package closures

import (
	"reflect"
	"testing"
)

func TestNewCounterIndependence(t *testing.T) {
	c1 := NewCounter(0)
	c2 := NewCounter(100)

	if got := c1(); got != 1 {
		t.Fatalf("c1() #1 = %d, attendu 1", got)
	}
	if got := c1(); got != 2 {
		t.Fatalf("c1() #2 = %d, attendu 2", got)
	}
	if got := c2(); got != 101 {
		t.Fatalf("c2() #1 = %d, attendu 101", got)
	}
	if got := c1(); got != 3 {
		t.Fatalf("c1() #3 = %d, attendu 3", got)
	}
}

func TestFilterInt(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6}
	evens := FilterInt(input, func(n int) bool { return n%2 == 0 })
	want := []int{2, 4, 6}
	if !reflect.DeepEqual(evens, want) {
		t.Fatalf("FilterInt(evens) = %v, attendu %v", evens, want)
	}

	all := FilterInt(input, nil)
	if !reflect.DeepEqual(all, input) {
		t.Fatalf("FilterInt(nil) = %v, attendu %v", all, input)
	}
}

func TestCompose(t *testing.T) {
	pipeline := Compose(TrimAndLower, nil, Prefix("user:"))
	got := pipeline("  Alice  ")
	if got != "user:alice" {
		t.Fatalf("pipeline() = %q, attendu %q", got, "user:alice")
	}
}

func TestFunctionalOptions(t *testing.T) {
	defaultCfg := NewClientConfig("https://api.example.com")
	if defaultCfg.TimeoutSeconds != 30 || defaultCfg.MaxRetries != 3 {
		t.Fatalf("valeurs par défaut inattendues : %+v", defaultCfg)
	}

	customCfg := NewClientConfig(
		"https://api.example.com",
		WithTimeout(10),
		nil,
		WithMaxRetries(5),
	)
	if customCfg.TimeoutSeconds != 10 || customCfg.MaxRetries != 5 {
		t.Fatalf("configuration personnalisée inattendue : %+v", customCfg)
	}
}

func TestLoopVarCaptureGo122Plus(t *testing.T) {
	// Depuis Go 1.22, chaque itération de boucle for possède sa propre variable i.
	getters := make([]func() int, 0, 4)
	for i := 0; i < 4; i++ {
		getters = append(getters, func() int { return i })
	}

	for want, fn := range getters {
		if got := fn(); got != want {
			t.Fatalf("getters[%d]() = %d, attendu %d", want, got, want)
		}
	}
}

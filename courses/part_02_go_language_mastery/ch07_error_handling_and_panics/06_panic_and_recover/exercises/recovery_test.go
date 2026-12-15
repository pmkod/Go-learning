package recovery

import (
	"errors"
	"runtime"
	"strings"
	"testing"
)

func TestSafeCall(t *testing.T) {
	t.Run("success returns nil", func(t *testing.T) {
		err := SafeCall(func() error {
			return nil
		})
		if err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("normal error is preserved", func(t *testing.T) {
		expected := errors.New("business failure")
		err := SafeCall(func() error {
			return expected
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected %v, got %v", expected, err)
		}
	})

	t.Run("string panic is converted to PanicError with stack", func(t *testing.T) {
		err := SafeCall(func() error {
			panic("unexpected nil state")
		})

		var panicErr *PanicError
		if !errors.As(err, &panicErr) {
			t.Fatalf("expected *PanicError, got %T (%v)", err, err)
		}
		if panicErr.Value != "unexpected nil state" {
			t.Fatalf("unexpected panic value: %v", panicErr.Value)
		}
		if !strings.Contains(string(panicErr.Stack), "TestSafeCall") {
			t.Fatalf("expected stack trace to contain TestSafeCall, got:\n%s", panicErr.Stack)
		}
	})

	t.Run("panic(nil) yields non-nil *runtime.PanicNilError since Go 1.21", func(t *testing.T) {
		err := SafeCall(func() error {
			panic(nil)
		})

		var panicErr *PanicError
		if !errors.As(err, &panicErr) {
			t.Fatalf("expected *PanicError for panic(nil), got %v", err)
		}
		if _, ok := panicErr.Value.(*runtime.PanicNilError); !ok {
			t.Fatalf("expected *runtime.PanicNilError, got %T", panicErr.Value)
		}
	})
}

func TestRunTaskInGoroutineRecoversPanic(t *testing.T) {
	err := RunTaskInGoroutine(func() error {
		var s []int
		_ = s[10] // Déclenche un runtime panic (index out of range).
		return nil
	})

	var panicErr *PanicError
	if !errors.As(err, &panicErr) {
		t.Fatalf("expected *PanicError from child goroutine, got %v", err)
	}
	if panicErr.Value == nil || len(panicErr.Stack) == 0 {
		t.Fatalf("expected non-empty value and stack in PanicError: %+v", panicErr)
	}
}

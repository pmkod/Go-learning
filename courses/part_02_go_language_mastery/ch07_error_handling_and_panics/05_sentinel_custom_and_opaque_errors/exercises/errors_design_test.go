package errorsdesign

import (
	"errors"
	"testing"
)

func TestStoreErrorsDesign(t *testing.T) {
	t.Run("sentinel error for missing user", func(t *testing.T) {
		store := NewStore(2)
		err := store.AddItem("unknown", "doc-1")
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("expected ErrUserNotFound, got %v", err)
		}
	})

	t.Run("custom error type for quota exceeded", func(t *testing.T) {
		store := NewStore(1)
		store.RegisterUser("alice")

		if err := store.AddItem("alice", "doc-1"); err != nil {
			t.Fatalf("unexpected error on first item: %v", err)
		}

		err := store.AddItem("alice", "doc-2")
		var quotaErr *QuotaExceededError
		if !errors.As(err, &quotaErr) {
			t.Fatalf("expected *QuotaExceededError, got %v", err)
		}
		if quotaErr.UserID != "alice" || quotaErr.Limit != 1 || quotaErr.Current != 1 {
			t.Fatalf("unexpected QuotaExceededError fields: %+v", quotaErr)
		}
	})

	t.Run("opaque error inspected by behavior", func(t *testing.T) {
		store := NewStore(2)
		store.RegisterUser("bob")
		store.SetSimulateTimeout(true)

		err := store.AddItem("bob", "doc-1")
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}
		if !IsTimeout(err) {
			t.Fatalf("expected IsTimeout(err) == true, got false for %v", err)
		}
	})
}

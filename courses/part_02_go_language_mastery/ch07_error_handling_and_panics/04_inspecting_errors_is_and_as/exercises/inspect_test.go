package inspect

import (
	"errors"
	"fmt"
	"testing"
)

func TestClassifyError(t *testing.T) {
	baseTimeout := errors.New("i/o timeout")

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil error",
			err:  nil,
			want: "ok",
		},
		{
			name: "wrapped sentinel error",
			err:  fmt.Errorf("fetch user 42: %w", fmt.Errorf("db query: %w", ErrNotFound)),
			want: "not_found",
		},
		{
			name: "wrapped validation error",
			err: fmt.Errorf("create order: %w", &ValidationError{
				Field:   "email",
				Message: "missing @",
			}),
			want: "validation:email",
		},
		{
			name: "retryable transient error",
			err: fmt.Errorf("call payment api: %w", &TransientError{
				Op:        "charge",
				Retryable: true,
				Err:       baseTimeout,
			}),
			want: "retryable",
		},
		{
			name: "non-retryable transient error falls back to internal",
			err: &TransientError{
				Op:        "charge",
				Retryable: false,
				Err:       baseTimeout,
			},
			want: "internal",
		},
		{
			name: "joined errors containing sentinel",
			err:  errors.Join(errors.New("cache miss"), fmt.Errorf("store: %w", ErrNotFound)),
			want: "not_found",
		},
		{
			name: "formatted with %v breaks unwrap chain",
			err:  fmt.Errorf("opaque wrapper: %v", ErrNotFound),
			want: "internal",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyError(tc.err)
			if got != tc.want {
				t.Fatalf("ClassifyError(%v) = %q, want %q", tc.err, got, tc.want)
			}
		})
	}
}

func TestTransientErrorPreservesUnderlyingCause(t *testing.T) {
	cause := errors.New("connection reset by peer")
	err := fmt.Errorf("sync: %w", &TransientError{
		Op:        "dial",
		Retryable: true,
		Err:       cause,
	})

	if !errors.Is(err, cause) {
		t.Fatalf("expected errors.Is to find underlying cause %v", cause)
	}

	var te *TransientError
	if !errors.As(err, &te) {
		t.Fatalf("expected errors.As to extract *TransientError")
	}
	if te.Op != "dial" || !te.IsRetryable() {
		t.Fatalf("unexpected TransientError fields: %+v", te)
	}
}

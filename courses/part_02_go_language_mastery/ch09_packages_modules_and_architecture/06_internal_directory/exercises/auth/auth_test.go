package auth_test

import (
	"errors"
	"testing"

	"example.com/ch09-internal/auth"
	"example.com/ch09-internal/internal/config"
)

func TestAuthenticatorDigestAndVerify(t *testing.T) {
	t.Parallel()

	authenticator, err := auth.NewAuthenticator(config.Default())
	if err != nil {
		t.Fatalf("NewAuthenticator() unexpected error: %v", err)
	}

	digest, err := authenticator.Digest("s3cr3t-pass")
	if err != nil {
		t.Fatalf("Digest() unexpected error: %v", err)
	}
	if digest == "" || digest == "s3cr3t-pass" {
		t.Fatalf("Digest() returned invalid digest: %q", digest)
	}

	tests := []struct {
		name    string
		secret  string
		digest  string
		wantErr error
	}{
		{
			name:    "secret valide",
			secret:  "s3cr3t-pass",
			digest:  digest,
			wantErr: nil,
		},
		{
			name:    "mauvais secret",
			secret:  "wrong-pass",
			digest:  digest,
			wantErr: auth.ErrInvalidCredentials,
		},
		{
			name:    "secret vide",
			secret:  "",
			digest:  digest,
			wantErr: auth.ErrEmptySecret,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := authenticator.Verify(tc.secret, tc.digest)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Verify() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewAuthenticatorRejectsEmptySalt(t *testing.T) {
	t.Parallel()

	_, err := auth.NewAuthenticator(config.Config{AppName: "test", Salt: ""})
	if err == nil {
		t.Fatal("NewAuthenticator() expected error for empty salt, got nil")
	}
}

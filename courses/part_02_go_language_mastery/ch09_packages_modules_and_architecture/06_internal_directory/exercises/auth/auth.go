package auth

import (
	"errors"
	"fmt"

	"example.com/ch09-internal/auth/internal/hash"
	"example.com/ch09-internal/internal/config"
)

var (
	// ErrEmptySecret est retournée lorsqu'un secret vide est fourni.
	ErrEmptySecret = errors.New("auth: secret must not be empty")
	// ErrInvalidCredentials est retournée lorsque le secret ne correspond pas.
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
)

// Authenticator encapsule la génération et la vérification d'empreintes.
// Il s'appuie sur auth/internal/hash sans exposer ce sous-package à ses appelants.
type Authenticator struct {
	salt string
}

// NewAuthenticator crée un Authenticator à partir de la configuration interne du module.
func NewAuthenticator(cfg config.Config) (*Authenticator, error) {
	if cfg.Salt == "" {
		return nil, errors.New("auth: salt must not be empty")
	}
	return &Authenticator{salt: cfg.Salt}, nil
}

// Digest produit l'empreinte stockable d'un secret.
func (a *Authenticator) Digest(secret string) (string, error) {
	if secret == "" {
		return "", ErrEmptySecret
	}
	return hash.Sum(a.salt, secret), nil
}

// Verify compare un secret en clair avec son empreinte enregistrée.
func (a *Authenticator) Verify(secret, expectedDigest string) error {
	if secret == "" {
		return ErrEmptySecret
	}
	computed := hash.Sum(a.salt, secret)
	if !hash.Equal(computed, expectedDigest) {
		return fmt.Errorf("%w", ErrInvalidCredentials)
	}
	return nil
}

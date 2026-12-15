package inspect

import (
	"errors"
	"fmt"
)

// ErrNotFound est une erreur sentinelle indiquant qu'une ressource est introuvable.
var ErrNotFound = errors.New("resource not found")

// ValidationError transporte des métadonnées structurées sur un champ invalide.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on field %q: %s", e.Field, e.Message)
}

// Retryable est une interface comportementale pour identifier une erreur transitoire.
type Retryable interface {
	IsRetryable() bool
}

// TransientError enveloppe une erreur sous-jacente et indique si l'opération peut être retentée.
type TransientError struct {
	Op        string
	Retryable bool
	Err       error
}

func (e *TransientError) Error() string {
	return fmt.Sprintf("transient error during %s: %v", e.Op, e.Err)
}

func (e *TransientError) Unwrap() error {
	return e.Err
}

func (e *TransientError) IsRetryable() bool {
	return e.Retryable
}

// ClassifyError inspecte une erreur (potentiellement enveloppée ou agrégée via errors.Join)
// et retourne une catégorie normalisée exploitable par une couche supérieure.
func ClassifyError(err error) string {
	if err == nil {
		return "ok"
	}

	if errors.Is(err, ErrNotFound) {
		return "not_found"
	}

	var valErr *ValidationError
	if errors.As(err, &valErr) {
		return "validation:" + valErr.Field
	}

	var retryable Retryable
	if errors.As(err, &retryable) && retryable.IsRetryable() {
		return "retryable"
	}

	return "internal"
}

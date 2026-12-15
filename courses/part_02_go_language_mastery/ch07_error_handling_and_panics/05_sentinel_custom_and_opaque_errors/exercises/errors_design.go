package errorsdesign

import (
	"errors"
	"fmt"
)

// 1. Erreur sentinelle : état d'erreur simple sans métadonnées structurées.
var ErrUserNotFound = errors.New("user not found")

// 2. Type d'erreur personnalisé : transporte des données structurées pour l'appelant.
type QuotaExceededError struct {
	UserID  string
	Limit   int
	Current int
}

func (e *QuotaExceededError) Error() string {
	return fmt.Sprintf("user %q exceeded quota (%d/%d)", e.UserID, e.Current, e.Limit)
}

// 3. Erreur opaque interne avec comportement : le type concret n'est pas exporté.
type timeoutBehavior interface {
	IsTimeout() bool
}

type backendTimeoutError struct {
	op string
}

func (e *backendTimeoutError) Error() string {
	return fmt.Sprintf("backend timeout during %s", e.op)
}

func (e *backendTimeoutError) IsTimeout() bool {
	return true
}

// IsTimeout inspecte un comportement sans exposer le type concret backendTimeoutError.
func IsTimeout(err error) bool {
	var tb timeoutBehavior
	return errors.As(err, &tb) && tb.IsTimeout()
}

// Store simule un stockage d'éléments par utilisateur avec quota maximal.
type Store struct {
	limit           int
	items           map[string][]string
	simulateTimeout bool
}

func NewStore(limit int) *Store {
	return &Store{
		limit: limit,
		items: make(map[string][]string),
	}
}

func (s *Store) SetSimulateTimeout(enabled bool) {
	s.simulateTimeout = enabled
}

func (s *Store) RegisterUser(userID string) {
	if _, exists := s.items[userID]; !exists {
		s.items[userID] = nil
	}
}

func (s *Store) AddItem(userID, item string) error {
	if s.simulateTimeout {
		return fmt.Errorf("store add item: %w", &backendTimeoutError{op: "write"})
	}

	existing, exists := s.items[userID]
	if !exists {
		return fmt.Errorf("store add item %q: %w", userID, ErrUserNotFound)
	}

	if len(existing) >= s.limit {
		return fmt.Errorf("store add item: %w", &QuotaExceededError{
			UserID:  userID,
			Limit:   s.limit,
			Current: len(existing),
		})
	}

	s.items[userID] = append(existing, item)
	return nil
}

package memory

import (
	"slices"
	"sync"

	"example.com/tasksvc/internal/task"
)

// Vérification à la compilation que *Store satisfait bien task.Repository.
var _ task.Repository = (*Store)(nil)

// Store implémente task.Repository en mémoire avec protection concurrente.
type Store struct {
	mu    sync.RWMutex
	items map[string]task.Task
}

// NewStore crée un Store en mémoire prêt à l'emploi.
func NewStore() *Store {
	return &Store{
		items: make(map[string]task.Task),
	}
}

// Save enregistre ou remplace une tâche par valeur (sans partager de pointeur interne).
func (s *Store) Save(t task.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[t.ID] = t
	return nil
}

// FindByID retourne la tâche correspondant à id ou task.ErrNotFound.
func (s *Store) FindByID(id string) (task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.items[id]
	if !ok {
		return task.Task{}, task.ErrNotFound
	}
	return t, nil
}

// List retourne une copie triée par ID de toutes les tâches stockées.
func (s *Store) List() ([]task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]task.Task, 0, len(s.items))
	for _, t := range s.items {
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b task.Task) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return out, nil
}

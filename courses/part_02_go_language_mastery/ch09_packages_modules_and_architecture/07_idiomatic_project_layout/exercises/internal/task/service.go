package task

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// Repository définit le besoin de persistance côté consommateur (package task).
// Le domaine task ne dépend ainsi d'aucune implémentation de stockage concrète.
type Repository interface {
	Save(t Task) error
	FindByID(id string) (Task, error)
	List() ([]Task, error)
}

// Service porte la logique métier liée aux tâches.
type Service struct {
	repo Repository
	now  func() time.Time
	seq  atomic.Uint64
}

// NewService construit un Service avec une dépendance Repository explicite.
func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  time.Now,
	}
}

// Create valide le titre, génère un identifiant et enregistre une nouvelle tâche.
func (s *Service) Create(title string) (Task, error) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return Task{}, ErrEmptyTitle
	}

	id := fmt.Sprintf("task-%d", s.seq.Add(1))
	t := Task{
		ID:        id,
		Title:     cleanTitle,
		Done:      false,
		CreatedAt: s.now().UTC(),
	}

	if err := s.repo.Save(t); err != nil {
		return Task{}, fmt.Errorf("task create %q: %w", cleanTitle, err)
	}
	return t, nil
}

// Complete marque une tâche existante comme terminée.
func (s *Service) Complete(id string) (Task, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return Task{}, fmt.Errorf("task complete %s: %w", id, err)
	}
	t.Done = true
	if err := s.repo.Save(t); err != nil {
		return Task{}, fmt.Errorf("task complete save %s: %w", id, err)
	}
	return t, nil
}

// List retourne l'ensemble des tâches enregistrées.
func (s *Service) List() ([]Task, error) {
	items, err := s.repo.List()
	if err != nil {
		return nil, fmt.Errorf("task list: %w", err)
	}
	return items, nil
}

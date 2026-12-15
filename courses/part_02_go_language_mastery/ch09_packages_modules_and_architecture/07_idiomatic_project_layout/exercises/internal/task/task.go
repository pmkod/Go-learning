package task

import (
	"errors"
	"time"
)

var (
	// ErrNotFound indique qu'aucune tâche ne correspond à l'identifiant demandé.
	ErrNotFound = errors.New("task: not found")
	// ErrEmptyTitle indique qu'un titre vide ou composé d'espaces a été fourni.
	ErrEmptyTitle = errors.New("task: title must not be empty")
)

// Task représente une entité métier du domaine task.
type Task struct {
	ID        string
	Title     string
	Done      bool
	CreatedAt time.Time
}

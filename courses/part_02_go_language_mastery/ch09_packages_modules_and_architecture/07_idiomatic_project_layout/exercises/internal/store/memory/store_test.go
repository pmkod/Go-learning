package memory_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"example.com/tasksvc/internal/store/memory"
	"example.com/tasksvc/internal/task"
)

func TestStoreCRUD(t *testing.T) {
	t.Parallel()

	store := memory.NewStore()

	if _, err := store.FindByID("missing"); !errors.Is(err, task.ErrNotFound) {
		t.Fatalf("FindByID(missing) error = %v, want ErrNotFound", err)
	}

	t1 := task.Task{ID: "task-2", Title: "Deuxième"}
	t2 := task.Task{ID: "task-1", Title: "Première"}

	if err := store.Save(t1); err != nil {
		t.Fatalf("Save(t1) unexpected error: %v", err)
	}
	if err := store.Save(t2); err != nil {
		t.Fatalf("Save(t2) unexpected error: %v", err)
	}

	got, err := store.FindByID("task-1")
	if err != nil {
		t.Fatalf("FindByID(task-1) unexpected error: %v", err)
	}
	if got.Title != "Première" {
		t.Errorf("Title = %q, want %q", got.Title, "Première")
	}

	list, err := store.List()
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(list) != 2 || list[0].ID != "task-1" || list[1].ID != "task-2" {
		t.Fatalf("List() = %+v, want sorted [task-1, task-2]", list)
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	t.Parallel()

	store := memory.NewStore()
	const workers = 16

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(n int) {
			defer wg.Done()
			id := fmt.Sprintf("task-%02d", n)
			if err := store.Save(task.Task{ID: id, Title: "Concurrent"}); err != nil {
				t.Errorf("Save(%s) error: %v", id, err)
				return
			}
			if _, err := store.FindByID(id); err != nil {
				t.Errorf("FindByID(%s) error: %v", id, err)
			}
			if _, err := store.List(); err != nil {
				t.Errorf("List() error: %v", err)
			}
		}(i)
	}
	wg.Wait()

	list, err := store.List()
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(list) != workers {
		t.Fatalf("len(List()) = %d, want %d", len(list), workers)
	}
}

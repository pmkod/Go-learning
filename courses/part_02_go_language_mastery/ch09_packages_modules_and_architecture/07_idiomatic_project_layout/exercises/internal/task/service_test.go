package task_test

import (
	"errors"
	"slices"
	"testing"

	"example.com/tasksvc/internal/task"
)

// fakeRepo est une doublure minimaliste locale au test unitaire du domaine.
// Elle prouve que internal/task se teste sans dépendre de internal/store/memory.
type fakeRepo struct {
	items map[string]task.Task
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: make(map[string]task.Task)}
}

func (f *fakeRepo) Save(t task.Task) error {
	f.items[t.ID] = t
	return nil
}

func (f *fakeRepo) FindByID(id string) (task.Task, error) {
	t, ok := f.items[id]
	if !ok {
		return task.Task{}, task.ErrNotFound
	}
	return t, nil
}

func (f *fakeRepo) List() ([]task.Task, error) {
	out := make([]task.Task, 0, len(f.items))
	for _, t := range f.items {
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

func TestServiceCreateValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		wantTitle string
		wantErr   error
	}{
		{name: "titre nominal", input: "Écrire les tests", wantTitle: "Écrire les tests"},
		{name: "espaces superflus", input: "  Configurer go.mod  ", wantTitle: "Configurer go.mod"},
		{name: "titre vide", input: "", wantErr: task.ErrEmptyTitle},
		{name: "espaces uniquement", input: "   \t\n ", wantErr: task.ErrEmptyTitle},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := task.NewService(newFakeRepo())

			got, err := svc.Create(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Create(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				if got.Title != tc.wantTitle {
					t.Errorf("Title = %q, want %q", got.Title, tc.wantTitle)
				}
				if got.ID == "" {
					t.Error("ID should not be empty")
				}
				if got.Done {
					t.Error("new task should not be marked done")
				}
			}
		})
	}
}

func TestServiceComplete(t *testing.T) {
	t.Parallel()

	svc := task.NewService(newFakeRepo())
	created, err := svc.Create("Auditer internal/")
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	completed, err := svc.Complete(created.ID)
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !completed.Done {
		t.Error("Complete() did not set Done = true")
	}

	if _, err := svc.Complete("task-inexistant"); !errors.Is(err, task.ErrNotFound) {
		t.Fatalf("Complete(unknown) error = %v, want ErrNotFound", err)
	}
}

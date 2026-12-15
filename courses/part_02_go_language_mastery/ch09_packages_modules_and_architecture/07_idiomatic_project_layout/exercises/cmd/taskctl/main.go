package main

import (
	"fmt"
	"io"
	"os"

	"example.com/tasksvc/internal/store/memory"
	"example.com/tasksvc/internal/task"
)

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "erreur: %v\n", err)
		os.Exit(1)
	}
}

// run câble les dépendances concrètes (store/memory) dans le service métier (task)
// sans contenir de logique métier propre.
func run(out io.Writer) error {
	repo := memory.NewStore()
	svc := task.NewService(repo)

	t1, err := svc.Create("Structurer le module avec cmd/ et internal/")
	if err != nil {
		return err
	}
	if _, err := svc.Create("Vérifier les tests avec -race"); err != nil {
		return err
	}
	if _, err := svc.Complete(t1.ID); err != nil {
		return err
	}

	items, err := svc.List()
	if err != nil {
		return err
	}

	for _, item := range items {
		status := "[ ]"
		if item.Done {
			status = "[x]"
		}
		fmt.Fprintf(out, "%s %s — %s\n", status, item.ID, item.Title)
	}
	return nil
}

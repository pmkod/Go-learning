package main

import (
	"fmt"
	"os"

	"example.com/ch09-internal/auth"
	"example.com/ch09-internal/internal/config"
	// Décommenter la ligne suivante provoque une erreur de compilation :
	// use of internal package example.com/ch09-internal/auth/internal/hash not allowed
	// _ "example.com/ch09-internal/auth/internal/hash"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "erreur: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Default()

	authenticator, err := auth.NewAuthenticator(cfg)
	if err != nil {
		return err
	}

	digest, err := authenticator.Digest("golang-1.25")
	if err != nil {
		return err
	}

	if err := authenticator.Verify("golang-1.25", digest); err != nil {
		return err
	}

	fmt.Printf("[%s] vérification réussie (digest=%s...)\n", cfg.AppName, digest[:12])
	return nil
}

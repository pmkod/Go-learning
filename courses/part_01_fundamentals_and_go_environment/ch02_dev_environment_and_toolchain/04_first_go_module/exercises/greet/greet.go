// Package greet fournit des fonctions de formatage de messages d'accueil.
package greet

import "fmt"

// Message retourne un message d'accueil formaté pour le nom fourni.
func Message(name string) string {
	if name == "" {
		return "Bonjour, ingénieur Go !"
	}
	return fmt.Sprintf("Bonjour, %s !", name)
}

package typednil

import (
	"fmt"
	"io"
)

// ValidationError est un type d'erreur concret implémentant error via un récepteur pointeur.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("champ %s invalide : %s", e.Field, e.Message)
}

// ValidateBroken reproduit volontairement le piège du typed nil :
// si name != "", elle retourne un (*ValidationError)(nil) converti en interface error.
// L'interface retournée a (tab = *itab(error, *ValidationError), data = nil),
// donc (err != nil) vaut true chez l'appelant.
func ValidateBroken(name string) error {
	var err *ValidationError
	if name == "" {
		err = &ValidationError{Field: "name", Message: "obligatoire"}
	}
	return err
}

// ValidateFixed corrige le piège en retournant nil littéral sur le chemin nominal.
func ValidateFixed(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "obligatoire"}
	}
	return nil
}

// WriteOptional écrit msg vers w uniquement si w n'est pas une interface nil.
// Attention : si l'appelant passe un pointeur typé nil (ex. var b *bytes.Buffer),
// w == nil vaut false et w.Write paniquera si la méthode déréférence le récepteur.
func WriteOptional(w io.Writer, msg string) error {
	if w == nil {
		return nil
	}
	_, err := io.WriteString(w, msg)
	return err
}

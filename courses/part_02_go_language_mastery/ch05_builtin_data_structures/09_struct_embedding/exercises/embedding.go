package embedding

import "fmt"

// Tagger est une interface satisfaite par promotion ou surcharge de la méthode Tag.
type Tagger interface {
	Tag() string
}

// AuditInfo regroupe des métadonnées réutilisables par composition.
type AuditInfo struct {
	ID        string
	CreatedBy string
}

// Label retourne un libellé de base.
func (a AuditInfo) Label() string {
	return "audit-base"
}

// Tag illustre l'absence de dispatch dynamique : a.Label() appelle toujours AuditInfo.Label().
func (a AuditInfo) Tag() string {
	return fmt.Sprintf("%s:%s", a.Label(), a.ID)
}

// Invoice imbrique AuditInfo sans surcharger Tag() : Tag est promue directement.
type Invoice struct {
	AuditInfo
	AmountCents int
}

// Label sur Invoice ne modifie pas ce que AuditInfo.Tag() appelle en interne.
func (i Invoice) Label() string {
	return "invoice-custom"
}

// Order imbrique AuditInfo et surcharge explicitement Tag() en déléguant à AuditInfo.Tag().
type Order struct {
	AuditInfo
	TotalCents int
}

func (o Order) Tag() string {
	return fmt.Sprintf("order(%s,cents=%d)", o.AuditInfo.Tag(), o.TotalCents)
}

// Timestamps et Source exposent tous deux un champ Name : illustre la résolution d'ambiguïté.
type Timestamps struct {
	Name string
}

type Source struct {
	Name string
}

// Event imbrique deux types ayant un champ Name : Event.Name serait ambigu,
// on expose une méthode dédiée qui qualifie explicitement chaque champ.
type Event struct {
	Timestamps
	Source
}

func (e Event) QualifiedNames() string {
	return e.Timestamps.Name + "/" + e.Source.Name
}

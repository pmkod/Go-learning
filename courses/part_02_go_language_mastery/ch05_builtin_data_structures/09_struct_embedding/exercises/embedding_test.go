package embedding

import "testing"

func TestFieldAndMethodPromotion(t *testing.T) {
	inv := Invoice{
		AuditInfo:   AuditInfo{ID: "INV-01", CreatedBy: "alice"},
		AmountCents: 2500,
	}

	// Promotion directe des champs
	if inv.ID != "INV-01" || inv.CreatedBy != "alice" {
		t.Fatalf("champs promus inattendus : ID=%q CreatedBy=%q", inv.ID, inv.CreatedBy)
	}

	// Absence de dispatch dynamique : inv.Tag() exécute AuditInfo.Tag() qui appelle AuditInfo.Label(),
	// et NON Invoice.Label().
	if got, want := inv.Tag(), "audit-base:INV-01"; got != want {
		t.Fatalf("inv.Tag() = %q, want %q", got, want)
	}
	if got, want := inv.Label(), "invoice-custom"; got != want {
		t.Fatalf("inv.Label() = %q, want %q", got, want)
	}
}

func TestMethodShadowingAndDelegation(t *testing.T) {
	ord := Order{
		AuditInfo:  AuditInfo{ID: "ORD-99", CreatedBy: "bob"},
		TotalCents: 4990,
	}

	if got, want := ord.Tag(), "order(audit-base:ORD-99,cents=4990)"; got != want {
		t.Fatalf("ord.Tag() = %q, want %q", got, want)
	}
	// La méthode imbriquée reste accessible explicitement.
	if got, want := ord.AuditInfo.Tag(), "audit-base:ORD-99"; got != want {
		t.Fatalf("ord.AuditInfo.Tag() = %q, want %q", got, want)
	}
}

func TestInterfaceSatisfactionViaEmbedding(t *testing.T) {
	taggers := []Tagger{
		AuditInfo{ID: "A-1"},
		Invoice{AuditInfo: AuditInfo{ID: "I-2"}},
		Order{AuditInfo: AuditInfo{ID: "O-3"}, TotalCents: 100},
	}

	want := []string{
		"audit-base:A-1",
		"audit-base:I-2",
		"order(audit-base:O-3,cents=100)",
	}

	for i, tg := range taggers {
		if got := tg.Tag(); got != want[i] {
			t.Fatalf("taggers[%d].Tag() = %q, want %q", i, got, want[i])
		}
	}
}

func TestExplicitDisambiguation(t *testing.T) {
	ev := Event{
		Timestamps: Timestamps{Name: "utc"},
		Source:     Source{Name: "api"},
	}

	if got, want := ev.QualifiedNames(), "utc/api"; got != want {
		t.Fatalf("ev.QualifiedNames() = %q, want %q", got, want)
	}
}

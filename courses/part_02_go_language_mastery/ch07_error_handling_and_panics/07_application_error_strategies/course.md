# 7.7. Stratégies de gestion d'erreurs dans une application complète (frontières, logs, retries)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

Maîtriser `%w`, `errors.Is`, `errors.As` et `recover` ne suffit pas à obtenir une gestion d'erreurs propre dans un service en production. Sans discipline architecturale, une même erreur est journalisée trois fois à différents étages, des messages SQL internes fuitent dans les réponses HTTP clients, et des boucles de retry relancent des requêtes non idempotentes ou définitivement invalides.

Une stratégie applicative cohérente définit **où** les erreurs sont traduites, **où** elles sont journalisées, et **quelles** erreurs déclenchent une nouvelle tentative.

---

## 2. Explication structurée

### 2.1. La règle d'or : « traiter une erreur une seule fois »

À chaque niveau de la pile d'appels, face à `err != nil`, une fonction choisit **une seule** action :
1. **Propager en enrichissant le contexte** (`return fmt.Errorf("operation %s: %w", id, err)`) **sans** écrire de log ;
2. **Traiter définitivement l'erreur** (journaliser, incrémenter une métrique, traduire en réponse HTTP/gRPC ou code de sortie CLI, appliquer un fallback) et ne plus la propager telle quelle.

Journaliser **et** retourner l'erreur à chaque couche produit des logs dupliqués, bruyants et difficiles à corréler lors d'un incident.

### 2.2. Frontières architecturales et traduction d'erreurs

Dans une application structurée en couches (Infrastructure / Persistance → Domaine / Service → Transport HTTP/gRPC/CLI), chaque frontière a une responsabilité précise :

```text
[Base de données / API externe]
        │  sql.ErrNoRows, *net.OpError, erreurs driver
        ▼
[Couche Persistance / Repository]
        │  Traduit vers des erreurs du domaine (ex. domain.ErrNotFound)
        │  ou enveloppe avec le contexte technique (table, requête)
        ▼
[Couche Domaine / Service]
        │  Applique les règles métier, enrichit le contexte métier (orderID, userID)
        │  Ne connaît ni SQL ni les statuts HTTP
        ▼
[Frontière Transport : Handler HTTP / Intercepteur gRPC / main CLI]
        │  1. Inspecte via errors.Is / errors.As
        │  2. Mappe vers un code externe (404, 400, 409, 503, 500)
        │  3. Journalise une seule fois avec log/slog (détail interne + request_id)
        │  4. Retourne un message sûr au client (jamais d'erreur interne brute)
```

| Type d'erreur détecté à la frontière HTTP | Statut HTTP typique | Niveau de log `slog` | Détail retourné au client |
| :--- | :--- | :--- | :--- |
| `domain.ErrNotFound` | `404 Not Found` | `Info` ou `Debug` | Message générique (« resource not found ») |
| `*domain.ValidationError` | `400 Bad Request` / `422` | `Info` ou `Warn` | Champs invalides et raisons métier |
| `domain.ErrConflict` | `409 Conflict` | `Warn` | Message métier sûr (« resource already exists ») |
| `context.Canceled` (client déconnecté) | `499` / aucun envoi | `Info` | — |
| Erreur interne imprévue / `5xx` | `500 Internal Server Error` | `Error` | Identifiant de corrélation uniquement (aucun détail SQL/OS) |

### 2.3. Retries : critères stricts de sécurité

Relancer automatiquement une opération en échec n'est sûr que si **quatre conditions** sont réunies :
1. **Erreur transitoire uniquement** : ne retenter que les erreurs temporaires (timeout réseau, `503 Service Unavailable`, saturation temporaire), jamais les erreurs permanentes (`400`, `401`, `404`, violation de contrainte) ni `context.Canceled` / `context.DeadlineExceeded`.
2. **Opération idempotente** : une lecture `GET` ou une écriture protégée par une clé d'idempotence peut être retentée ; une opération non idempotente (ex. débit bancaire sans clé d'idempotence) risque une double exécution si la première requête a réussi côté serveur mais que la réponse a été perdue.
3. **Nombre maximal de tentatives borné** et **backoff exponentiel avec jitter** (délai croissant + part aléatoire pour éviter les tempêtes de requêtes simultanées après une panne).
4. **Respect strict de `context.Context`** : attendre le délai de backoff dans un `select` sur `ctx.Done()` afin d'interrompre immédiatement les tentatives si la requête parente est annulée.

### 2.4. Logging structuré à la frontière (`log/slog`)

Depuis Go 1.21, la bibliothèque standard fournit `log/slog` pour émettre des logs structurés (JSON ou texte) avec des paires clé-valeur :

```go
logger.ErrorContext(ctx, "order creation failed",
	slog.String("order_id", orderID),
	slog.String("err", err.Error()),
)
```

La chaîne d'erreurs construite avec `fmt.Errorf("...: %w", err)` fournit la trace causale complète dans un seul événement de log, sans dupliquer les entrées.

---

## 3. Pratique / Code

### 3.1. Exemple de traduction à la frontière et boucle de retry contrôlée

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// Erreurs du domaine.
var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

type RetryableError struct {
	Err error
}

func (e *RetryableError) Error() string { return e.Err.Error() }
func (e *RetryableError) Unwrap() error { return e.Err }

// DoWithRetry exécute op avec un nombre borné de tentatives uniquement pour
// les erreurs marquées *RetryableError, tout en respectant l'annulation du contexte.
func DoWithRetry(ctx context.Context, maxAttempts int, baseDelay time.Duration, op func(context.Context) error) error {
	var lastErr error
	delay := baseDelay

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		lastErr = op(ctx)
		if lastErr == nil {
			return nil
		}

		// Ne jamais retenter si le contexte est annulé ou expiré.
		if errors.Is(lastErr, context.Canceled) || errors.Is(lastErr, context.DeadlineExceeded) {
			return lastErr
		}

		// Ne retenter que les erreurs explicitement transitoires.
		var retryable *RetryableError
		if !errors.As(lastErr, &retryable) {
			return lastErr
		}

		if attempt == maxAttempts {
			break
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		delay *= 2
	}

	return fmt.Errorf("after %d attempts: %w", maxAttempts, lastErr)
}

// mapDomainErrorToHTTP traduit une erreur domaine en statut HTTP et message public sûr.
func mapDomainErrorToHTTP(logger *slog.Logger, err error) (status int, publicMsg string) {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound, "resource not found"
	case errors.Is(err, ErrConflict):
		return http.StatusConflict, "resource conflict"
	default:
		// Journalisation unique à la frontière pour les erreurs internes.
		logger.Error("internal error", slog.String("err", err.Error()))
		return http.StatusInternalServerError, "internal server error"
	}
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	attempts := 0
	err := DoWithRetry(context.Background(), 3, 10*time.Millisecond, func(ctx context.Context) error {
		attempts++
		if attempts < 3 {
			return &RetryableError{Err: errors.New("upstream 503")}
		}
		return nil
	})
	fmt.Printf("retry result: err=%v (attempts=%d)\n", err, attempts)

	status, msg := mapDomainErrorToHTTP(logger, fmt.Errorf("get invoice 99: %w", ErrNotFound))
	fmt.Printf("http mapping: status=%d msg=%q\n", status, msg)
}
```

---

## 4. Pièges courants et compromis

- **Loguer à chaque niveau ET retourner l'erreur** : crée N lignes de log pour un seul incident, complique les alertes (comptage faussé) et masque l'origine réelle.
- **Exposer `err.Error()` directement dans une réponse HTTP 500** : risque de fuite d'informations sensibles (schéma SQL, chemins serveur, adresses IP internes, jetons).
- **Retenter sur `time.Sleep(delay)` au lieu d'un `select` sur `ctx.Done()`** : si la requête entrante est annulée ou que le serveur s'arrête, la goroutine reste bloquée pendant tout le backoff au lieu de se libérer immédiatement.
- **Laisser les erreurs d'infrastructure (`sql.ErrNoRows`, erreurs gRPC ou Redis) fuiter hors de la couche persistance** : couple la logique métier et les handlers HTTP au moteur de stockage choisi. Traduisez-les à la frontière du repository (`if errors.Is(err, sql.ErrNoRows) { return nil, fmt.Errorf("user %s: %w", id, domain.ErrNotFound) }`).

---

## 5. Vérification

1. Que signifie la règle « traiter une erreur une seule fois » et quel problème précis évite-t-elle en production ?
2. Pourquoi faut-il traduire `sql.ErrNoRows` en une erreur domaine (ex. `domain.ErrNotFound`) dans la couche persistance au lieu de tester `errors.Is(err, sql.ErrNoRows)` dans un handler HTTP ?
3. Citez deux conditions indispensables avant de mettre en place une boucle de retry automatique sur un appel réseau.

---

## 6. À retenir

- **Traitez chaque erreur une seule fois** : soit enrichir et retourner (`%w`), soit journaliser et répondre à la frontière, jamais les deux à chaque étage.
- **Traduisez les erreurs aux frontières d'abstraction** : la couche persistance convertit les erreurs techniques en erreurs domaine ; la frontière transport mappe les erreurs domaine vers des statuts HTTP/gRPC et des messages clients sûrs.
- **Journalisez de façon structurée (`log/slog`) à la frontière** sans exposer de détails internes au client.
- **Limitez les retries** aux opérations idempotentes et aux erreurs explicitement transitoires, avec backoff borné et respect de `context.Context`.

---

### Références fiables

- Package standard `log/slog` — `pkg.go.dev/log/slog`
- Dave Cheney, *Don't just check errors, handle them gracefully* — `dave.cheney.net/2016/04/27/dont-just-check-errors-handle-them-gracefully`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 7 (« Error Management »)
- Alex Edwards, *Let's Go Further*, gestion centralisée des erreurs HTTP et logs structurés

# Synthèse — Chapitre 7 : Gestion des erreurs et panics

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics (`7.1` à `7.7`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[7.1 — Erreurs comme valeurs](./01_errors_as_values/course.md)** | Retour explicite en dernier paramètre (`(T, error)`), absence d'exceptions pour le flux nominal, retour anticipé (*happy path* aligné à gauche), programmation des erreurs comme valeurs (ex. `bufio.Scanner.Err()`). |
| **[7.2 — Interface `error`, `errors.New` et `fmt.Errorf`](./02_error_interface_and_creation/course.md)** | Interface pré-déclarée `type error interface { Error() string }` ; `errors.New` retourne un pointeur `&errorString{text}` (comparaison par identité) ; `fmt.Errorf` pour les messages dynamiques ; conventions (minuscule initiale, pas de ponctuation finale) ; piège du pointeur typé `nil`. |
| **[7.3 — Enrichissement et chaînage (`%w`, `errors.Join`)](./03_error_wrapping_and_joining/course.md)** | `fmt.Errorf("ctx: %w", err)` préserve la cause via `Unwrap() error` ; arbres d'erreurs `Unwrap() []error` (Go 1.20+) avec `errors.Join` et multi-`%w` ; choix d'API `%w` (expose la cause) vs `%v` (isole la cause). |
| **[7.4 — Inspection avec `errors.Is` et `errors.As`](./04_inspecting_errors_is_and_as/course.md)** | `errors.Is(err, target)` pour tester une valeur sentinelle dans une chaîne ou un arbre ; `errors.As(err, &target)` pour extraire un type concret ou une interface comportementale ; exigence d'un pointeur non-`nil` pour `target` ; méthodes personnalisées `Is(error) bool` / `As(any) bool`. |
| **[7.5 — Sentinelles vs types personnalisés vs opaques](./05_sentinel_custom_and_opaque_errors/course.md)** | Erreurs opaques par défaut (couplage minimal, assertion comportementale `IsTimeout(err)`) ; erreurs sentinelles (`var ErrX`) pour des états fixes sans métadonnées ; types structurés (`type XError struct`, *pointer receiver*) pour transporter des champs exploitables. |
| **[7.6 — `panic` et `recover`](./06_panic_and_recover/course.md)** | Déroulement de la pile de la goroutine courante et exécution LIFO des `defer` ; `recover()` valide uniquement appelé directement dans un `defer` de la même goroutine ; conversion en `error` via retour nommé ; `panic(nil)` produit `*runtime.PanicNilError` (Go 1.21+) ; usage limité aux bugs/invariants (`Must*`) et aux frontières d'isolation. |
| **[7.7 — Stratégies applicatives](./07_application_error_strategies/course.md)** | Règle « traiter une erreur une seule fois » ; traduction d'erreurs aux frontières (persistance → domaine → HTTP/gRPC/CLI) ; logging structuré (`log/slog`) sans fuite de détails internes ; retries bornés uniquement sur opérations idempotentes et erreurs transitoires avec respect de `context.Context`. |

---

## Antisèche rapide

```go
// 1. Créer une erreur sentinelle ou formatée
var ErrNotFound = errors.New("not found")
err := fmt.Errorf("load user %d: %w", id, ErrNotFound)

// 2. Agréger plusieurs erreurs (ignore les nil)
joined := errors.Join(err1, err2)

// 3. Inspecter dans toute la chaîne / l'arbre d'erreurs
if errors.Is(err, ErrNotFound) { /* ... */ }

var valErr *ValidationError
if errors.As(err, &valErr) { /* utiliser valErr.Field */ }

// 4. Frontière de récupération d'un panic (même goroutine)
func safeCall(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()
	return fn()
}
```

---

## Checklist de validation avant de passer au Chapitre 8

- [ ] Je sais expliquer pourquoi `errors.New("a") == errors.New("a")` vaut `false` et comment éviter le piège du pointeur typé `nil` retourné comme `error`.
- [ ] Je sais quand utiliser `%w` vs `%v` dans `fmt.Errorf`, et comment combiner plusieurs erreurs avec `errors.Join`.
- [ ] J'ai exécuté et validé les exercices des points [`7.4`](./04_inspecting_errors_is_and_as/exercises/), [`7.5`](./05_sentinel_custom_and_opaque_errors/exercises/) et [`7.6`](./06_panic_and_recover/exercises/) avec `gofmt -l .`, `go vet ./...` et `go test -v -race ./...`.
- [ ] Je sais choisir entre erreur opaque, erreur sentinelle et type d'erreur personnalisé selon le couplage souhaité.
- [ ] Je sais implémenter une barrière `recover()` correcte dans une goroutine et appliquer la règle « traiter une erreur une seule fois » aux frontières d'une application.

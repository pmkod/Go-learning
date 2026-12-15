# 7.5. Erreurs sentinelles vs types d'erreurs personnalisés vs erreurs opaques

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'on conçoit un package Go, toutes les erreurs n'ont pas besoin du même niveau de couplage avec l'appelant. Parfois, l'appelant doit seulement savoir qu'un état précis s'est produit (fin de flux, ressource introuvable) ; parfois, il a besoin de données structurées (numéro de ligne, champ invalide, code HTTP) ; le plus souvent, il n'a besoin que de savoir si l'opération a échoué ou si une propriété comportementale (ex. erreur temporaire) est vraie, sans dépendre du type concret interne du package.

Go distingue trois modèles complémentaires : **erreurs sentinelles**, **types d'erreurs personnalisés**, et **erreurs opaques** (avec assertion sur comportement).

---

## 2. Explication structurée

### 2.1. Erreurs sentinelles (*sentinel errors*)

Une erreur sentinelle est une **variable globale exportée** au niveau du package, créée par `errors.New`, et nommée par convention avec le préfixe `Err` :

```go
var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)
```

Exemples dans la bibliothèque standard : `io.EOF`, `sql.ErrNoRows`, `os.ErrNotExist`, `context.Canceled`, `context.DeadlineExceeded`.

- **Inspection** : `errors.Is(err, pkg.ErrNotFound)`.
- **Avantage** : très simple, sans allocation supplémentaire à chaque retour (sauf si enveloppée par `fmt.Errorf`).
- **Limite** :
  - Ne transporte **aucune donnée dynamique** propre à l'occurrence (pas d'ID, pas de champ, pas de code).
  - Crée une dépendance directe entre l'appelant et le package qui définit la variable (l'appelant doit importer ce package).
  - En tant que `var` exportée, elle est techniquement mutable par un code malveillant ou buggé (`io.EOF = nil`), bien qu'une constante d'erreur (`type constError string`) existe comme variante avancée lorsque l'immutabilité stricte est requise.

### 2.2. Types d'erreurs personnalisés (*custom error types*)

Un type d'erreur personnalisé est une `struct` exportée implémentant `Error() string` (et `Unwrap() error` si elle encapsule une cause), nommée par convention avec le suffixe `Error` :

```go
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("field %q: %s", e.Field, e.Reason)
}
```

Exemples dans la bibliothèque standard : `*os.PathError`, `*net.OpError`, `*json.SyntaxError`, `*url.Error`.

- **Inspection** : `var fe *FieldError; if errors.As(err, &fe) { ... }`.
- **Avantage** : transporte des champs structurés exploitables par l'appelant (ex. `fe.Field`, `jsonErr.Offset`, `pathErr.Path`).
- **Limite** : expose le type concret dans l'API publique du package ; modifier la structure des champs exportés constitue un changement cassant (*breaking change*).

### 2.3. Erreurs opaques et assertion sur comportement (*opaque errors*)

Ce modèle, popularisé par Dave Cheney (*Don't just check errors, handle them gracefully*), consiste à **ne pas exporter** les types d'erreurs internes du package. L'appelant :
1. traite l'erreur comme **opaque** : il vérifie uniquement `err != nil`, la propage ou la journalise ;
2. lorsque un branchement conditionnel est réellement nécessaire (ex. décider d'un retry), il interroge un **comportement** via une petite interface (ou une fonction helper exportée par le package) :

```go
// Interface comportementale, définie côté consommateur ou exposée minimalement.
type temporary interface {
	Temporary() bool
}

func IsTemporary(err error) bool {
	var t temporary
	return errors.As(err, &t) && t.Temporary()
}
```

Exemples dans la bibliothèque standard : `net.Error` (`Timeout() bool`), `os.IsNotExist` (historique, remplacé par `errors.Is(err, os.ErrNotExist)`).

- **Avantage** : couplage minimal. Le package peut refactoriser librement ses types d'erreurs internes sans casser les appelants.
- **Limite** : moins adapté si l'appelant a besoin d'accéder à plusieurs métadonnées structurées spécifiques (où un type d'erreur personnalisé est plus direct).

### 2.4. Tableau de décision

| Modèle | Quand l'utiliser | Comment l'inspecter | Couplage API |
| :--- | :--- | :--- | :--- |
| **Erreur opaque** (par défaut) | L'appelant n'a pas besoin de distinguer la cause, ou seulement via une propriété comportementale (`Timeout()`, `Retryable()`) | `err != nil` ou `errors.As(err, &behaviorIface)` / helper `IsX(err)` | Minimal |
| **Erreur sentinelle** (`var ErrX`) | État d'échec attendu, fini, sans contexte structuré requis par le code appelant (`ErrNotFound`, `io.EOF`) | `errors.Is(err, pkg.ErrX)` | Moyen (dépendance sur la variable) |
| **Type personnalisé** (`type XError struct`) | L'appelant doit lire des données dynamiques structurées (champ, position, statut HTTP, liste d'erreurs) | `var e *pkg.XError; errors.As(err, &e)` | Fort (dépendance sur le type et ses champs) |

---

## 3. Pratique / Code

Un module d'exercices comparant les trois modèles dans un mini-service de stockage utilisateur est disponible dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── errors_design.go
└── errors_design_test.go
```

- [`exercises/errors_design.go`](./exercises/errors_design.go) implémente :
  - une erreur sentinelle `ErrUserNotFound` ;
  - un type personnalisé `*QuotaExceededError` exposant `UserID`, `Limit` et `Current` ;
  - une erreur opaque interne `backendTimeoutError` (non exportée) exposant le comportement `IsTimeout() bool`, consommée via le helper `IsTimeout(err error) bool`.
- [`exercises/errors_design_test.go`](./exercises/errors_design_test.go) teste les trois stratégies, y compris après enveloppement avec `fmt.Errorf("%w")`.

Exécutez les vérifications :

```bash
cd courses/part_02_go_language_mastery/ch07_error_handling_and_panics/05_sentinel_custom_and_opaque_errors/exercises
gofmt -l .
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Multiplier les erreurs sentinelles inutilement** : créer une sentinelle pour chaque condition mineure alourdit l'API publique et fige des détails d'implémentation. Par défaut, commencez par une erreur opaque (`fmt.Errorf(...)`) et n'exportez une sentinelle ou un type que lorsqu'un appelant a un besoin concret de brancher dessus.
- **Mélanger les conventions de nommage** : en Go, une variable sentinelle porte le préfixe `Err` (`ErrNotFound`) et un type d'erreur porte le suffixe `Error` (`QuotaExceededError`). Respecter cette convention rend immédiatement visible si un symbole s'utilise avec `errors.Is` ou `errors.As`.
- **Utiliser une erreur sentinelle mutable alors que l'immutabilité est critique** : dans une bibliothèque très exposée, une `type errConst string` (`func (e errConst) Error() string { return string(e) }`) déclarée en `const ErrNotFound = errConst("not found")` ne peut pas être réassignée. En contrepartie, deux constantes de même type et même chaîne seraient égales, il faut donc un type distinct par package si l'on choisit cette technique.
- **Exporter le type concret alors qu'une fonction helper `IsX(err)` suffit** : si la seule question que pose l'appelant est booléenne (ex. « est-ce retentable ? »), un comportement ou une fonction `IsRetryable(err)` évite de figer la structure interne.

---

## 5. Vérification

1. Quelle différence d'usage distingue une erreur sentinelle (`var ErrX`) d'un type d'erreur personnalisé (`type XError struct`) ?
2. Pourquoi l'approche par erreur opaque + assertion comportementale réduit-elle le couplage entre packages ?
3. **Mini-exercice** : dans [`exercises/errors_design.go`](./exercises/errors_design.go), ajoutez une erreur sentinelle `ErrInvalidUserID` retournée par `Store.Get` et `Store.AddItem` lorsque `userID == ""`, et ajoutez les cas de test correspondants dans [`exercises/errors_design_test.go`](./exercises/errors_design_test.go).

---

## 6. À retenir

- **Erreur opaque** par défaut : vérifiez `err != nil`, enrichissez le contexte et ne créez un contrat inspectable que si l'appelant doit prendre une décision différente selon la cause.
- **Erreur sentinelle** (`var Err...`) : adaptée aux états d'erreur simples et sans métadonnées ; s'inspecte avec `errors.Is`.
- **Type personnalisé** (`type ...Error struct`) : adapté lorsque l'appelant a besoin de champs structurés ; s'inspecte avec `errors.As` (toujours avec un *pointer receiver*).
- **Assertion comportementale** (`errors.As` vers une petite interface non exportée ou fonction `IsX(err)`) : permet de réagir à une propriété (timeout, retryable) sans exposer les types internes.

---

### Références fiables

- Dave Cheney, *Don't just check errors, handle them gracefully* — `dave.cheney.net/2016/04/27/dont-just-check-errors-handle-them-gracefully`
- *Working with Errors in Go 1.13* — `go.dev/blog/go1.13-errors`
- *Effective Go — Errors* — `go.dev/doc/effective_go#errors`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, erreurs #49 à #52

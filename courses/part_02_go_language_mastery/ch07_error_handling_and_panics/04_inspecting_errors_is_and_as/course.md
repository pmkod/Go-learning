# 7.4. Inspecter les erreurs avec `errors.Is` et `errors.As`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

Dès qu'une erreur a été enveloppée une ou plusieurs fois avec `%w`, `errors.Join` ou un type structuré implémentant `Unwrap`, les vérifications directes `err == ErrNotFound` et les *type assertions* directes `err.(*MyError)` échouent : elles ne testent que le nœud le plus externe de l'erreur.

Le package `errors` fournit deux fonctions de parcours d'arbre d'erreurs :
- **`errors.Is`** pour tester si une **valeur d'erreur cible** (souvent une erreur sentinelle) est présente dans l'arbre ;
- **`errors.As`** pour extraire une erreur d'un **type concret ou d'une interface cible** présente dans l'arbre.

---

## 2. Explication structurée

### 2.1. `errors.Is(err, target error) bool`

`errors.Is` effectue un parcours en profondeur (*depth-first*) de l'arbre d'erreurs à partir de `err`. Pour chaque nœud `x` visité :
1. Si `x == target` (et que le type dynamique de `x` est comparable), elle retourne `true`.
2. Sinon, si `x` implémente la méthode `Is(error) bool` et que `x.Is(target)` retourne `true`, elle retourne `true`.
3. Sinon, elle descend dans les enfants retournés par `x.Unwrap() error` ou `x.Unwrap() []error`.

```go
if errors.Is(err, os.ErrNotExist) {
	// L'erreur (même enveloppée plusieurs fois) correspond à un fichier inexistant.
}
```

> **Remarque sur `target == nil`** : `errors.Is(nil, nil)` retourne `true`, tandis que `errors.Is(nonNilErr, nil)` retourne `false`.

### 2.2. `errors.As(err error, target any) bool`

`errors.As` parcourt le même arbre d'erreurs en profondeur. Pour chaque nœud `x` visité :
1. Si la valeur dynamique de `x` est assignable au type pointé par `target`, elle écrit `x` dans `*target` et retourne `true`.
2. Sinon, si `x` implémente `As(any) bool` et que `x.As(target)` retourne `true`, elle retourne `true`.
3. Sinon, elle descend dans les enfants via `Unwrap()`.

```go
var pathErr *os.PathError
if errors.As(err, &pathErr) {
	fmt.Printf("opération=%s chemin=%s cause=%v\n", pathErr.Op, pathErr.Path, pathErr.Err)
}
```

**Exigence stricte sur `target`** : `target` **doit être un pointeur non-`nil`** vers :
- soit un type concret qui implémente `error` (ex. `var pe *os.PathError` puis `&pe`, donc un `**os.PathError`),
- soit un type interface (ex. `var tempErr interface{ Temporary() bool }` puis `&tempErr`).

Si `target` ne respecte pas cette règle (par exemple `nil`, ou une valeur non-pointeur), `errors.As` déclenche un **`panic`** à l'exécution.

### 2.3. Tableau comparatif : `==` / *type assertion* vs `errors.Is` / `errors.As`

| Besoin | Forme directe (fragile au wrapping) | Forme recommandée (compatible wrapping & `Join`) |
| :--- | :--- | :--- |
| Tester une erreur sentinelle (valeur précise) | `err == sql.ErrNoRows` | `errors.Is(err, sql.ErrNoRows)` |
| Extraire un type structuré (`*MyError`) | `e, ok := err.(*MyError)` | `var e *MyError; errors.As(err, &e)` |
| Tester un comportement (interface) | `t, ok := err.(TimeoutError)` | `var t TimeoutError; errors.As(err, &t)` |

### 2.4. Personnaliser la correspondance avec `Is(error) bool`

Un type d'erreur personnalisé peut implémenter `Is(target error) bool` pour contrôler l'équivalence logique (par exemple, comparer uniquement un code d'erreur ou faire correspondre une erreur technique à une erreur sentinelle du domaine) :

```go
type HTTPStatusError struct {
	StatusCode int
	URL        string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("http %d on %s", e.StatusCode, e.URL)
}

func (e *HTTPStatusError) Is(target error) bool {
	var other *HTTPStatusError
	if target == ErrUnauthorized && e.StatusCode == 401 {
		return true
	}
	if errors.As(target, &other) {
		return e.StatusCode == other.StatusCode
	}
	return false
}
```

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── inspect.go
└── inspect_test.go
```

- [`exercises/inspect.go`](./exercises/inspect.go) définit :
  - une erreur sentinelle `ErrNotFound` ;
  - un type structuré `*ValidationError` (champ, message) ;
  - une interface comportementale `Retryable` (`IsRetryable() bool`) et un type `*TransientError` qui l'implémente et enveloppe une cause via `Unwrap() error` ;
  - une fonction `ClassifyError(err error) string` qui inspecte une erreur potentiellement enveloppée ou agrégée par `errors.Join` à l'aide de `errors.Is` et `errors.As`.
- [`exercises/inspect_test.go`](./exercises/inspect_test.go) vérifie le comportement sur des erreurs simples, enveloppées par `%w`, agrégées par `errors.Join` et combinées.

Exécutez les vérifications :

```bash
cd courses/part_02_go_language_mastery/ch07_error_handling_and_panics/04_inspecting_errors_is_and_as/exercises
gofmt -l .
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Passer `target` sans `&` (ou un mauvais niveau d'indirection) à `errors.As`** :
  ```go
  var pe *os.PathError
  errors.As(err, pe)  // PANIC : target est un pointeur nil (*os.PathError == nil) !
  errors.As(err, &pe) // CORRECT : &pe est un **os.PathError non-nil
  ```
  `go vet` détecte la plupart de ces erreurs statiquement (`errorsas` analyzer).
- **Passer une variable d'interface `error` comme `target` (`var target error; errors.As(err, &target)`)** : comme tout type d'erreur satisfait `error`, `errors.As` correspondrait systématiquement au premier nœud, ce qui n'a aucune utilité (et est signalé par `go vet`).
- **Ordre des branches dans un arbre `errors.Join`** : `errors.As` s'arrête au **premier** nœud correspondant dans le parcours en profondeur (gauche à droite). Si une erreur agrégée contient deux `*ValidationError`, `errors.As` ne retourne que la première.
- **Utiliser `errors.Is` sur un type non comparable** : si une erreur personnalisée est une `struct` contenant une slice ou une map (implémentée avec un *value receiver*), `errors.Is` évite le `panic` en vérifiant d'abord la comparabilité par réflexion, mais l'égalité `==` ne pourra jamais matcher. Préférez systématiquement des *pointer receivers* pour les types d'erreur structurés.

---

## 5. Vérification

1. Pourquoi `err == os.ErrNotExist` échoue-t-il alors que `errors.Is(err, os.ErrNotExist)` réussit lorsqu'une erreur a été enveloppée avec `fmt.Errorf("read: %w", err)` ?
2. Pourquoi écrit-on `var pe *os.PathError; errors.As(err, &pe)` (avec `&pe`, donc un double pointeur `**os.PathError`) et non `errors.As(err, pe)` ?
3. **Mini-exercice** : dans [`exercises/inspect.go`](./exercises/inspect.go) et [`exercises/inspect_test.go`](./exercises/inspect_test.go), ajoutez une détection pour `ErrUnauthorized` (nouvelle erreur sentinelle) dans `ClassifyError` qui retourne `"unauthorized"`, puis écrivez un test qui valide ce cas lorsque `ErrUnauthorized` est enveloppé deux fois par `fmt.Errorf("%w")` et combiné via `errors.Join`.

---

## 6. À retenir

- Utilisez **`errors.Is(err, target)`** au lieu de `err == target` pour tester l'appartenance d'une erreur sentinelle dans une chaîne ou un arbre d'erreurs.
- Utilisez **`errors.As(err, &target)`** au lieu d'une *type assertion* directe pour extraire un type concret ou une interface comportementale.
- Le second argument de `errors.As` doit toujours être un **pointeur non-`nil`** vers la variable cible (vérifié en grande partie par `go vet`).
- Les deux fonctions traversent automatiquement `Unwrap() error` et `Unwrap() []error` et respectent les méthodes personnalisées `Is(error) bool` et `As(any) bool`.

---

### Références fiables

- Package standard `errors` (`Is`, `As`) — `pkg.go.dev/errors`
- *Working with Errors in Go 1.13* — `go.dev/blog/go1.13-errors`
- Analyseur `errorsas` de `go vet` — `pkg.go.dev/golang.org/x/tools/go/analysis/passes/errorsas`
- Jon Bodner, *Learning Go* (2e éd.), Chapitre 9 (« Errors »)

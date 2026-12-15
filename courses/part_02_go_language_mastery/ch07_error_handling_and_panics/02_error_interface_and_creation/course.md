# 7.2. L'interface `error`, `errors.New` et `fmt.Errorf`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Pour que n'importe quel package — bibliothèque standard, dépendance tierce ou code applicatif — puisse retourner et propager des erreurs de façon uniforme sans couplage fort, Go définit un contrat minimal intégré au langage : l'interface pré-déclarée `error`. Tout type qui sait produire une représentation textuelle de son échec satisfait automatiquement cette interface.

---

## 2. Explication structurée

### 2.1. Définition de l'interface `error`

Le type `error` est une interface pré-déclarée dans le bloc univers (*universe block*) de Go :

```go
type error interface {
	Error() string
}
```

Ses propriétés découlent directement des règles sur les interfaces vues au Chapitre 6 :
- **Satisfaction implicite** : tout type possédant une méthode `Error() string` implémente `error`, sans mot-clé `implements`.
- **Valeur zéro** : la valeur zéro d'une variable de type `error` est `nil` (absence d'erreur).
- **Comparabilité et identité** : une valeur `error` contient une paire `(type dynamique, valeur dynamique)`. Deux `error` sont égales avec `==` si leurs types dynamiques sont identiques (et comparables) et leurs valeurs dynamiques égales.

### 2.2. Créer une erreur statique avec `errors.New`

La fonction `errors.New(text string) error` du package standard `errors` crée une erreur contenant un simple message texte. Son implémentation dans la bibliothèque standard est instructive :

```go
package errors

func New(text string) error {
	return &errorString{text}
}

type errorString struct {
	s string
}

func (e *errorString) Error() string {
	return e.s
}
```

Un détail essentiel est l'usage d'un **pointeur** `&errorString{text}` (et d'un *pointer receiver* `(e *errorString)`). Conséquence directe :

```go
err1 := errors.New("EOF")
err2 := errors.New("EOF")
fmt.Println(err1 == err2) // false : deux adresses mémoire distinctes
```

Ce choix est volontaire : deux erreurs indépendantes créées par deux packages différents ne doivent pas être considérées égales simplement parce qu'elles ont le même texte. L'égalité avec `==` vérifie l'**identité de l'instance** (utile pour les erreurs sentinelles, point `7.5`).

### 2.3. Créer une erreur formatée avec `fmt.Errorf`

Lorsque le message d'erreur doit inclure des valeurs dynamiques (identifiant, chemin, code, borne), on utilise `fmt.Errorf` :

```go
if port < 1 || port > 65535 {
	return fmt.Errorf("invalid port %d: must be in [1, 65535]", port)
}
```

- Sans le verbe `%w`, `fmt.Errorf` formate la chaîne (comme `fmt.Sprintf`) et retourne une erreur équivalente à `errors.New(formatted)`.
- Avec le verbe `%w` (abordé en détail au point `7.3`), `fmt.Errorf` **enveloppe** (*wraps*) une ou plusieurs erreurs existantes tout en préservant leur inspectabilité via `errors.Is` et `errors.As`.

### 2.4. Conventions de rédaction des messages d'erreur

Les *Go Code Review Comments* définissent des conventions précises pour les chaînes retournées par `Error() string` :
1. **Pas de majuscule initiale** (sauf nom propre ou acronyme comme `HTTP`, `SQL`, `EOF`), car le message sera fréquemment préfixé par l'appelant (`fmt.Errorf("load config: %w", err)`).
2. **Pas de ponctuation finale** (`.`, `!`, `\n`), pour la même raison de composabilité.
3. **Message concis et informatif** : indiquer l'opération échouée et les paramètres pertinents (sans inclure de données sensibles comme un mot de passe ou un jeton).

```go
// Mauvais
errors.New("Failed to open file.")

// Bon
fmt.Errorf("open config %q: %w", path, err)
```

---

## 3. Pratique / Code

```go
package main

import (
	"errors"
	"fmt"
)

// Type d'erreur minimal implémentant l'interface error.
type RangeError struct {
	Value int
	Min   int
	Max   int
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("value %d out of range [%d, %d]", e.Value, e.Min, e.Max)
}

func validatePort(port int) error {
	if port < 1 || port > 65535 {
		return &RangeError{Value: port, Min: 1, Max: 65535}
	}
	return nil
}

func main() {
	// 1. Comparaison d'identité avec errors.New
	a := errors.New("connection closed")
	b := errors.New("connection closed")
	fmt.Println("a == b :", a == b) // false

	// 2. Erreur formatée avec fmt.Errorf
	fmtErr := fmt.Errorf("connect host %s: timeout after %ds", "db.local", 5)
	fmt.Println("fmtErr :", fmtErr)

	// 3. Type personnalisé satisfaisant error
	if err := validatePort(70000); err != nil {
		fmt.Println("validatePort :", err)
	}
}
```

---

## 4. Pièges courants et compromis

- **Piège du pointeur typé `nil` retourné comme `error`** (rappel du point `6.8`) :
  ```go
  func bad() error {
      var err *RangeError // nil de type *RangeError
      return err          // retourne une interface error NON-nil !
  }
  ```
  Ici, `bad() != nil` vaut `true`, car l'interface contient `(type: *RangeError, valeur: nil)`. Déclarez toujours la variable de retour de type `error` (`var err error`) et retournez explicitement `nil` en cas de succès.
- **Implémenter `Error() string` sur un *value receiver* pour une `struct`** : cela rend deux instances distinctes égales si leurs champs sont identiques, mais surtout si la `struct` contient un champ non comparable (ex. `[]string` ou `map`), comparer deux `error` avec `==` déclenche un `panic` à l'exécution (`comparing uncomparable type`). Utiliser un *pointer receiver* (`func (e *MyError) Error() string`) évite ce `panic` et empêche la copie de la structure.
- **Ne pas appeler `err.Error()` quand `err == nil`** : déclenche immédiatement un `panic` (*nil pointer dereference*). Vérifiez toujours `err != nil` avant d'invoquer `err.Error()`.
- **Analyser la chaîne `err.Error()` dans le code appelant (`strings.Contains(err.Error(), ...)`)** : couplage fragile au texte humain, qui peut changer d'une version à l'autre. Utilisez `errors.Is` et `errors.As` (point `7.4`).

---

## 5. Vérification

1. Pourquoi `errors.New("boom") == errors.New("boom")` retourne-t-il `false` en Go ?
2. Quel est le risque si une fonction retourne une variable locale de type `*MyError` initialisée à `nil` dans une fonction dont le type de retour est `error` ?
3. Corrigez les deux messages d'erreur suivants selon les conventions officielles Go :
   - `errors.New("Invalid user ID.")`
   - `fmt.Errorf("Database query failed: %v!", err)`

---

## 6. À retenir

- `error` est une interface pré-déclarée réduite à une seule méthode : `Error() string`.
- `errors.New` retourne un pointeur `&errorString{text}` afin que l'égalité porte sur l'identité de l'erreur et non sur son texte.
- `fmt.Errorf` permet de formater des valeurs dynamiques (et d'envelopper des erreurs avec `%w`).
- Les messages d'erreur commencent par une minuscule, ne se terminent pas par une ponctuation, et ne doivent pas être parsés programmatiquement.
- Ne retournez jamais un pointeur typé `nil` comme valeur de type `error` : retournez explicitement `nil`.

---

### Références fiables

- *The Go Programming Language Specification — Errors* — `go.dev/ref/spec#Errors`
- Package standard `errors` — `pkg.go.dev/errors`
- Package standard `fmt` (`Errorf`) — `pkg.go.dev/fmt#Errorf`
- *Go Code Review Comments — Error Strings* — `go.dev/wiki/CodeReviewComments#error-strings`

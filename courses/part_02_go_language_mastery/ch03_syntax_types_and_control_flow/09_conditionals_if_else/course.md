# 3.9. Structures conditionnelles (`if`, `else if`, `else`) et instruction courte dans `if`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3B — Contrôler le déroulement d'un programme)
- **Point du sommaire** : `3.9` (`sources/table_of_contents.md`)

---

## 1. Intuition

L'instruction `if` permet d'exécuter un bloc de code uniquement lorsqu'une condition booléenne est vraie. Go impose une syntaxe épurée : pas de parenthèses autour de la condition, accolades obligatoires, et aucune conversion implicite vers `bool` (un entier `0` ou une chaîne `""` n'est pas « faux »).

Go ajoute également une fonctionnalité idiomatique très utilisée : l'**instruction courte d'initialisation** directement dans le `if`, qui limite strictement la portée d'une variable temporaire (comme `err` ou une valeur extraite d'une map) au bloc conditionnel.

---

## 2. Explication structurée

### 2.1. Syntaxe de base

```go
if condition {
	// exécuté si condition == true
} else if autreCondition {
	// exécuté si condition == false et autreCondition == true
} else {
	// exécuté sinon
}
```

Règles syntaxiques strictes :
- **Condition strictement de type `bool`** : `if x` où `x` est un `int` ou une `string` ne compile pas ; il faut écrire `if x != 0` ou `if s != ""`.
- **Accolades `{ ... }` toujours obligatoires**, même pour une seule instruction.
- **`else` doit suivre `}` sur la même ligne** (`} else {`), en raison de l'insertion automatique de points-virgules par le lexer.
- **Pas d'opérateur ternaire `cond ? a : b`** en Go : le choix est délibéré (*Go FAQ*) pour éviter les expressions imbriquées illisibles ; on utilise un `if`/`else` explicite.

### 2.2. Instruction courte dans `if` (`if init; cond`)

On peut placer une instruction courte (généralement une déclaration `:=`) avant la condition, séparée par `;` :

```go
if n, err := strconv.Atoi(input); err != nil {
	return fmt.Errorf("entier invalide %q: %w", input, err)
} else {
	fmt.Println("valeur parsée:", n)
}
// Ici, ni n ni err ne sont accessibles : leur portée s'arrête au bloc if/else.
```

Portée exacte :
- Les variables déclarées dans l'instruction courte sont visibles dans la **condition**, dans le bloc **`if`**, et dans tous les blocs **`else if` / `else`** associés.
- Elles ne sont **plus visibles** après la fermeture du `if`/`else`.

Cas d'usage idiomatiques principaux :
- gestion d'erreur locale : `if err := file.Close(); err != nil { ... }` ;
- test d'existence dans une map (*comma ok*) : `if val, ok := cache[key]; ok { ... }` ;
- assertion de type : `if s, ok := v.(string); ok { ... }`.

### 2.3. Style idiomatique : retours précoces (*guard clauses*) et omission de `else`

En Go idiomatique (*Effective Go*), lorsque le corps d'un `if` se termine par `return`, `break`, `continue` ou `panic`, on **omet le `else`**. Cela maintient le chemin nominal (*happy path*) aligné à gauche sans pyramide d'indentations :

```go
// Peu idiomatique (indentation inutile)
func validate(age int) error {
	if age < 0 {
		return errors.New("âge négatif")
	} else {
		if age > 150 {
			return errors.New("âge irréaliste")
		} else {
			return nil
		}
	}
}

// Idiomatique (guard clauses, chemin nominal aligné à gauche)
func validate(age int) error {
	if age < 0 {
		return errors.New("âge négatif")
	}
	if age > 150 {
		return errors.New("âge irréaliste")
	}
	return nil
}
```

---

## 3. Pratique / Code

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parsePort(raw string) (int, error) {
	if raw == "" {
		return 0, errors.New("port manquant")
	}

	// Déclaration normale lorsqu'on a besoin de 'port' après le if.
	port, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("port non numérique %q: %w", raw, err)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port hors plage [1..65535]: %d", port)
	}
	return port, nil
}

func main() {
	inputs := []string{"8080", "0", "abc", ""}

	for _, raw := range inputs {
		// Instruction courte dans if : 'port' et 'err' restent confinés à ce bloc.
		if port, err := parsePort(raw); err != nil {
			fmt.Printf("entrée %q -> erreur: %v\n", raw, err)
		} else {
			fmt.Printf("entrée %q -> valide: %d\n", raw, port)
		}
	}
}
```

---

## 4. Pièges courants et compromis

- **Utiliser l'instruction courte dans `if` quand on a besoin de la variable après le bloc** : si vous écrivez `if port, err := parsePort(raw); err != nil { return err }`, la variable `port` n'existe plus après `}`. Dans ce cas, déclarez `port, err := parsePort(raw)` sur la ligne précédente, puis testez `if err != nil`.
- **Masquer une variable externe dans l'instruction courte d'un `if`** : si `err` existe déjà au-dessus, `if v, err := f(); err != nil` crée un **nouveau** `err` local au `if` (qui ne modifie pas le `err` externe).
- **Écrire `} \n else {`** : provoque une erreur de syntaxe à cause du point-virgule automatique après `}`.
- **Empiler des `else if` sur une même variable** : au-delà de 2 ou 3 branches testant la même expression ou des conditions mutuellement exclusives, un `switch` (section `3.10`) est plus lisible.

---

## 5. Vérification

1. Pourquoi `if len(items)` ne compile-t-il pas en Go ? Comment l'écrire correctement ?
2. Quelle est la portée exacte de `v` et `ok` dans `if v, ok := m["key"]; ok { ... } else { ... }` ?
3. Pourquoi *Effective Go* recommande-t-il d'omettre le bloc `else` lorsque le bloc `if` se termine par `return` ?
4. **Mini-exercice** : écrivez une fonction `classifyTemp(c float64) string` utilisant des *guard clauses* (sans aucun `else`) qui retourne `"gel"` si `c <= 0`, `"froid"` si `c < 15`, `"tempéré"` si `c < 25`, et `"chaud"` sinon.

---

## 6. À retenir

- En Go, la condition d'un `if` est **toujours de type `bool`**, sans parenthèses, avec accolades obligatoires.
- L'instruction courte `if init; cond` restreint la portée des variables temporaires au bloc `if` et à ses `else if` / `else`.
- Il n'y a pas d'opérateur ternaire `?:` en Go.
- Privilégiez les retours précoces (*guard clauses*) sans `else` pour garder le chemin nominal aligné à gauche et éviter l'imbrication excessive.

---

### Références fiables

- *The Go Programming Language Specification — If statements* — `go.dev/ref/spec#If_statements`
- *Effective Go — Control structures (`if`)* — `go.dev/doc/effective_go#if`
- *Go FAQ — Why does Go not have the `?:` operator?* — `go.dev/doc/faq#Does_Go_have_a_ternary_form`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 2 (Erreur #2 : *Unnecessary nested code*)

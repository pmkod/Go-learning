# 8.2. Fonctions génériques et paramètres de type (`[T any]`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes
- **Point du sommaire** : `8.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Une fonction classique en Go déclare une liste de **paramètres de valeur** entre parenthèses : `func Name(x int, y int) int`.

Une **fonction générique** ajoute, juste avant cette liste de paramètres de valeur, une **liste de paramètres de type** entre crochets : `func Name[T any](x, y T) T`. Chaque paramètre de type agit comme une variable de type résolue à la compilation et bornée par une **contrainte** qui définit les opérations autorisées sur les valeurs de ce type.

---

## 2. Explication structurée

### 2.1. Syntaxe d'une déclaration de fonction générique

```go
func Identifiant[ParamType1 Contrainte1, ParamType2 Contrainte2](param1 ParamType1, param2 ParamType2) TypeRetour
```

Éléments constitutifs :
- **`[ParamType Contrainte]`** : liste des paramètres de type (*type parameter list*), délimitée par des crochets `[...]`.
- **Contrainte obligatoire** : contrairement aux paramètres de valeur où le type peut parfois être factorisé (`a, b int`), chaque paramètre de type doit avoir une contrainte (factorisation autorisée si identique : `[K, V any]`).
- **`any`** : alias prédéclaré de `interface{}`. En tant que contrainte, `any` accepte **tous les types** sans exception, mais n'autorise dans le corps de la fonction que les opérations valides pour n'importe quel type (affectation, passage en argument, retour, stockage dans un slice/pointeur, `fmt.Sprint`, etc.).

### 2.2. Conventions de nommage des paramètres de type

Par convention idiomatique en Go (issue de la bibliothèque standard) :
- Noms courts en **majuscules** (1 ou 2 lettres) pour les distinguer visuellement des paramètres de valeur :
  - `T` : type générique principal (`func Ptr[T any](v T) *T`)
  - `E` : élément d'une collection (`func Reverse[S ~[]E, E any](s S)`)
  - `S` : slice (`S ~[]E`)
  - `K`, `V` : clé et valeur d'une map (`M ~map[K]V`)
  - `M` : map
  - `T`, `U` ou `In`, `Out` : type d'entrée et type de sortie lors d'une transformation (`Map[T, U any]`).

### 2.3. Instanciation explicite vs inférence de type

Lorsqu'on appelle une fonction générique, le compilateur **instancie** la fonction avec des **arguments de type** concrets :

1. **Instanciation explicite** : vous fournissez les types entre crochets à l'appel.
   ```go
   p := Ptr[int](42)
   ```
2. **Inférence de type** : lorsque tous les paramètres de type apparaissent dans les paramètres d'entrée de la fonction, le compilateur les déduit automatiquement à partir des arguments passés.
   ```go
   p := Ptr(42) // T est inféré comme int
   ```
3. **Instanciation partielle (valeur de fonction)** : on peut instancier une fonction générique sans l'appeler pour obtenir une valeur de fonction concrète :
   ```go
   ptrInt := Ptr[int] // type : func(int) *int
   p := ptrInt(42)
   ```

> **Cas où l'instanciation explicite est obligatoire** : si un paramètre de type n'apparaît **que** dans le type de retour (et jamais dans les paramètres d'entrée), le compilateur ne peut pas l'inférer. Exemple : `Zero[T any]() T` doit être appelé `Zero[time.Duration]()`.

### 2.4. Obtenir la valeur zéro d'un type générique `T`

Un idiome très fréquent dans les fonctions génériques consiste à retourner la **valeur zéro** de `T` (par exemple en cas d'erreur ou d'élément introuvable). Comme `T` peut être n'importe quel type (`int`, `string`, `struct`, pointeur, slice), on ne peut pas écrire `return nil` ni `return 0`.

Deux écritures idiomatiques équivalentes :

```go
// Forme 1 : déclaration locale explicite (très claire)
func First[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[0], true
}

// Forme 2 : paramètre de retour nommé (zero-initialized par Go)
func FirstNamed[T any](s []T) (val T, ok bool) {
	if len(s) == 0 {
		return val, false
	}
	return s[0], true
}
```

### 2.5. Opérations autorisées avec la contrainte `any`

Avec `[T any]`, le compilateur vérifie que **toutes** les opérations du corps de la fonction sont légales pour **tous** les types Go :

| Opération | Autorisée avec `[T any]` ? | Raison |
| :--- | :---: | :--- |
| Affectation (`var x T = v`), retour, passage en argument | Oui | Valide pour tout type |
| Prendre l'adresse (`&v`), créer un slice `[]T`, `make([]T, n)` | Oui | Valide pour tout type |
| Comparaison `a == b` ou `a != b` | **Non** | Illégal pour slices, maps et fonctions (requiert `comparable`) |
| Comparaison d'ordre `a < b` | **Non** | Illégal pour structs, bool, etc. (requiert `cmp.Ordered`) |
| Arithmétique `a + b` | **Non** | Illégal pour structs, bool, pointeurs (requiert une contrainte dédiée) |
| Appel de méthode `v.String()` | **Non** | `any` ne garantit aucune méthode (requiert `fmt.Stringer`) |

---

## 3. Pratique / Code

Exemple complet illustrant plusieurs fonctions génériques idiomatiques avec `[T any]` et plusieurs paramètres de type (`[T, U any]`) :

```go
package main

import "fmt"

// Ptr retourne un pointeur vers une copie de v.
// Utile pour initialiser des champs optionnels (*string, *int, *bool) dans des structs JSON/API.
func Ptr[T any](v T) *T {
	return &v
}

// Zero retourne la valeur zéro du type T.
// T n'apparaissant pas en paramètre d'entrée, il doit être spécifié à l'appel.
func Zero[T any]() T {
	var zero T
	return zero
}

// Map transforme un slice []T en un slice []U en appliquant fn à chaque élément.
func Map[T, U any](in []T, fn func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

// Filter retourne un nouveau slice contenant uniquement les éléments satisfaisant keep.
func Filter[T any](in []T, keep func(T) bool) []T {
	var out []T
	for _, v := range in {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Reduce agrège un slice []T vers une valeur de type U en partant de initVal.
func Reduce[T, U any](in []T, initVal U, fn func(acc U, item T) U) U {
	acc := initVal
	for _, v := range in {
		acc = fn(acc, v)
	}
	return acc
}

func main() {
	// Inférence complète : T = string
	namePtr := Ptr("alice")
	fmt.Println(*namePtr)

	// Instanciation explicite obligatoire : T n'est pas dans les arguments
	z := Zero[int]()
	fmt.Println("zero int:", z)

	// Map : T = int, U = string (inférés depuis nums et la fonction anonyme)
	nums := []int{1, 2, 3, 4, 5}
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	labels := Map(evens, func(n int) string { return fmt.Sprintf("#%d", n) })
	sum := Reduce(evens, 0, func(acc, n int) int { return acc + n })

	fmt.Println("evens:", evens)
	fmt.Println("labels:", labels)
	fmt.Println("sum:", sum)
}
```

---

## 4. Pièges courants et compromis

- **Écrire `Map`/`Filter`/`Reduce` partout par habitude fonctionnelle** : en Go, une simple boucle `for` reste souvent plus lisible, plus directe et alloue moins de slices intermédiaires (enchaîner `Filter` puis `Map` alloue deux slices). Réservez ces helpers aux cas où ils réduisent réellement la répétition, ou combinez-les avec les itérateurs paresseux (`iter.Seq`, point `8.5`).
- **Tenter `if v == nil` sur un paramètre `[T any]`** : cela ne compile pas, car `T` peut être instancié avec `int` ou une `struct` pour lesquels `nil` n'est pas valide. Utilisez `var zero T` pour produire la valeur zéro.
- **Oublier la gestion du slice `nil` vs vide** : dans `Map`, `make([]U, len(in))` retourne un slice non-`nil` de longueur 0 même si `in` est `nil`. Si préserver `nil` est important (par exemple pour la sérialisation JSON `null` vs `[]`), gérez `if in == nil { return nil }` explicitement.

---

## 5. Vérification

1. Pourquoi l'appel `Zero()` ne compile-t-il pas pour `func Zero[T any]() T`, alors que `Ptr(42)` compile sans `[int]` ?
2. Que se passe-t-il si vous écrivez `func Equal[T any](a, b T) bool { return a == b }` ? Quelle contrainte faut-il utiliser à la place ?
3. Écrivez la signature et le corps d'une fonction générique `Partition[T any](in []T, pred func(T) bool) (matched, unmatched []T)` qui sépare un slice en deux selon un prédicat.

---

## 6. À retenir

- Une fonction générique place ses paramètres de type entre crochets `[T Contrainte]` juste avant les paramètres de valeur.
- La contrainte `any` accepte tous les types mais interdit toute opération spécifique (comparaison, ordre, arithmétique, méthodes).
- `var zero T` est l'idiome standard pour produire la valeur zéro d'un type générique `T`.
- Lorsque tous les paramètres de type figurent dans les paramètres d'entrée, le compilateur les infère automatiquement à l'appel.

### Références fiables

- *The Go Programming Language Specification — Function declarations & Type parameter lists* : `go.dev/ref/spec#Function_declarations`
- Tutoriel officiel Go — *Tutorial: Getting started with generics* : `go.dev/doc/tutorial/generics`
- *Learning Go* (2e éd., Jon Bodner) — Chapitre sur les génériques

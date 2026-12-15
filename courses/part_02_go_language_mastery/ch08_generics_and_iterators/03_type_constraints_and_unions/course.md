# 8.3. Contraintes de type, `comparable`, opérateur d'approximation `~T` et unions de types

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes
- **Point du sommaire** : `8.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Avec `[T any]`, le compilateur n'autorise ni `==`, ni `<`, ni `+`, ni aucun appel de méthode sur `T`. Pour écrire des fonctions génériques utiles (recherche par égalité, tri, somme, sérialisation), il faut indiquer au compilateur **quel ensemble de types** est accepté pour `T`.

En Go, une **contrainte de type** est une **interface** généralisée : au lieu de décrire uniquement un ensemble de méthodes, elle décrit un **ensemble de types (*type set*)** combinant des méthodes, des types concrets, des unions (`|`) et des types sous-jacents (`~T`).

---

## 2. Explication structurée

### 2.1. Interfaces en tant qu'ensembles de types (*type sets*)

Depuis Go 1.18, la spécification définit une interface comme un **ensemble de types** :
- Une interface contenant uniquement des méthodes (interface *basique*, ex. `fmt.Stringer`) représente l'ensemble de tous les types qui implémentent ces méthodes. Elle peut être utilisée **à la fois** comme type de variable et comme contrainte de type.
- Une interface contenant des éléments de type (ex. `int | float64` ou `~string`) est une **interface générale** : elle ne peut être utilisée **que comme contrainte de type**, jamais comme type de variable, de champ de struct ou de paramètre de fonction classique.

### 2.2. La contrainte prédéclarée `comparable`

`comparable` est une contrainte intégrée qui représente l'ensemble de tous les types supportant les opérateurs **`==` et `!=`**.

- **Types satisfaisant `comparable`** : booléens, entiers, flottants, complexes, chaînes, pointeurs, channels, tableaux d'éléments comparables, structs dont tous les champs sont comparables, ainsi que les interfaces (depuis Go 1.20).
- **Types ne satisfaisant pas `comparable`** : slices (`[]T`), maps (`map[K]V`), fonctions (`func(...)`), et toute struct/tableau contenant l'un de ces types.
- **Usage principal** : clés de `map[K]V` génériques et fonctions de recherche par égalité (`Index`, `Contains`, `Unique`).

```go
func IndexOf[T comparable](items []T, target T) int {
	for i, v := range items {
		if v == target {
			return i
		}
	}
	return -1
}
```

### 2.3. Unions de types (`A | B`) et intersections (lignes multiples)

Dans une interface de contrainte :
- Le symbole **`|`** exprime une **union** de types : le type argument doit appartenir à au moins l'un des termes listés.
- Plusieurs lignes dans une même interface expriment une **intersection** : le type argument doit satisfaire **toutes** les lignes simultanément.

```go
// Union : accepte uniquement int64 ou float64.
type Number interface {
	int64 | float64
}

// Intersection : doit avoir pour type sous-jacent int ou int64 ET implémenter fmt.Stringer.
type PrintableInt interface {
	~int | ~int64
	fmt.Stringer
}
```

Une contrainte peut aussi être écrite en ligne (syntaxe raccourcie sans le mot-clé `interface` lorsqu'elle est constituée d'un seul élément de type ou d'une union) :

```go
func Sum[T ~int | ~float64](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
```

### 2.4. L'opérateur d'approximation `~T` (type sous-jacent)

En Go, il est très courant de définir des types nommés pour le typage métier :

```go
type UserID int64
type Cents int64
type Currency string
```

Sans `~`, une contrainte `int64 | float64` **rejette** `UserID` et `Cents`, car `UserID` est un type distinct de `int64`.

L'opérateur **`~T`** signifie : **« `T` lui-même ainsi que tout type défini dont le type sous-jacent (*underlying type*) est `T` »**.

| Contrainte | `int64` | `type Cents int64` | `int32` |
| :--- | :---: | :---: | :---: |
| `int64` | Accepté | **Refusé** | Refusé |
| `~int64` | Accepté | **Accepté** | Refusé |

**Règles de validité de `~T`** (spécification Go) :
1. Le type `T` dans `~T` doit être son propre type sous-jacent (ex. `~int`, `~string`, `~[]E`, `~struct{ X int }` sont valides ; `~Cents` est invalide car le type sous-jacent de `Cents` est `int64`).
2. `T` ne peut pas être une interface (`~io.Reader` est invalide).

### 2.5. La contrainte standard `cmp.Ordered` et le package `cmp`

Depuis **Go 1.21**, la bibliothèque standard fournit dans `cmp` la contrainte `cmp.Ordered`, qui regroupe tous les types supportant `<`, `<=`, `>`, `>=` (et `==`, `!=`) :

```go
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~string
}
```

Le package `cmp` fournit également :
- `cmp.Compare[T Ordered](x, y T) int` : retourne `-1`, `0` ou `+1` (gère correctement `NaN` pour les flottants : `NaN` est ordonné avant tout autre flottant, et `NaN == NaN` retourne `0`).
- `cmp.Less[T Ordered](x, y T) bool` : ordre strict cohérent avec `NaN`.
- `cmp.Or[T comparable](vals ...T) T` (Go 1.22+) : retourne la première valeur non-zéro.

### 2.6. Contraindre un paramètre de type par un autre paramètre

Un paramètre de type peut apparaître dans la contrainte d'un autre paramètre de type. C'est le pattern standard du package `slices` pour préserver le type exact d'un slice nommé (ex. `type Scores []int`) :

```go
// S est un type dont le type sous-jacent est []E.
// Si l'appelant passe un type nommé Scores ([]int), la fonction retourne Scores (et non []int).
func CloneNonZero[S ~[]E, E comparable](s S) S {
	var zero E
	out := make(S, 0, len(s))
	for _, v := range s {
		if v != zero {
			out = append(out, v)
		}
	}
	return out
}
```

---

## 3. Pratique / Code

Un module compilable et testé est disponible dans [`exercises/`](./exercises/) :
- [`exercises/go.mod`](./exercises/go.mod)
- [`exercises/constraints.go`](./exercises/constraints.go)
- [`exercises/constraints_test.go`](./exercises/constraints_test.go)

Extrait clé de [`exercises/constraints.go`](./exercises/constraints.go) :

```go
package constraints

import (
	"cmp"
	"fmt"
)

// Signed et Unsigned illustrent des contraintes numériques avec ~T
// afin d'accepter les types définis par l'utilisateur (ex. type Cents int64).
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Float interface {
	~float32 | ~float64
}

type Number interface {
	Signed | Float
}

// Sum additionne les éléments d'un slice de nombres (y compris les types nommés).
func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

// Clamp borne v dans l'intervalle [lo, hi] pour tout type ordonné.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if cmp.Less(v, lo) {
		return lo
	}
	if cmp.Less(hi, v) {
		return hi
	}
	return v
}

// Unique préserve l'ordre et le type exact du slice (S ~[]E) en supprimant les doublons.
func Unique[S ~[]E, E comparable](items S) S {
	if items == nil {
		return nil
	}
	seen := make(map[E]struct{}, len(items))
	out := make(S, 0, len(items))
	for _, v := range items {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// FormatAll illustre une contrainte par méthode (interface basique).
func FormatAll[T fmt.Stringer](items []T) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.String()
	}
	return out
}
```

Pour exécuter les tests :

```bash
cd exercises && go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Oublier `~` dans une contrainte numérique ou de chaîne** : si vous écrivez `int | float64` au lieu de `~int | ~float64`, tout appelant passant un type métier (`type DurationMs int`) recevra une erreur de compilation. Utilisez presque toujours `~T` dans les contraintes basées sur des types primitifs.
- **Piège de `comparable` avec les interfaces (Go 1.20+)** : une variable de type `any` satisfait `comparable`. Si une fonction `Contains[T comparable]` est instanciée avec `T = any` et compare deux valeurs dynamiques non comparables (deux `[]int`), le code **compile mais panique à l'exécution** (`comparing uncomparable type []int`).
- **Comparaison directe `<` avec `NaN` sur les flottants** : avec `float64`, `math.NaN() < 1.0` et `1.0 < math.NaN()` sont tous deux `false`. Pour le tri et la comparaison générique de types `cmp.Ordered`, préférez `cmp.Less` ou `cmp.Compare` qui définissent un ordre total strict.
- **Utiliser une contrainte union comme type de variable** : `var x Number = 42` ne compile pas (`cannot use type Number outside a type constraint`). Si vous avez besoin d'une variable stockant plusieurs types dynamiquement, utilisez une interface de comportement (ou un *sum type* simulé par une interface non exportée).

---

## 5. Vérification

1. Pourquoi `type Cents int64` satisfait-il `~int64` mais pas `int64` ?
2. Quelle différence existe-t-il entre `func Dedup[E comparable](s []E) []E` et `func Dedup[S ~[]E, E comparable](s S) S` lorsqu'on passe une valeur de type `type Tags []string` ?
3. Pourquoi `type Bad interface { ~fmt.Stringer }` est-il rejeté par le compilateur ?

---

## 6. À retenir

- Une contrainte est une interface définissant un **ensemble de types** (*type set*) via des méthodes, des unions (`|`), des intersections (lignes multiples) et des approximations de type sous-jacent (`~T`).
- `comparable` autorise `==` et `!=` ainsi que l'utilisation comme clé de `map`.
- `~T` inclut `T` et tous les types nommés ayant `T` pour type sous-jacent : c'est indispensable pour accepter les types métier en Go.
- Préférez `cmp.Ordered`, `cmp.Compare` et `cmp.Less` de la bibliothèque standard plutôt que de redéfinir manuellement les contraintes d'ordre.

### Références fiables

- *The Go Programming Language Specification — Interface types & Type constraints* : `go.dev/ref/spec#Interface_types`
- Documentation officielle du package `cmp` : `pkg.go.dev/cmp`
- Blog officiel Go — *All your comparable types* (Robert Griesemer, 2023) : `go.dev/blog/comparable`

# 8.4. Types génériques (structures de données paramétrées) et inférence de type

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes
- **Point du sommaire** : `8.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

Les fonctions génériques résolvent la duplication d'algorithmes, mais de nombreuses structures de données (pile LIFO, ensemble *Set*, cache clé-valeur, file circulaire, valeur optionnelle `Result[T]`) dépendent d'un type d'élément ou de clé choisi par l'utilisateur.

Un **type générique** associe des paramètres de type à une déclaration `type` (`struct`, `slice`, `map`, `func`, `interface`). L'utilisateur instancie ensuite le type avec des arguments de type concrets (`Stack[int]`, `Set[string]`), obtenant des méthodes typées statiquement sans aucune *type assertion*.

---

## 2. Explication structurée

### 2.1. Déclaration de types génériques

Tout type défini en Go peut être paramétré :

```go
// Struct générique
type Stack[T any] struct {
	items []T
}

// Type basé sur une map générique (K doit être comparable)
type Set[K comparable] map[K]struct{}

// Type fonction générique
type Predicate[T any] func(T) bool

// Alias de type générique (supporté pleinement depuis Go 1.24)
type Pair[K comparable, V any] = struct {
	Key   K
	Value V
}
```

### 2.2. Méthodes sur un type générique

Pour déclarer une méthode sur un type générique, le récepteur doit mentionner tous les paramètres de type du type, **sans répéter les contraintes** (elles sont déjà fixées dans la déclaration du type) :

```go
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	var zero T
	s.items[last] = zero // libère les références (pointeurs/slices/strings) pour le GC
	s.items = s.items[:last]
	return v, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}
```

**Points clés sur les méthodes de types génériques** :
- Le nom du paramètre de type dans le récepteur n'a pas besoin d'être identique à celui de la déclaration `type`, mais garder le même nom (`T`, `K`, `V`) est la convention idiomatique.
- Si un paramètre de type du récepteur n'est pas utilisé dans la méthode, on peut le remplacer par `_` (ex. `func (s *Stack[_]) Len() int`), bien que répéter `T` soit plus lisible.
- **Rappel fondamental** : une méthode ne peut **pas** introduire de nouveaux paramètres de type propres à la méthode. Pour une opération impliquant un second type `U`, écrivez une fonction libre :
  ```go
  func MapStack[T, U any](s *Stack[T], fn func(T) U) *Stack[U]
  ```

### 2.3. Instanciation des types génériques vs constructeurs

Contrairement aux appels de fonctions génériques, **les types génériques ne bénéficient jamais de l'inférence de type lors de leur déclaration directe** :

```go
var s Stack[int]            // valide : argument de type explicite [int]
// var s Stack              // ERREUR : cannot use generic type Stack[T any] without instantiation
```

Pour alléger la syntaxe côté appelant lorsqu'on fournit des valeurs initiales, on définit souvent une **fonction constructeur générique**, qui elle bénéficie de l'inférence de type :

```go
func NewSet[K comparable](elems ...K) Set[K] {
	s := make(Set[K], len(elems))
	for _, e := range elems {
		s[e] = struct{}{}
	}
	return s
}

// À l'appel, K est inféré automatiquement comme string :
tags := NewSet("go", "backend", "generics")
```

### 2.4. Comment fonctionne l'inférence de type en Go

Le compilateur Go applique plusieurs mécanismes d'unification pour déduire les arguments de type manquants lors d'un appel de fonction générique :

1. **Inférence par arguments de fonction (*function argument type inference*)** : le compilateur compare le type de chaque argument passé avec le type du paramètre correspondant dans la signature.
   - Exemple : `NewSet("a", "b")` → argument `string` unifié avec `K` → `K = string`.
2. **Inférence par constantes non typées** : les constantes non typées (`42`, `3.14`, `"go"`) adoptent le type déjà fixé par un autre argument typé ; si tous les arguments sont non typés, elles prennent leur type par défaut (`int`, `float64`, `string`).
   - Exemple : `Clamp(int32(5), 0, 10)` → `T` est fixé à `int32` par le premier argument, et `0` et `10` sont convertis en `int32`.
3. **Inférence par contrainte (*constraint type inference*)** : si un paramètre de type `S` a pour contrainte `~[]E` et que l'appelant passe `Scores` (où `type Scores []int`), le compilateur déduit d'abord `S = Scores`, puis résout le type sous-jacent `[]int` pour inférer `E = int`.
4. **Inférence à partir d'arguments fonctionnels (Go 1.21+)** : lorsque vous passez une fonction générique en argument d'une autre fonction générique, Go peut unifier les paramètres de type entre elles.

**Cas où l'inférence échoue (arguments de type explicites requis)** :
- Le paramètre de type n'apparaît que dans le type de retour (`Zero[int]()`).
- Aucun argument ne permet de déterminer le type (`NewSet[string]()` sans arguments variadiques).
- Conflit de types nommés : `func Same[T any](a, b T)` appelé avec `int` et `int64` échoue ; il faut convertir explicitement l'un des arguments.

---

## 3. Pratique / Code

Un module compilable et testé est disponible dans [`exercises/`](./exercises/) :
- [`exercises/go.mod`](./exercises/go.mod)
- [`exercises/structures.go`](./exercises/structures.go)
- [`exercises/structures_test.go`](./exercises/structures_test.go)

Il implémente deux structures de données génériques idiomatiques (avec zéro valeur utile pour `Stack[T]`, prévention de fuite mémoire dans `Pop`, et ensemble `Set[K]` avec opérations ensemblistes) :

```go
package structures

import "slices"

// Stack est une pile LIFO générique dont la valeur zéro est immédiatement utilisable.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	idx := len(s.items) - 1
	val := s.items[idx]
	var zero T
	s.items[idx] = zero // évite de retenir un pointeur/slice dans le backing array
	s.items = s.items[:idx]
	return val, true
}

// Set est un ensemble de clés comparables basé sur map[K]struct{}.
type Set[K comparable] map[K]struct{}

func NewSet[K comparable](elems ...K) Set[K] {
	s := make(Set[K], len(elems))
	for _, e := range elems {
		s[e] = struct{}{}
	}
	return s
}

func (s Set[K]) Add(k K) {
	s[k] = struct{}{}
}

func (s Set[K]) Contains(k K) bool {
	_, ok := s[k]
	return ok
}

// Intersection retourne un nouvel ensemble contenant les éléments présents dans s et other.
func (s Set[K]) Intersection(other Set[K]) Set[K] {
	// Itère sur le plus petit ensemble pour réduire les lookups.
	small, large := s, other
	if len(other) < len(s) {
		small, large = other, s
	}
	res := make(Set[K])
	for k := range small {
		if large.Contains(k) {
			res.Add(k)
		}
	}
	return res
}

// ToSlice retourne une copie des éléments de la pile sans exposer le backing array.
func (s *Stack[T]) ToSlice() []T {
	return slices.Clone(s.items)
}
```

Pour exécuter les tests :

```bash
cd exercises && go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Fuites mémoire dans les structures génériques basées sur un slice (`Pop`, `Dequeue`)** : si `Stack[T]` est instancié avec un type contenant des pointeurs (`*Connection`, `string`, `[]byte`), faire seulement `s.items = s.items[:idx]` laisse la référence dans le *backing array* tant que l'emplacement n'est pas écrasé. Remettre l'élément retiré à sa valeur zéro (`var zero T; s.items[idx] = zero`) permet au Garbage Collector de libérer l'objet immédiatement.
- **Valeur zéro d'un type générique basé sur une `map`** : `var s Set[string]` crée une map `nil`. `s.Contains("a")` fonctionne (`false`), mais `s.Add("a")` **panique** (`assignment to entry in nil map`). Si vous voulez une valeur zéro utilisable en écriture, encapsulez la map dans une `struct` qui l'initialise paresseusement au premier `Add`, ou documentez l'usage obligatoire de `NewSet`.
- **Exposer un type générique inutilement complexe** : ajouter des paramètres de type à une `struct` rend chaque signature qui la manipule plus verbeuse (`*Service[Repo, Logger, Metrics]`). Les types génériques brillent pour les **conteneurs de données** et les **primitives réutilisables** (`Stack[T]`, `RingBuffer[T]`, `Cache[K, V]`, `Result[T]`), beaucoup moins pour les couches métier où les interfaces classiques sont plus lisibles.

---

## 5. Vérification

1. Pourquoi `Stack[T].Pop()` écrit-il `s.items[idx] = zero` avant `s.items = s.items[:idx]` ? Dans quel cas précis cela fait-il une différence pour le Garbage Collector ?
2. Pourquoi `NewSet("go", "rust")` compile-t-il sans préciser `[string]`, alors que `NewSet()` ne compile pas ?
3. Comment feriez-vous pour permettre l'opération `Transform` qui convertit un `Stack[T]` en `Stack[U]` sachant que les méthodes ne peuvent pas avoir de paramètres de type propres ?

---

## 6. À retenir

- Un type générique (`struct`, `slice`, `map`, `func`, `interface`, alias depuis Go 1.24) doit toujours être instancié explicitement lors d'une déclaration de variable (`var s Stack[int]`).
- Les méthodes d'un type générique reprennent les paramètres de type du récepteur sans répéter leurs contraintes, et ne peuvent pas déclarer leurs propres paramètres de type.
- L'inférence de type s'applique aux appels de fonctions génériques (y compris les constructeurs `NewSet(...)`) via l'unification des arguments et des contraintes (`S ~[]E`).
- Pensez toujours à remettre à zéro (`var zero T`) les emplacements libérés dans un slice générique pour éviter de retenir des pointeurs en mémoire.

### Références fiables

- *The Go Programming Language Specification — Type declarations & Type inference* : `go.dev/ref/spec#Type_inference`
- Blog officiel Go — *Type Parameters Proposal & Generic Type Aliases (Go 1.24)* : `go.dev/blog/alias-names`
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi) — Section sur les génériques et les fuites de mémoire dans les slices

# 8.5. Itérateurs fonctionnels (`iter.Seq`, `iter.Seq2`) et `range` sur fonction (Go 1.23+)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes
- **Point du sommaire** : `8.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Avant Go 1.23, la boucle `for range` ne pouvait parcourir que des types intégrés (`slice`, `array`, `string`, `map`, `chan`, et entier depuis Go 1.22). Si vous écriviez une structure de données personnalisée (`Set[K]`, arbre binaire, liste chaînée, flux paginé d'API), vous deviez choisir entre :
- matérialiser tous les éléments dans un slice `[]T` (allocation mémoire potentiellement énorme, impossible pour une séquence infinie) ;
- inventer une API ad hoc (`Next() bool` / `Value() T`, ou un callback `ForEach(func(T) bool)`), incompatible avec `for range`.

Depuis **Go 1.23**, le langage autorise **`for range` directement sur une fonction** respectant une signature standardisée définie dans le package **`iter`** (`iter.Seq[V]` et `iter.Seq2[K, V]`). Cela unifie l'itération paresseuse (*lazy*) en Go avec `break`, `continue`, `return` et `defer` fonctionnant de manière transparente.

---

## 2. Explication structurée

### 2.1. Les trois signatures valides pour `for range` sur fonction

La spécification Go (1.23+) accepte dans `for ... := range f` toute fonction `f` ayant l'une des trois signatures suivantes :

1. `func(yield func() bool)` — 0 valeur par itération.
2. `func(yield func(V) bool)` — 1 valeur par itération (`iter.Seq[V]`).
3. `func(yield func(K, V) bool)` — 2 valeurs par itération (`iter.Seq2[K, V]`).

Le package standard **`iter`** définit les deux types nommés les plus utilisés :

```go
package iter

type Seq[V any] func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)
```

### 2.2. Protocole d'exécution : itérateur *push* et rôle de `yield`

Un itérateur `iter.Seq[V]` est un **itérateur *push*** :
1. L'appelant écrit une boucle classique :
   ```go
   for v := range mySeq {
       if v > 10 {
           break
       }
       fmt.Println(v)
   }
   ```
2. Le compilateur transforme le corps de la boucle `for range` en une fonction `yield(v V) bool` et appelle `mySeq(yield)`.
3. À chaque élément produit, l'itérateur appelle `yield(v)` :
   - Si le corps de la boucle va au bout ou exécute `continue`, `yield` retourne **`true`** → l'itérateur peut produire l'élément suivant.
   - Si le corps de la boucle exécute **`break`**, **`return`**, ou un `goto` sortant de la boucle, `yield` retourne **`false`** → l'itérateur **doit immédiatement arrêter** de produire des éléments et retourner (sans rappeler `yield`).
4. **Règle impérative du protocole** : si `yield` retourne `false`, ne rappelez **jamais** `yield` ensuite ; le runtime déclenche un `panic` (`runtime error: range function continued iteration after function for loop body returned false`) pour empêcher toute corruption du flot de contrôle.

### 2.3. Composition paresseuse (*lazy*) et gestion des erreurs avec `iter.Seq2`

Parce qu'un itérateur est une simple valeur de fonction, on peut composer des transformations (`Filter`, `Map`, `Take`) **sans allouer de slice intermédiaire** : chaque élément traverse tout le pipeline avant que le suivant ne soit calculé.

Pour les sources faillibles (lecture ligne à ligne d'un fichier, résultats SQL, pagination HTTP), l'idiome standard utilise **`iter.Seq2[T, error]`** :

```go
for item, err := range FetchPages(ctx, client) {
	if err != nil {
		return err
	}
	process(item)
}
```

### 2.4. Intégration dans la bibliothèque standard (`slices`, `maps`, `strings`, `bytes`)

Depuis Go 1.23 (et enrichi en Go 1.24), la bibliothèque standard expose directement des itérateurs :

| Package | Fonctions retournant ou consommant des itérateurs |
| :--- | :--- |
| **`slices`** | `slices.All(s)` (`Seq2[int, E]`), `slices.Values(s)` (`Seq[E]`), `slices.Backward(s)` (`Seq2[int, E]`), `slices.Chunk(s, n)` (`Seq[S]`), `slices.Collect(seq)`, `slices.AppendSeq(s, seq)`, `slices.Sorted(seq)`, `slices.SortedFunc(seq, cmp)` |
| **`maps`** | `maps.All(m)` (`Seq2[K, V]`), `maps.Keys(m)` (`Seq[K]`), `maps.Values(m)` (`Seq[V]`), `maps.Collect(seq2)`, `maps.Insert(m, seq2)` |
| **`strings` / `bytes`** (Go 1.24+) | `strings.Lines(s)`, `strings.SplitSeq(s, sep)`, `strings.FieldsSeq(s)` (évitent l'allocation d'un `[]string` complet) |

### 2.5. Passer d'un itérateur *push* à un itérateur *pull* : `iter.Pull` et `iter.Pull2`

Dans certains algorithmes, on doit avancer **deux itérateurs en parallèle** (par exemple fusionner deux flux triés, ou comparer deux séquences élément par élément). Une boucle `for range` ne permet pas d'entrelacer deux itérateurs *push*.

`iter.Pull` convertit un `iter.Seq[V]` en deux fonctions :

```go
next, stop := iter.Pull(seq)
defer stop()

for {
	v, ok := next()
	if !ok {
		break
	}
	// traiter v
}
```

- En interne, `iter.Pull` utilise une coroutine du runtime Go pour suspendre l'itérateur à chaque `yield` et le reprendre à chaque `next()`.
- **`defer stop()` est obligatoire** : si vous arrêtez de consommer avant la fin de la séquence, `stop()` signale `false` à `yield` afin que les `defer` de l'itérateur s'exécutent et que la coroutine soit libérée.

---

## 3. Pratique / Code

Un module compilable et testé est disponible dans [`exercises/`](./exercises/) :
- [`exercises/go.mod`](./exercises/go.mod)
- [`exercises/iterators.go`](./exercises/iterators.go)
- [`exercises/iterators_test.go`](./exercises/iterators_test.go)

Extrait clé de [`exercises/iterators.go`](./exercises/iterators.go) :

```go
package iterators

import (
	"iter"
	"slices"
)

// Range retourne un itérateur paresseux sur les entiers [start, end).
func Range(start, end int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; i < end; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// Filter retourne un itérateur paresseux ne conservant que les éléments satisfaisant keep.
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Map transforme paresseusement chaque élément de seq via fn.
func Map[T, U any](seq iter.Seq[T], fn func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(fn(v)) {
				return
			}
		}
	}
}

// Take limite un itérateur aux n premiers éléments, permettant de consommer
// des séquences potentiellement infinies en arrêtant proprement la source.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count >= n {
				return
			}
		}
	}
}

// Zip combine deux itérateurs en paires (A, B) en utilisant iter.Pull,
// et s'arrête dès que l'une des deux séquences est épuisée.
func Zip[A, B any](seqA iter.Seq[A], seqB iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		nextA, stopA := iter.Pull(seqA)
		defer stopA()
		nextB, stopB := iter.Pull(seqB)
		defer stopB()

		for {
			a, okA := nextA()
			b, okB := nextB()
			if !okA || !okB {
				return
			}
			if !yield(a, b) {
				return
			}
		}
	}
}

// CollectEvensSquared montre un pipeline paresseux collecté via slices.Collect.
func CollectEvensSquared(start, end, limit int) []int {
	evens := Filter(Range(start, end), func(n int) bool { return n%2 == 0 })
	squared := Map(evens, func(n int) int { return n * n })
	return slices.Collect(Take(squared, limit))
}
```

Pour exécuter les tests :

```bash
cd exercises && go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Ignorer la valeur de retour booléenne de `yield`** : écrire `yield(v)` sans `if !yield(v) { return }` provoque un `panic` au runtime dès que l'appelant utilise `break` ou `return` dans la boucle `for range`.
- **Oublier `defer stop()` avec `iter.Pull`** : si la boucle se termine prématurément sans appeler `stop()`, la coroutine sous-jacente reste suspendue et les `defer` à l'intérieur de l'itérateur source (fermeture de fichier, libération de verrou) ne s'exécutent pas immédiatement.
- **Coût de `iter.Pull` vs itérateur *push* direct** : un itérateur *push* simple est souvent inliné par le compilateur Go et a un coût quasi nul. En revanche, `iter.Pull` alloue une coroutine interne : ne l'utilisez que lorsque l'algorithme exige réellement un contrôle *pull* (fusion de deux flux, `Zip`, parseurs).
- **Itérateur à usage unique vs réutilisable** : un itérateur sur une structure en mémoire (`slices.Values(s)`) peut être parcouru plusieurs fois ; un itérateur sur un flux réseau ou un `io.Reader` ne peut être consommé qu'une seule fois. Documentez toujours clairement si votre itérateur est *single-use* ou *reusable*.
- **Verrous tenus pendant `yield`** : si un itérateur acquiert un `sync.Mutex` et appelle `yield(v)` en gardant le verrou, le code de l'appelant dans le corps du `for range` s'exécute sous verrou (risque de *deadlock* si l'appelant rappelle une méthode verrouillée de la même structure).

---

## 5. Vérification

1. Que se passe-t-il au runtime si un itérateur `iter.Seq[int]` ignore le retour `false` de `yield` et continue à appeler `yield` ?
2. Pourquoi la composition `slices.Collect(Take(Filter(Range(0, 1_000_000), isEven), 5))` n'itère-t-elle pas jusqu'à `1_000_000` ?
3. Dans quel cas précis avez-vous besoin de `iter.Pull`, et pourquoi `defer stop()` est-il indispensable ?

---

## 6. À retenir

- Depuis Go 1.23, `for range` supporte nativement les fonctions itérateurs `iter.Seq[V]` (`func(yield func(V) bool)`) et `iter.Seq2[K, V]` (`func(yield func(K, V) bool)`).
- Un itérateur doit **toujours** vérifier `if !yield(...) { return }` pour respecter `break` et `return` côté appelant.
- Les itérateurs permettent une composition paresseuse sans allocations intermédiaires et s'intègrent directement avec `slices.Collect`, `slices.Sorted`, `maps.Keys`, `maps.Values` et `strings.Lines`.
- Utilisez `iter.Pull` / `iter.Pull2` avec `defer stop()` uniquement lorsque vous devez piloter manuellement l'avancement de plusieurs séquences en parallèle.

### Références fiables

- Blog officiel Go — *Range Over Function Types* (Ian Lance Taylor, 2024) : `go.dev/blog/range-functions`
- Documentation officielle du package `iter` : `pkg.go.dev/iter`
- Documentation officielle des packages `slices` et `maps` : `pkg.go.dev/slices`, `pkg.go.dev/maps`
- *The Go Programming Language Specification — For statements with range clause* : `go.dev/ref/spec#For_range`

# 5.5. Le package standard `slices`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Avant Go 1.21, les opérations courantes sur les slices (rechercher un élément, comparer deux slices, trier une slice de structs, supprimer une plage sans fuite mémoire, dédupliquer) obligeaient à écrire des boucles manuelles répétitives ou à recourir au package `sort` (qui imposait de définir des types implémentant `sort.Interface` ou des closures moins performantes).

Le package standard **`slices`** (introduit en Go 1.21 et enrichi avec les itérateurs `iter.Seq` en Go 1.23) fournit un ensemble complet de fonctions **génériques, sûres vis-à-vis du typage et optimisées** pour manipuler n'importe quel type de slice `~[]E`.

---

## 2. Explication structurée

Les fonctions du package `slices` se regroupent en cinq catégories fonctionnelles (vérifiées sur la bibliothèque standard Go 1.25).

### 2.1. Recherche et comparaison

| Fonction | Signature simplifiée | Complexité / Remarque |
| :--- | :--- | :--- |
| `slices.Contains` / `ContainsFunc` | `(s S, v E) bool` | $O(n)$, recherche linéaire |
| `slices.Index` / `IndexFunc` | `(s S, v E) int` | $O(n)$, retourne `-1` si absent |
| `slices.Equal` / `EqualFunc` | `(s1, s2 S) bool` | $O(n)$, `nil` et `[]E{}` sont considérés égaux |
| `slices.Compare` / `CompareFunc` | `(s1, s2 S) int` | Comparaison lexicographique (`-1`, `0`, `+1`) |
| `slices.Min` / `Max` (+ `*Func`) | `(x S) E` | $O(n)$, **panique si `x` est vide** |
| `slices.BinarySearch` / `BinarySearchFunc` | `(x S, target E) (int, bool)` | $O(\log n)$, exige une slice **déjà triée** |

### 2.2. Tri

| Fonction | Comportement |
| :--- | :--- |
| `slices.Sort(x)` | Trie en place une slice de `cmp.Ordered` (`int`, `float64`, `string`, etc.) via *pdqsort* (pattern-defeating quicksort), plus rapide que `sort.Slice`. |
| `slices.SortFunc(x, cmp)` | Trie en place avec un comparateur `func(a, b E) int` (souvent écrit avec `cmp.Compare`). |
| `slices.SortStableFunc(x, cmp)` | Même principe en préservant l'ordre relatif des éléments égaux. |
| `slices.IsSorted(x)` / `IsSortedFunc` | Vérifie en $O(n)$ si la slice est déjà triée. |
| `slices.Reverse(s)` | Inverse les éléments en place en $O(n)$. |

### 2.3. Mutation structurelle (en place avec retour de slice)

Toutes ces fonctions peuvent modifier le *backing array* de `s` et retournent la nouvelle slice (à **toujours réaffecter**). Depuis Go 1.22, les fonctions qui réduisent la longueur remettent automatiquement à zéro les éléments libérés de la queue pour éviter les fuites de pointeurs.

| Fonction | Effet |
| :--- | :--- |
| `slices.Insert(s, i, v...)` | Insère `v...` à l'indice `i`. |
| `slices.Delete(s, i, j)` | Supprime `s[i:j]` en décalant `s[j:]` et en mettant à zéro la queue. |
| `slices.DeleteFunc(s, del)` | Supprime en place tous les éléments pour lesquels `del(e)` est `true`. |
| `slices.Replace(s, i, j, v...)` | Remplace `s[i:j]` par `v...`. |
| `slices.Compact(s)` / `CompactFunc` | Supprime les doublons **consécutifs** (trier avant avec `slices.Sort` pour dédupliquer globalement). |

### 2.4. Gestion mémoire et duplication

| Fonction | Effet |
| :--- | :--- |
| `slices.Clone(s)` | Retourne une copie superficielle (*shallow copy*) dans un nouveau *backing array*. Préserve `nil` (`Clone(nil) == nil`). |
| `slices.Clip(s)` | Retourne `s[:len(s):len(s)]` : supprime la capacité inutilisée sans copier les données. |
| `slices.Grow(s, n)` | Garantit qu'au moins `n` éléments supplémentaires peuvent être ajoutés sans réallocation. |
| `slices.Concat(s1, s2, ...)` | Concatène plusieurs slices dans un nouveau *backing array* dimensionné exactement en une seule allocation. |
| `slices.Repeat(s, count)` | Retourne une nouvelle slice répétant `s` `count` fois (Go 1.23+). |

### 2.5. Fonctions basées sur les itérateurs (`iter.Seq`, Go 1.23+)

- `slices.All(s)` / `slices.Backward(s)` : itérateurs `(index, value)` avant et arrière.
- `slices.Values(s)` : itérateur sur les valeurs uniquement.
- `slices.Chunk(s, n)` : découpe `s` en sous-slices consécutives de taille `n` (sans copier les données).
- `slices.Collect(seq)` / `slices.AppendSeq(s, seq)` : matérialise un itérateur en slice.
- `slices.Sorted(seq)` / `slices.SortedFunc(seq, cmp)` : collecte un itérateur et trie le résultat (très utile avec `maps.Keys(m)`).

---

## 3. Pratique / Code

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
)

type User struct {
	Name string
	Age  int
}

func main() {
	// 1. Tri et déduplication complète (Sort + Compact)
	tags := []string{"go", "http", "go", "sql", "http", "cli"}
	slices.Sort(tags)
	tags = slices.Compact(tags)
	fmt.Println("Tags uniques triés :", tags) // [cli go http sql]

	// 2. Recherche dichotomique sur slice triée
	idx, found := slices.BinarySearch(tags, "http")
	fmt.Printf("BinarySearch('http') -> index=%d found=%v\n", idx, found)

	// 3. Tri de structs avec SortFunc + cmp.Compare
	users := []User{
		{Name: "Claire", Age: 34},
		{Name: "Adam", Age: 28},
		{Name: "Bruno", Age: 28},
	}
	slices.SortFunc(users, func(a, b User) int {
		if c := cmp.Compare(a.Age, b.Age); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	fmt.Println("Users triés :", users)

	// 4. Filtrage en place avec DeleteFunc
	nums := []int{1, 2, 3, 4, 5, 6}
	nums = slices.DeleteFunc(nums, func(n int) bool { return n%2 != 0 })
	fmt.Println("Nombres pairs :", nums) // [2 4 6]

	// 5. Découpage par lots avec slices.Chunk (Go 1.23+)
	batchIDs := []int{101, 102, 103, 104, 105}
	for batch := range slices.Chunk(batchIDs, 2) {
		fmt.Println("Lot :", batch)
	}
}
```

---

## 4. Pièges courants et compromis

- **`slices.Compact` ne supprime que les doublons consécutifs** : `slices.Compact([]int{1, 2, 1})` retourne `[1, 2, 1]`. Il faut appeler `slices.Sort` avant `slices.Compact` si l'ordre initial n'importe pas (ou utiliser une `map[T]struct{}` pour préserver l'ordre).
- **Mutation en place du *backing array*** : `slices.Delete`, `slices.DeleteFunc`, `slices.Compact` et `slices.Sort` modifient le tableau sous-jacent de la slice passée en argument. Si l'appelant conserve une autre référence à ce tableau, clonez d'abord avec `slices.Clone`.
- **Oublier la réaffectation** : écrire `slices.Delete(s, 1, 2)` sans `s = ...` corrompt `s` car le *backing array* est décalé et la fin est mise à zéro, alors que `len(s)` reste inchangée.
- **`slices.Min` / `slices.Max` sur slice vide** : provoquent un `panic`. Vérifiez `len(s) == 0` avant l'appel.
- **Copie superficielle de `slices.Clone`** : si `s` est `[]*User`, `slices.Clone(s)` crée un nouveau *backing array* contenant les **mêmes pointeurs** `*User`.

---

## 5. Vérification

1. Pourquoi `slices.Sort` est-il généralement plus rapide que `sort.Slice` ?
2. Que se passe-t-il si vous appelez `slices.BinarySearch` sur une slice non triée ?
3. **Mini-exercice** : écrivez une fonction `uniqueSorted(in []string) []string` qui retourne une nouvelle slice triée et sans doublons **sans modifier** la slice `in` d'origine (utilisez `slices.Clone`, `slices.Sort` et `slices.Compact`).

---

## 6. À retenir

- Le package standard `slices` remplace avantageusement les boucles manuelles et l'ancien package `sort` grâce aux génériques.
- `slices.Delete`, `slices.DeleteFunc`, `slices.Compact` et `slices.Replace` mutent en place et mettent à zéro les éléments retirés (Go 1.22+) : réaffectez toujours leur retour.
- `slices.Clone` isole le *backing array* ; `slices.Clip` supprime la capacité excédentaire ; `slices.Concat` fusionne en une seule allocation.
- `slices.SortFunc` + `cmp.Compare` est la méthode idiomatique pour trier des slices de structs.

### Références fiables

- Documentation officielle de la bibliothèque standard — [package `slices`](https://pkg.go.dev/slices)
- Documentation officielle de la bibliothèque standard — [package `cmp`](https://pkg.go.dev/cmp)
- Notes de version Go — [Go 1.21](https://go.dev/doc/go1.21#slices), [Go 1.22 (`slices` zeroing)](https://go.dev/doc/go1.22#slices), [Go 1.23 (`slices` iterators)](https://go.dev/doc/go1.23#slices)

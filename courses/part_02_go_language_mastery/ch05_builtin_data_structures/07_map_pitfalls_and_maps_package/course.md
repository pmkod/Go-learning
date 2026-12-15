# 5.7. Pièges des maps : map `nil`, clés comparables, accès concurrent non sécurisé et package `maps`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

Les maps Go sont simples à utiliser, mais quatre propriétés de leur implémentation causent fréquemment des plantages (`panic` ou `fatal error`) et des fuites mémoire en production :
1. Une map `nil` accepte toutes les lectures et suppressions mais **panique immédiatement à l'écriture**.
2. Les types de clés doivent être **comparables** (`==`), avec un cas particulier sur les nombres flottants `NaN`.
3. Une map n'est **pas sûre en accès concurrent** : une écriture simultanée avec une lecture ou une autre écriture provoque une erreur fatale irrécupérable (`fatal error: concurrent map read and map write`), qui ne peut pas être interceptée par `recover`.
4. Une map **ne réduit pas automatiquement** la mémoire allouée pour ses tables internes après de nombreuses suppressions (`delete`).

Enfin, le package standard **`maps`** (Go 1.21+, enrichi en Go 1.23) fournit les opérations génériques courantes (`Clone`, `Copy`, `Equal`, `DeleteFunc`, `Keys`, `Values`, `Collect`).

---

## 2. Explication structurée

### 2.1. Piège 1 : la map `nil`

La valeur zéro d'une map (`var m map[string]int`) est `nil`. Son comportement est asymétrique :

| Opération sur `var m map[string]int` (`nil`) | Résultat |
| :--- | :--- |
| `len(m)` | `0` |
| `v, ok := m["k"]` | `(0, false)` |
| `for k, v := range m` | 0 itération |
| `delete(m, "k")` | Sans effet (*no-op*) |
| **`m["k"] = 1`** | **`panic: assignment to entry in nil map`** |

C'est particulièrement piégeux dans les **structs** : si une struct contient un champ `Meta map[string]string`, une instance valeur zéro aura `Meta == nil`. Initialisez la map dans un constructeur (`New...`) ou paresseusement avant la première écriture (`if s.Meta == nil { s.Meta = make(map[string]string) }`).

### 2.2. Piège 2 : clés comparables et cas `math.NaN()`

Selon la spécification Go, le type de clé `K` d'une `map[K]V` doit supporter les opérateurs `==` et `!=` (contrainte `comparable`) :
- **Autorisés** : booléens, entiers, flottants, complexes, `string`, pointeurs, channels, interfaces (si leur type dynamique est comparable), tableaux `[N]T` (si `T` est comparable), structs dont tous les champs sont comparables.
- **Interdits à la compilation** : slices (`[]T`), maps (`map[K]V`), fonctions (`func(...)`), et toute struct/tableau contenant l'un de ces types.
- **Piège d'exécution avec les interfaces** : `map[any]int` compile, mais insérer une slice en tant que clé (`m[[]int{1}] = 1`) provoque un `panic: runtime error: hash of unhashable type []int`.
- **Cas particulier `float64` et `NaN`** : selon IEEE 754, `NaN != NaN`. Insérer `math.NaN()` comme clé crée une entrée **inaccessible** par `m[math.NaN()]` (seul `for range` ou `clear(m)` peut la voir/supprimer). Évitez les flottants comme clés de map.

### 2.3. Piège 3 : accès concurrent non sécurisé

Les maps intégrées ne posent aucun verrou (*lock*) afin de ne pas pénaliser le cas mono-goroutine.
- **Lectures concurrentes seules** : autorisées et sûres tant qu'aucune goroutine ne modifie la map.
- **Au moins une écriture (ou `delete`) concurrente avec une lecture ou une écriture** : **data race** provoquant un arrêt brutal du processus (`fatal error: concurrent map writes` ou `concurrent map read and map write`), impossible à attraper avec `recover()`.

Solutions standards (approfondies en Partie 4 — Concurrence) :
- Protéger la map avec `sync.Mutex` ou `sync.RWMutex` (solution par défaut dans 95 % des cas).
- Utiliser `sync.Map` uniquement pour ses deux cas spécialisés documentés (clés écrites une fois et lues très souvent, ou goroutines accédant à des ensembles disjoints de clés).
- Toujours exécuter les tests avec `go test -race ./...`.

### 2.4. Piège 4 : rétention mémoire après suppressions massives

Si une map atteint 1 000 000 d'entrées puis que vous supprimez 999 000 entrées via `delete`, le nombre de buckets/tables alloués en interne **ne diminue pas** : l'empreinte mémoire reste proportionnelle au pic atteint (même si les pointeurs des entrées supprimées sont libérés pour le GC).

**Remède** : pour un cache ou une map à longue durée de vie qui subit de forts pics puis se vide, reconstruisez périodiquement une nouvelle map et copiez-y les entrées restantes (`fresh := maps.Clone(old)` ou recréation via `make` + `maps.Copy`).

### 2.5. Le package standard `maps` (Go 1.21–1.25)

| Fonction | Effet |
| :--- | :--- |
| `maps.Clone(m)` | Retourne une copie superficielle (*shallow copy*) de `m` (`nil` reste `nil`). |
| `maps.Copy(dst, src)` | Copie toutes les paires de `src` dans `dst` (écrase les clés existantes ; `dst` ne doit pas être `nil`). |
| `maps.Equal(m1, m2)` / `EqualFunc` | Vérifie que deux maps ont exactement les mêmes clés et valeurs égales (`nil` et map vide sont égales). |
| `maps.DeleteFunc(m, del)` | Supprime en place toutes les entrées pour lesquelles `del(k, v)` est `true`. |
| `maps.All(m)` | Retourne un itérateur `iter.Seq2[K, V]` sur toutes les paires (Go 1.23+). |
| `maps.Keys(m)` / `maps.Values(m)` | Retournent un itérateur `iter.Seq[K]` ou `iter.Seq[V]` (Go 1.23+). |
| `maps.Collect(seq)` | Matérialise un `iter.Seq2[K, V]` en une nouvelle `map[K]V` (Go 1.23+). |
| `maps.Insert(m, seq)` | Insère toutes les paires d'un `iter.Seq2[K, V]` dans `m` (Go 1.23+). |

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	// 1. Utilisation sûre du package maps : Clone, Copy, DeleteFunc, Equal
	defaults := map[string]string{
		"env":   "prod",
		"level": "info",
		"debug": "false",
	}
	overrides := map[string]string{
		"level": "warn",
		"port":  "8080",
	}

	cfg := maps.Clone(defaults) // ne modifie pas defaults
	maps.Copy(cfg, overrides)   // fusionne overrides dans cfg

	// Supprimer toutes les entrées dont la valeur est "false"
	maps.DeleteFunc(cfg, func(_ string, v string) bool {
		return v == "false"
	})

	// Parcours déterministe avec maps.Keys + slices.Sorted (Go 1.23+)
	for _, k := range slices.Sorted(maps.Keys(cfg)) {
		fmt.Printf("%s = %s\n", k, cfg[k])
	}

	// Comparaison de contenu
	expected := map[string]string{"env": "prod", "level": "warn", "port": "8080"}
	fmt.Println("cfg == expected :", maps.Equal(cfg, expected)) // true
}
```

---

## 4. Pièges courants et compromis

- **`maps.Copy(dst, src)` avec `dst == nil`** : panique (écriture dans une map `nil`), même si `src` est non vide. Initialisez `dst` au préalable ou utilisez `maps.Clone(src)`.
- **`maps.Clone` est une copie superficielle** : pour `map[string][]int`, les clés sont copiées dans une nouvelle map, mais les slices valeurs pointent toujours vers les mêmes *backing arrays*.
- **Modifier une map pendant `for range`** :
  - `delete(m, k)` sur la clé courante (ou une autre) pendant un `for range` est **garanti sûr** par la spécification Go.
  - Insérer de nouvelles clés pendant un `for range` a un comportement non déterministe : les nouvelles clés peuvent être visitées ou ignorées durant la boucle en cours.

---

## 5. Vérification

1. Pourquoi une `fatal error: concurrent map writes` ne peut-elle pas être interceptée par `defer func() { recover() }()` ?
2. Le type `type Key struct { ID int; Tags []string }` peut-il être utilisé comme clé d'une `map[Key]int` ? Pourquoi ?
3. **Mini-exercice** : écrivez une fonction `MergeConfigs(base, override map[string]string) map[string]string` qui retourne une nouvelle map fusionnée sans jamais modifier `base` ni `override`, et qui fonctionne même si `base` ou `override` est `nil`.

---

## 6. À retenir

- Ne jamais écrire dans une map `nil` (`panic`) : initialisez avec `make` ou un littéral, ou allouez paresseusement avant la première écriture.
- Les clés de map doivent être comparables ; évitez `float64` (piège `NaN`) et méfiez-vous de `map[any]V`.
- Une map n'est jamais sûre pour des écritures concurrentes : protégez-la par `sync.Mutex`/`sync.RWMutex` et vérifiez avec `go test -race`.
- Utilisez le package standard `maps` (`Clone`, `Copy`, `Equal`, `DeleteFunc`, `Keys`, `Values`) plutôt que de réécrire ces boucles manuellement.

### Références fiables

- Documentation officielle de la bibliothèque standard — [package `maps`](https://pkg.go.dev/maps)
- *The Go Programming Language Specification* — [Comparison operators](https://go.dev/ref/spec#Comparison_operators), [For statements with range clause](https://go.dev/ref/spec#For_range)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi), #27 (*Inefficient map initialization*), #28 (*Maps and memory leaks*)

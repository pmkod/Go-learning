# 5.6. Maps : création, accès, idiome *comma ok*, suppression et ordre d'itération aléatoire

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'il faut associer des clés uniques à des valeurs (par exemple un identifiant utilisateur vers son profil, un nom de route vers un handler, ou un mot vers son nombre d'occurrences) avec recherche, insertion et suppression en temps constant amorti $O(1)$, une slice impose un parcours linéaire $O(n)$.

Go fournit la structure **`map[K]V`** directement dans le langage : une **table de hachage** intégrée au runtime (implémentée historiquement par des buckets chaînés, et depuis Go 1.24 par des *Swiss Tables* à adressage ouvert dans `internal/runtime/maps`, ce qui améliore la localité de cache et les performances).

---

## 2. Explication structurée

### 2.1. Création et pré-allocation

Une variable de type `map[K]V` est en interne un **pointeur vers une structure d'en-tête de table de hachage** gérée par le runtime. Lorsqu'on la passe en argument à une fonction, c'est ce pointeur qui est copié : toute insertion ou suppression dans la fonction est donc visible par l'appelant.

Trois façons d'initialiser une map utilisable en écriture :

```go
// 1. Littéral vide
m1 := map[string]int{}

// 2. Littéral initialisé
m2 := map[string]int{
	"GET":  200,
	"POST": 201,
}

// 3. make avec indication de capacité initiale (recommandé quand la taille est connue)
m3 := make(map[string]int, 100)
```

À noter : contrairement aux slices, `cap(m)` n'existe pas pour les maps ; l'argument numérique de `make(map[K]V, hint)` est une **indication de capacité** permettant au runtime de pré-allouer les tables internes et d'éviter plusieurs agrandissements (*rehashing*) coûteux.

### 2.2. Lecture, écriture et idiome *comma ok*

- **Écriture** : `m[k] = v` insère la paire `(k, v)` ou remplace la valeur existante si `k` est déjà présente.
- **Lecture simple** : `v := m[k]` retourne la valeur associée à `k`, ou la **valeur zéro** de `V` si `k` est absente (sans jamais paniquer).
- **Idiome *comma ok*** : pour distinguer une clé **absente** d'une clé **présente dont la valeur est la valeur zéro** (ex. `0`, `""`, `false`), utilisez la forme à deux valeurs :

```go
val, ok := m[key]
if !ok {
	// La clé n'existe pas dans la map
}
```

Un cas où la lecture directe sans `ok` est au contraire idiomatique : les compteurs (`counts[word]++`) ou les ensembles (`seen := map[string]struct{}{}`). Si `word` n'existe pas, `counts[word]` renvoie `0`, puis `++` écrit `1`.

### 2.3. Suppression et vidage (`delete`, `clear`)

- `delete(m, k)` supprime la clé `k` de `m`. Si `k` n'existe pas (ou si `m` est `nil`), `delete` est une opération sans effet (*no-op*) et ne panique pas.
- `clear(m)` (Go 1.21+) supprime **toutes** les entrées de `m` en conservant l'allocation interne (utile pour réutiliser une map).
- `len(m)` retourne le nombre d'entrées actuelles en $O(1)$.

### 2.4. Ordre d'itération volontairement aléatoire

Parcourir une map avec `for k, v := range m` **ne garantit aucun ordre** : le runtime Go choisit un point de départ pseudo-aléatoire à chaque exécution de boucle `range` pour empêcher le code utilisateur de dépendre accidentellement de l'ordre interne de la table de hachage.

Si vous avez besoin d'un ordre déterministe (logs, tests, génération de fichiers, sortie CLI) :
1. Collectez les clés dans une slice et triez-les (en Go 1.23+, directement via `slices.Sorted(maps.Keys(m))`).
2. Itérez sur cette slice triée pour lire `m[k]`.

### 2.5. Représenter un ensemble (*set*) en Go

Go n'a pas de type `set` natif. On utilise `map[T]struct{}` car le type `struct{}` occupe **0 octet** (`unsafe.Sizeof(struct{}{}) == 0`), contrairement à `map[T]bool` (1 octet par valeur) :

```go
seen := make(map[string]struct{})
seen["alice"] = struct{}{}
if _, exists := seen["alice"]; exists {
	// présent
}
```

### 2.6. Non-adressabilité des valeurs de map

Il est **interdit de prendre l'adresse d'un élément de map** (`&m[k]` ne compile pas). En effet, lors d'un agrandissement (*rehash*) de la table de hachage, les valeurs sont déplacées vers un nouvel emplacement mémoire, ce qui invaliderait tout pointeur direct. Par conséquent, si `m` est de type `map[string]User`, `m["id"].Age = 30` ne compile pas : il faut soit lire-modifier-réécrire (`u := m["id"]; u.Age = 30; m["id"] = u`), soit stocker des pointeurs (`map[string]*User`).

---

## 3. Pratique / Code

Les exercices exécutables et testés pour ce point se trouvent dans [`exercises/`](./exercises/) :
- [`exercises/mapsbasics.go`](./exercises/mapsbasics.go) : comptage de fréquences, consultation avec idiome *comma ok*, regroupement par clé, déduplication avec ensemble `map[T]struct{}` et export trié déterministe via `slices.Sorted(maps.Keys(m))`.
- [`exercises/mapsbasics_test.go`](./exercises/mapsbasics_test.go) : tests unitaires (table-driven) vérifiant la distinction clé absente vs valeur zéro, le comptage, la déduplication préservant l'ordre et le déterminisme du tri des clés.

Extrait clé :

```go
// LookupScore distingue une clé absente d'un score légitime égal à 0.
func LookupScore(scores map[string]int, player string) (int, bool) {
	score, ok := scores[player]
	return score, ok
}

// SortedEntries retourne les paires (clé, valeur) triées par ordre lexicographique des clés.
func SortedEntries(m map[string]int) []Entry {
	keys := slices.Sorted(maps.Keys(m))
	out := make([]Entry, 0, len(keys))
	for _, k := range keys {
		out = append(out, Entry{Key: k, Value: m[k]})
	}
	return out
}
```

Exécution des tests :

```bash
cd exercises
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Supposer un ordre d'insertion ou alphabétique lors de `for range m`** : un test peut passer 3 fois par hasard puis échouer en CI. Triez toujours les clés si l'ordre compte.
- **Confondre valeur zéro et absence** : `if m[k] == 0` ne permet pas de savoir si `k` est absente ou associée à `0`. Utilisez `v, ok := m[k]`.
- **Omettre la pré-allocation `make(map[K]V, n)` dans les boucles chaudes** : chaque agrandissement réalloue et re-hache toutes les clés existantes. Si vous connaissez le volume approximatif (ex. `len(rows)`), passez-le à `make`.
- **`map[K]V` vs `map[K]*V`** : stocker des valeurs directement évite une indirection et allège le GC si `V` est petit et sans pointeurs ; stocker des pointeurs `*V` permet la mutation en place des champs sans réécriture complète, au prix d'allocations sur le tas.

---

## 5. Vérification

1. Pourquoi `&m["k"]` est-il interdit par le compilateur Go ?
2. Quelle différence existe-t-il entre `var m map[string]int` et `m := make(map[string]int)` lorsqu'on exécute `len(m)`, `v := m["a"]`, `delete(m, "a")` et `m["a"] = 1` ?
3. **Mini-exercice** : dans [`exercises/mapsbasics.go`](./exercises/mapsbasics.go), écrivez une fonction `Invert(m map[string]int) map[int][]string` qui regroupe les clés ayant la même valeur (en triant chaque slice de clés obtenue) et ajoutez son test unitaire.

---

## 6. À retenir

- `map[K]V` est une table de hachage native en $O(1)$ amorti ; passez une indication de capacité à `make(map[K]V, n)` lorsque la taille est estimable.
- Utilisez l'idiome *comma ok* (`v, ok := m[k]`) pour distinguer une clé absente d'une clé associée à la valeur zéro.
- L'ordre d'itération de `for range` sur une map est volontairement aléatoire : utilisez `slices.Sorted(maps.Keys(m))` pour un parcours déterministe.
- Les éléments d'une map ne sont pas adressables ; un ensemble idiomatique s'écrit `map[T]struct{}`.

### Références fiables

- *The Go Blog* — [Go maps in action](https://go.dev/blog/maps)
- *The Go Blog* — [Faster Go maps with Swiss Tables (Go 1.24)](https://go.dev/blog/swisstable)
- *The Go Programming Language Specification* — [Map types](https://go.dev/ref/spec#Map_types)

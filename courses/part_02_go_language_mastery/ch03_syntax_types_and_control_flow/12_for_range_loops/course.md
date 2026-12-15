# 3.12. Boucle `for range` sur séquences, chaînes, maps et entiers (Go 1.22+)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3B — Contrôler le déroulement d'un programme)
- **Point du sommaire** : `3.12` (`sources/table_of_contents.md`)

---

## 1. Intuition

La clause `range` de `for` fournit une syntaxe unifiée et sûre pour parcourir les collections et séquences de Go sans gérer manuellement les bornes d'indices : tableaux, slices, chaînes UTF-8, maps, channels, entiers (depuis Go 1.22) et fonctions itérateurs (depuis Go 1.23).

Comprendre exactement **ce que `range` produit** (indices, valeurs **par copie**, runes décodées, ordre aléatoire des maps) est indispensable pour éviter les mutations sans effet et les bugs d'ordre non déterministe.

---

## 2. Explication structurée

### 2.1. Ce que retourne `for range` selon le type

| Expression après `range` | 1re valeur (`k` / `i`) | 2e valeur (`v`) | Comportement particulier |
| :--- | :--- | :--- | :--- |
| **Tableau `[N]T` ou slice `[]T`** | Indice (`int`, de `0` à `len-1`) | **Copie** de l'élément (`T`) | L'expression est évaluée une seule fois avant la boucle |
| **Chaîne `string`** | Offset en **octets** (`int`) | Point de code Unicode (`rune`) | Décode l'UTF-8 ; octet invalide → `utf8.RuneError` |
| **Map `map[K]V`** | Clé (`K`) | **Copie** de la valeur (`V`) | **Ordre d'itération volontairement aléatoire** à chaque exécution |
| **Channel `chan T`** | Valeur reçue (`T`) | *(aucune 2e valeur)* | Bloque jusqu'à réception ; s'arrête quand le channel est fermé |
| **Entier `n` (Go 1.22+)** | `0`, `1`, ..., `n-1` (type de `n`) | *(aucune 2e valeur)* | Si `n <= 0`, 0 itération |
| **Itérateur `func(func(...) bool)` (Go 1.23+)** | 0, 1 ou 2 valeurs selon la signature | Optionnelle | Base du package standard `iter` (`slices.All`, `maps.Keys`, etc.) |

### 2.2. Formes abrégées de `for range`

- **Indice et valeur** : `for i, v := range items { ... }`
- **Valeur uniquement** (ignorer l'indice avec `_`) : `for _, v := range items { ... }`
- **Indice / clé uniquement** (omettre la 2e variable) : `for i := range items { ... }`
- **Itérations sans variable** : `for range 5 { ... }` (Go 1.22+, très lisible pour répéter une action $N$ fois)

### 2.3. La valeur `v` est toujours une **copie**

Dans `for i, v := range slice`, `v` reçoit une **copie** de `slice[i]`. Modifier `v` ne modifie **pas** le slice d'origine :

```go
nums := []int{1, 2, 3}

// NE MODIFIE PAS nums (v est une copie locale) :
for _, v := range nums {
	v *= 2
}

// MODIFIE nums en place via l'indice :
for i := range nums {
	nums[i] *= 2
}
```

### 2.4. Évaluation unique de l'expression `range`

L'expression après `range` est évaluée **une seule fois avant le début de la boucle** :
- Si vous ajoutez des éléments à un slice (`append`) pendant `for _, v := range s`, la boucle ne parcourra que les éléments initialement présents dans l'en-tête du slice au démarrage de la boucle (elle termine donc proprement).
- Si vous itérez sur un **tableau** (`[1000]int`) par valeur (`for _, v := range arr`), Go copie tout le tableau avant d'itérer ; itérer sur `&arr` ou `arr[:]` évite cette copie si seule la lecture est nécessaire.

### 2.5. Ordre d'itération aléatoire sur les `map`

Le runtime Go randomise intentionnellement le point de départ d'un `for k, v := range m` sur une map afin d'empêcher les programmes de dépendre d'un ordre de hachage interne.

Si vous avez besoin d'une sortie déterministe (affichage, sérialisation, tests), triez d'abord les clés (avec `slices.Sorted(maps.Keys(m))` en Go 1.23+ ou `slices.Sort` sur un slice de clés).

### 2.6. `range` sur un entier (Go 1.22+)

Introduit en Go 1.22 :

```go
// Affiche 0, 1, 2, 3, 4
for i := range 5 {
	fmt.Println(i)
}

// Répète 3 fois sans variable de compteur
for range 3 {
	fmt.Println("ping")
}
```

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) (`rangeutil.go`, `rangeutil_test.go`, `go.mod`).

Extrait illustrant les principales formes de `for range` :

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	// 1. Mutation en place d'un slice via l'indice.
	scores := []int{10, 20, 30}
	for i := range scores {
		scores[i] += 5
	}
	fmt.Println("scores:", scores)

	// 2. Parcours déterministe d'une map en triant ses clés (Go 1.23+).
	counts := map[string]int{"go": 3, "rust": 2, "c": 5}
	for _, k := range slices.Sorted(maps.Keys(counts)) {
		fmt.Printf("%s -> %d\n", k, counts[k])
	}

	// 3. Range sur entier (Go 1.22+).
	sum := 0
	for i := range 5 { // 0 + 1 + 2 + 3 + 4 = 10
		sum += i
	}
	fmt.Println("somme 0..4:", sum)
}
```

Exécution des tests du module d'exercice :

```bash
cd courses/part_02_go_language_mastery/ch03_syntax_types_and_control_flow/12_for_range_loops/exercises
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Tenter de modifier les éléments d'un slice via `v` (`for _, v := range items`)** : `v` est une copie. Modifiez toujours via `items[i]` (ou utilisez un slice de pointeurs `[]*Item` si pertinent).
- **Copier des structs volumineuses à chaque itération** : `for _, big := range bigStructs` copie la struct entière à chaque tour. Utilisez `for i := range bigStructs { item := &bigStructs[i]; ... }` pour éviter les copies coûteuses.
- **Compter sur l'ordre d'itération d'une `map`** : produit des tests instables (*flaky*) et des sorties non reproductibles. Triez explicitement les clés lorsque l'ordre compte.
- **Prendre `&v` dans un code ciblant Go < 1.22** : depuis Go 1.22 (`go 1.22`+ dans `go.mod`), `v` a une adresse distincte par itération, ce qui corrige le bug historique ; mais dans des bases de code anciennes (`go 1.21` ou inférieur dans `go.mod`), `&v` pointait toujours vers la même adresse mémoire. Vérifiez toujours la directive `go` dans `go.mod`.

---

## 5. Vérification

1. Pourquoi la boucle `for _, n := range nums { n++ }` laisse-t-elle le slice `nums` inchangé ?
2. Quels sont les deux types retournés par `for a, b := range "été"` ?
3. Combien d'itérations effectue `for i := range -3` en Go 1.22+ ?
4. **Mini-exercice** : exécutez `go test -v -race ./...` dans [`exercises/`](./exercises/), puis ajoutez dans `rangeutil.go` une fonction `SumRange(n int) int` utilisant `for i := range n` qui retourne la somme des entiers de `0` à `n-1` (et `0` si `n <= 0`), accompagnée d'un test table-driven dans `rangeutil_test.go`.

---

## 6. À retenir

- `for range` unifie le parcours des slices, tableaux, chaînes UTF-8, maps, channels, entiers (Go 1.22+) et itérateurs (Go 1.23+).
- La deuxième variable (`v`) est **toujours une copie** : pour modifier un slice en place ou éviter de copier de grosses structs, passez par l'indice `for i := range s`.
- Sur une `string`, `for range` décode des **runes UTF-8** et l'indice est un **offset en octets**.
- Sur une `map`, l'ordre d'itération est **aléatoire** : triez les clés si vous voulez un ordre déterministe.
- Depuis Go 1.22, `for i := range n` itère de `0` à `n-1` et chaque itération possède sa propre instance de variable de boucle.

---

### Références fiables

- *The Go Programming Language Specification — For statements with `range` clause* — `go.dev/ref/spec#For_range`
- *The Go Blog — Go 1.22 Release Notes (Range over integers & loopvar)* — `go.dev/doc/go1.22`
- *The Go Blog — Range Over Function Types* (Go 1.23) — `go.dev/blog/range-functions`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 4 (Erreurs #30 à #34 sur `range`)

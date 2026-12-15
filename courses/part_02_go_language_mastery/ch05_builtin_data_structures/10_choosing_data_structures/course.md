# 5.10. Choisir la bonne structure de données selon le problème

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.10` (`sources/table_of_contents.md`)

---

## 1. Intuition

Go offre volontairement un nombre restreint de structures de données intégrées — **tableau (`[N]T`)**, **slice (`[]T`)**, **map (`map[K]V`)** et **struct (`struct`)** — parce que ces quatre briques suffisent à modéliser efficacement la grande majorité des besoins d'ingénierie backend, CLI et système.

Choisir la bonne structure ne dépend pas seulement de la complexité asymptotique ($O(1)$ vs $O(n)$), mais aussi de la **localité de cache CPU**, du **nombre d'allocations sur le tas**, de la **pression sur le garbage collector**, du **besoin d'ordre** et de la **sécurité de typage**.

---

## 2. Explication structurée

### 2.1. Tableau comparatif des structures intégrées

| Critère | Tableau `[N]T` | Slice `[]T` | Map `map[K]V` | Struct `struct{...}` |
| :--- | :--- | :--- | :--- | :--- |
| **Taille** | Fixe (compilation) | Dynamique (exécution) | Dynamique (exécution) | Fixe (schéma compilé) |
| **Disposition mémoire** | Contiguë (inline) | En-tête 24 o + *backing array* contigu | Table de hachage (*Swiss Tables* Go 1.24+) | Contiguë (avec alignement/*padding*) |
| **Accès** | Par indice $O(1)$ | Par indice $O(1)$ | Par clé $O(1)$ amorti | Par champ (décalage constant à la compilation) |
| **Recherche par valeur** | $O(n)$ ($O(\log n)$ si trié) | $O(n)$ ($O(\log n)$ si trié) | $O(1)$ amorti par clé | N/A |
| **Ordre conservé** | Oui | Oui | **Non** (itération aléatoire) | N/A (champs nommés) |
| **Comparabilité (`==`)** | Oui (si `T` comparable) | Non (uniquement `== nil`) | Non (uniquement `== nil`) | Oui (si tous les champs comparables) |
| **Sémantique de passage** | Valeur (copie totale) | En-tête copié, *backing array* partagé | Pointeur d'en-tête copié, table partagée | Valeur (copie des champs) |

### 2.2. Matrice de décision concrète

1. **Schéma fixe de champs hétérogènes** (ex. requête, entité métier, configuration) → **`struct`** (jamais `map[string]any` sauf schéma réellement inconnu à la compilation comme du JSON arbitraire). Une struct offre la vérification de types à la compilation, une empreinte mémoire compacte et un accès par décalage constant sans hachage.
2. **Séquence ordonnée de longueur dynamique** → **`[]T`** (slice). Pré-allouez avec `make([]T, 0, n)` quand la taille cible est estimable.
3. **Séquence de taille fixe et invariante** (empreinte `[32]byte`, IP `[16]byte`, petit tampon sur la pile) → **`[N]T`** (tableau).
4. **Recherche fréquente par clé, déduplication ou test d'appartenance sur volume moyen/grand** → **`map[K]V`** ou **`map[K]struct{}`** (ensemble).
5. **Petite collection (typiquement < 10–20 éléments) parcourue rarement ou de taille fixe** → une **slice `[]T`** (voire un tableau) bat souvent une `map` en temps réel grâce à l'absence de hachage et à la localité du cache L1 CPU.
6. **Besoin simultané d'ordre déterministe ET de recherche $O(1)$** → **combinaison** : soit une `[]T` triée + `slices.BinarySearch` (si les écritures sont rares et les lectures fréquentes, zéro surcoût mémoire de table de hachage), soit une `struct` combinant une `[]K` pour l'ordre et une `map[K]V` pour l'indexation $O(1)$.

### 2.3. Valeurs (`[]T` / `map[K]V`) vs Pointeurs (`[]*T` / `map[K]*V`)

Ce choix a un impact direct sur le GC et le cache CPU :
- **`[]User` (slice de valeurs)** : tous les `User` sont stockés **contigus en mémoire** ; un parcours `for i := range users` exploite le *prefetching* CPU et ne crée **aucune** allocation individuelle par élément. Si `User` ne contient aucun pointeur, le GC n'a même pas besoin de scanner le *backing array*.
- **`[]*User` (slice de pointeurs)** : chaque `User` est alloué séparément sur le tas (fragmentation, sauts mémoire *pointer chasing* lors du parcours, plus de travail pour le GC). Justifié uniquement si les objets doivent être **partagés par identité/référence**, si la struct est très volumineuse et fréquemment déplacée/triée, ou si l'on doit distinguer l'absence (`nil`).

### 2.4. Structures absentes du langage (bibliothèque standard ou implémentation simple)

- **Pile (*stack* LIFO)** : une simple slice `[]T` (`append` pour push, `s[len(s)-1]` puis `s = s[:len(s)-1]` avec remise à zéro si pointeurs).
- **File (*queue* FIFO)** : slice avec anneau circulaire (*ring buffer*) ou `container/list` ; attention, `q = q[1:]` répété sans recyclage finit par déplacer le pointeur `Data` et forcer des réallocations (ou retenir la mémoire du début du *backing array*).
- **File de priorité (*priority queue*)** : package standard `container/heap`.
- **Ensemble (*set*)** : `map[T]struct{}`.

---

## 3. Pratique / Code

Exemple comparant deux modélisations pour un index d'utilisateurs qui doit à la fois conserver l'ordre d'insertion et permettre une recherche en $O(1)$ par identifiant :

```go
package main

import (
	"fmt"
	"slices"
)

type User struct {
	ID   string
	Name string
}

// OrderedUserIndex combine une slice de valeurs (ordre + localité mémoire)
// et une map d'indices (recherche O(1) par ID).
type OrderedUserIndex struct {
	items []User
	index map[string]int // ID -> position dans items
}

func NewOrderedUserIndex(capacity int) *OrderedUserIndex {
	return &OrderedUserIndex{
		items: make([]User, 0, capacity),
		index: make(map[string]int, capacity),
	}
}

func (idx *OrderedUserIndex) Upsert(u User) {
	if pos, ok := idx.index[u.ID]; ok {
		idx.items[pos] = u
		return
	}
	idx.index[u.ID] = len(idx.items)
	idx.items = append(idx.items, u)
}

func (idx *OrderedUserIndex) Get(id string) (User, bool) {
	pos, ok := idx.index[id]
	if !ok {
		return User{}, false
	}
	return idx.items[pos], true
}

func (idx *OrderedUserIndex) All() []User {
	return slices.Clone(idx.items)
}

func main() {
	store := NewOrderedUserIndex(4)
	store.Upsert(User{ID: "u2", Name: "Bruno"})
	store.Upsert(User{ID: "u1", Name: "Alice"})
	store.Upsert(User{ID: "u2", Name: "Bruno Modifié"})

	if u, ok := store.Get("u1"); ok {
		fmt.Println("Lookup O(1) :", u)
	}
	fmt.Println("Ordre préservé :", store.All())
}
```

---

## 4. Pièges courants et compromis

- **Utiliser `map[string]any` à la place d'une `struct`** : perte de la vérification statique à la compilation, multiplication des *type assertions* sujettes aux bugs à l'exécution, surcoût mémoire et CPU (hachage + boxing d'interfaces). Réservez `map[string]any` aux schémas réellement dynamiques.
- **Sur-utiliser les pointeurs `[]*T` par réflexe venu de Java/Python** : en Go, une slice de petites/moyennes structs par valeur (`[]T`) est souvent nettement plus rapide et moins gourmande en RAM et en cycles GC.
- **Optimiser prématurément sans mesurer** : la théorie ($O(1)$ vs $O(n)$, alignement de struct, *stack* vs *heap*) guide le premier choix, mais seul un benchmark (`go test -bench . -benchmem`) valide un gain réel sur vos tailles de données.

---

## 5. Vérification

1. Vous devez stocker 8 codes de statut HTTP autorisés et vérifier à chaque requête si un code en fait partie. Entre une slice/tableau de 8 `int` et une `map[int]struct{}`, quels sont les compromis en mémoire, cache CPU et simplicité ?
2. Vous manipulez 500 000 enregistrements `type Point struct { X, Y float64 }`. Pourquoi `[]Point` est-il fortement préférable à `[]*Point` ?
3. **Mini-exercice** : pour chacun des 4 scénarios suivants, indiquez la structure Go la plus adaptée et justifiez en une phrase :
   - a) Stocker une empreinte SHA-256 retournée par une fonction de hachage.
   - b) Compter le nombre de requêtes par adresse IP sur une fenêtre d'une minute.
   - c) Représenter la configuration d'un serveur HTTP (`Addr`, `ReadTimeout`, `MaxBodyBytes`).
   - d) Maintenir une liste ordonnée de 50 000 identifiants triés consultés 100 000 fois par seconde sans écriture.

---

## 6. À retenir

- Utilisez **`struct`** pour tout schéma de champs connu à la compilation, **`[]T`** pour les séquences ordonnées, **`[N]T`** pour les tailles fixes invariantes et **`map[K]V`** pour les recherches/ensembles en $O(1)$ amorti.
- Préférez les collections de valeurs (`[]T`) aux collections de pointeurs (`[]*T`) tant que le partage par identité ou la mutabilité partagée n'est pas nécessaire.
- Combinez `[]T` et `map[K]int` lorsque vous avez besoin à la fois d'ordre et d'accès $O(1)$, ou utilisez une slice triée + `slices.BinarySearch` pour les données majoritairement en lecture.
- Mesurez toujours avec `go test -bench -benchmem` avant d'introduire une structure complexe.

### Références fiables

- *Effective Go* — [Data](https://go.dev/doc/effective_go#data)
- *Learning Go* (Jon Bodner), Chapitre 3 — *Composite Types*
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi), Chapitre 3 — *Data types*

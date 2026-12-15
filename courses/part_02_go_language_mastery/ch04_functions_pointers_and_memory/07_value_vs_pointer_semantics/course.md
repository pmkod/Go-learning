# 4.7. Passage par valeur vs passage par pointeur : sémantique et coût

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

Une règle unique régit tous les appels de fonction en Go : **tout est passé par valeur** (*pass by value*). Lorsqu'on appelle `f(x)`, le compilateur copie la valeur de `x` dans le paramètre de `f`. Lorsque l'on appelle `f(&x)`, Go passe toujours par valeur — la valeur copiée est simplement l'adresse mémoire de `x` (8 octets sur une architecture 64 bits).

Choisir entre `func f(v T)` (**sémantique de valeur**) et `func f(p *T)` (**sémantique de pointeur**) est une décision fondamentale d'ingénierie Go. Elle ne concerne pas uniquement la performance : elle définit avant tout **qui possède la donnée**, **si elle peut être mutée**, et **où elle sera allouée en mémoire** (pile vs tas).

---

## 2. Explication structurée

### 2.1. Sémantique de valeur vs sémantique de pointeur

| Critère | Passage par valeur (`T`) | Passage par pointeur (`*T`) |
| :--- | :--- | :--- |
| **Mutation visible par l'appelant** | Non (travaille sur une copie isolée) | Oui (modifie directement l'emplacement mémoire de l'appelant) |
| **Partage d'état** | Aucun partage ; sûr par nature en concurrence (pour les types sans pointeurs internes) | État partagé ; nécessite synchronisation si accédé depuis plusieurs goroutines |
| **Possibilité de `nil`** | Non (toujours une valeur valide de type `T`) | Oui (`nil` possible, garde nécessaire) |
| **Coût de l'appel** | Copie de `unsafe.Sizeof(T)` octets (souvent dans les registres ou sur la pile) | Copie de 8 octets (taille d'un pointeur sur 64 bits), mais potentielle allocation sur le tas + pression GC |
| **Localité cache CPU** | Données contiguës sur la pile (excellente localité) | Indirection mémoire (risque de *cache miss* L1/L2) |

### 2.2. Attention aux types « descripteurs » de Go (`slice`, `map`, `chan`, `string`, `func`)

En Go, certains types sont déjà de petits **en-têtes** (*headers*) contenant un pointeur interne vers leurs données :

| Type | Taille sur 64 bits | Contenu copié lors d'un passage par valeur | Passer un pointeur `*T` ? |
| :--- | :--- | :--- | :--- |
| `string` | 16 octets | Pointeur vers octets immuables + longueur `len` | Quasi jamais (`*string` uniquement pour optionnalité) |
| `[]T` (slice) | 24 octets | Pointeur vers *backing array* + `len` + `cap` | Rarement : uniquement si la fonction doit modifier l'en-tête (`append` visible par l'appelant) |
| `map[K]V` | 8 octets | Pointeur vers la structure interne `hmap` | Quasi jamais (muter les clés/valeurs fonctionne déjà par valeur) |
| `chan T` | 8 octets | Pointeur vers la structure interne `hchan` | Jamais |
| `func(...)` | 8 octets | Pointeur vers le descripteur de fonction/closure | Jamais |

Conséquence directe : passer une `slice` de 1 million d'éléments **par valeur** ne copie que **24 octets** (pas les 1 million d'éléments !). De même, passer une `map` par valeur ne copie qu'un pointeur de 8 octets.

### 2.3. Quand choisir une sémantique de valeur vs pointeur ?

Critères idiomatiques (alignés sur *Effective Go*, *Go Code Review Comments* et *100 Go Mistakes*) :

**Préférez la valeur (`T`) lorsque :**
1. La fonction ne doit pas muter l'argument (immutabilité logique, absence d'effets de bord).
2. Le type est un scalaire (`int`, `float64`, `bool`), une `string`, une `slice`, une `map`, un `chan`, ou une petite struct de données (ex. `time.Time`, coordonnées `Point{X, Y float64}`).
3. Vous voulez éviter que la variable ne s'échappe sur le tas (voir point `4.8`).

**Utilisez un pointeur (`*T`) lorsque :**
1. **Mutation explicite** : la fonction doit modifier l'état de l'argument (ex. `json.Unmarshal(data, &target)`).
2. **Identité / non-copiabilité** : la struct contient un champ qui ne doit **jamais** être copié, comme `sync.Mutex`, `sync.WaitGroup`, `atomic.Int64` ou `bytes.Buffer` (`go vet` signale toute copie de verrou).
3. **Très grosse struct** : copier une struct de plusieurs kilo-octets (ex. un tableau fixe `[4096]byte`) dans une boucle chaude devient plus coûteux qu'une indirection — **à confirmer par benchmark**.
4. **Distinction `nil` vs valeur zéro** : l'absence de valeur porte une signification métier distincte de la valeur zéro.

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"unsafe"
)

type Point struct {
	X, Y float64
}

// translateValue reçoit une copie de Point et retourne un nouveau Point.
// Aucun effet de bord sur l'appelant.
func translateValue(p Point, dx, dy float64) Point {
	p.X += dx
	p.Y += dy
	return p
}

// translatePointer modifie directement le Point de l'appelant.
func translatePointer(p *Point, dx, dy float64) {
	if p == nil {
		return
	}
	p.X += dx
	p.Y += dy
}

// mutateSliceElement modifie le tableau sous-jacent d'une slice passée par valeur,
// car l'en-tête copié (24 octets) pointe vers le même tableau.
func mutateSliceElement(s []int) {
	if len(s) > 0 {
		s[0] = 999
	}
}

// appendWithoutPointer modifie uniquement la copie locale de l'en-tête (len/ptr) :
// l'appelant ne verra pas le nouvel élément.
func appendWithoutPointer(s []int, v int) {
	s = append(s, v)
	_ = s
}

func main() {
	p1 := Point{X: 1, Y: 2}
	p2 := translateValue(p1, 10, 20)
	fmt.Printf("valeur   -> p1=%+v (inchangé), p2=%+v\n", p1, p2)

	translatePointer(&p1, 10, 20)
	fmt.Printf("pointeur -> p1=%+v (modifié)\n", p1)

	nums := []int{1, 2, 3}
	mutateSliceElement(nums)
	appendWithoutPointer(nums, 4)
	fmt.Printf("slice    -> nums=%v (len=%d, taille en-tête=%d octets)\n",
		nums, len(nums), unsafe.Sizeof(nums))
}
```

Sortie attendue (sur architecture 64 bits) :

```text
valeur   -> p1={X:1 Y:2} (inchangé), p2={X:11 Y:22}
pointeur -> p1={X:11 Y:22} (modifié)
slice    -> nums=[999 2 3] (len=3, taille en-tête=24 octets)
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Croire que « passer un pointeur est toujours plus rapide »** : c'est un mythe fréquent chez les développeurs venant de C/C++. En Go, passer un pointeur peut forcer le compilateur à allouer la variable sur le tas (*heap*) au lieu de la pile (*stack*), ce qui ajoute un coût d'allocation, une indirection cache CPU et du travail supplémentaire pour le garbage collector. Copier une petite struct (par exemple 32 ou 64 octets) sur la pile est souvent **plus rapide** qu'une allocation sur le tas.
2. **Copier une struct contenant un `sync.Mutex`** : passer une telle struct par valeur copie l'état interne du verrou ; la fonction verrouille alors une copie indépendante, cassant totalement l'exclusion mutuelle. Toujours passer un pointeur (`*MyService`) et vérifier avec `go vet ./...` (`copylocks`).
3. **Passer `*[]T` ou `*map[K]V` inutilement** : une `map` est déjà un pointeur interne ; un `*map[K]V` n'est nécessaire que si la fonction doit réaffecter la variable `map` elle-même (ex. remplacer une map `nil` par `make(...)`). Pour une slice, préférez retourner la nouvelle slice (`func appendItem(s []int, v int) []int`) comme le fait la fonction intégrée `append`, plutôt que de prendre `*[]int`.
4. **Mélanger sans cohérence valeur et pointeur sur un même type métier** : sur une entité métier (ex. `Order`, `User`), choisir une sémantique cohérente facilite la lecture et évite les bugs de mutation inattendue (nous retrouverons cette règle avec les *receivers* de méthodes au Chapitre 6).

### Compromis d'ingénierie

- **Sémantique d'abord, performance mesurée ensuite** : choisissez d'abord entre valeur et pointeur selon la sémantique voulue (copie indépendante vs mutation/partage/non-copiabilité). N'introduisez un pointeur pour des raisons de performance qu'après avoir mesuré avec `go test -bench -benchmem` et vérifié l'analyse d'échappement (`-gcflags="-m"`).

---

## 5. Vérification

1. **Question 1** : Si l'on passe une `slice` de 100 000 `int64` par valeur à une fonction `func sum(s []int64) int64`, combien d'octets sont copiés lors de l'appel sur une machine 64 bits ?
2. **Question 2** : Pourquoi une struct contenant un champ `mu sync.Mutex` doit-elle toujours être passée par pointeur ? Quel outil Go détecte cette erreur ?
3. **Mini-exercice** : Écrivez deux fonctions qui ajoutent un élément à une slice d'entiers : l'une idiomatique `addValue(s []int, v int) []int` retournant la slice mise à jour, et l'autre `addPtr(s *[]int, v int)` modifiant la slice via pointeur. Testez les deux dans `main` et comparez leur ergonomie côté appelant.

---

## 6. À retenir

- En Go, **tout** est passé par valeur ; passer un pointeur `*T` copie simplement une adresse de 8 octets (64 bits).
- `slice`, `map`, `chan`, `string` et `func` sont déjà des descripteurs légers contenant un pointeur interne : on les passe par valeur dans la grande majorité des cas.
- Choisissez d'abord selon la **sémantique** : valeur pour l'isolation et l'immutabilité, pointeur pour la mutation, le partage d'état ou les types non copiables (`sync.Mutex`).
- Un pointeur n'est pas automatiquement plus rapide qu'une copie de petite struct sur la pile : il peut déclencher un échappement sur le tas et accroître la pression sur le garbage collector.

### Références fiables

- *Effective Go* — [Pointers vs. Values](https://go.dev/doc/effective_go#pointers_vs_values)
- *Go Wiki / Code Review Comments* — [Pass Values](https://go.dev/wiki/CodeReviewComments#pass-values)
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Mistake #95 (*Not understanding stack vs. heap*)

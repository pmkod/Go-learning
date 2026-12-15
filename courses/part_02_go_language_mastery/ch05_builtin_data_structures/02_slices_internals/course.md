# 5.2. Slices : anatomie interne (pointeur, `len`, `cap`) et *backing array*

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Les tableaux Go ayant une taille figée à la compilation, ils ne permettent pas de manipuler des séquences dont le nombre d'éléments dépend des données d'entrée (lignes d'un fichier, résultats SQL, requêtes HTTP). Les **slices** (`[]T`) résolvent ce problème en fournissant une vue dynamique, redimensionnable et légère sur un tableau sous-jacent appelé ***backing array***.

Comprendre la représentation mémoire exacte d'une slice — un descripteur de 3 mots machine — est indispensable en Go : presque tous les comportements de `append`, du passage en fonction et des pièges de partage mémoire découlent directement de cette structure interne.

---

## 2. Explication structurée

### 2.1. Représentation interne : le *slice header*

Au niveau du runtime Go (défini dans `runtime/slice.go` sous la forme d'une structure interne `slice`), une valeur de type `[]T` est un **en-tête (*slice header*) composé de 3 champs** :

```go
// Représentation conceptuelle du runtime (sur architecture 64 bits : 24 octets)
type sliceHeader struct {
    Data unsafe.Pointer // Pointeur vers le premier élément accessible dans le backing array (8 octets)
    Len  int            // Nombre d'éléments actuellement dans la slice (8 octets)
    Cap  int            // Capacité : nombre d'éléments entre Data et la fin du backing array (8 octets)
}
```

Schéma mémoire d'une slice `s := make([]int, 3, 5)` :

```text
Slice header s (24 octets sur la pile)       Backing array [5]int (40 octets)
+----------+-----+-----+                     +----+----+----+----+----+
| Data ----+-----+-----+-------------------->| 10 | 20 | 30 |  0 |  0 |
| Len = 3  |     |     |                     +----+----+----+----+----+
| Cap = 5  |     |     |                       0    1    2    3    4
+----------+-----+-----+                     |<--- len=3 --->|
                                             |<------- cap=5 ------->|
```

Invariants garantis par le langage :
- `0 <= len(s) <= cap(s)` toujours.
- Les indices valides pour `s[i]` sont `0 <= i < len(s)`. Accéder à un indice `>= len(s)` (même `< cap(s)`) provoque un `panic` à l'exécution.
- `len(s)` et `cap(s)` s'exécutent en temps constant $O(1)$ (simple lecture d'un champ de l'en-tête).

### 2.2. Passage par valeur d'un *slice header*

En Go, **tout** est passé par valeur, y compris les slices. Lorsqu'on passe `s` à une fonction `f(x []int)` :
- Les **24 octets** du *slice header* (`Data`, `Len`, `Cap`) sont copiés dans le paramètre `x` (quelle que soit la taille du *backing array* : 10 éléments ou 10 millions).
- `x.Data` et `s.Data` pointent initialement vers le **même *backing array***.

Conséquences précises :
1. **Modifier un élément** (`x[0] = 42`) modifie le *backing array* partagé : la modification est visible depuis `s[0]`.
2. **Modifier l'en-tête** (`x = append(x, 99)` ou `x = x[:1]`) ne modifie que la copie locale `x.Len`, `x.Cap` et éventuellement `x.Data`. L'appelant `s` conserve son ancien `Len`, son ancien `Cap` et son ancien `Data`. C'est pourquoi une fonction qui ajoute ou retire des éléments doit **retourner la nouvelle slice** (`func add(s []int, v int) []int`).

### 2.3. Plusieurs slices sur un même *backing array*

Un *backing array* peut être référencé simultanément par plusieurs slices dont les pointeurs `Data` démarrent à des décalages (*offsets*) différents :

```text
Backing array : [ 10 | 20 | 30 | 40 | 50 ]
                   0    1    2    3    4

s1 := base[0:3]  -> Data=&base[0], Len=3, Cap=5
s2 := base[2:4]  -> Data=&base[2], Len=2, Cap=3
```

Pour `s2`, la capacité vaut `3` (indices `2, 3, 4` du *backing array*) : une slice ne peut jamais accéder aux éléments situés **avant** son pointeur `Data`, mais elle peut être étendue vers la droite jusqu'à `Cap`.

### 2.4. Valeur zéro et comparabilité

- La valeur zéro d'une slice est `nil` : `Data = nil`, `Len = 0`, `Cap = 0`. Aucun *backing array* n'est alloué.
- `len(nilSlice)` vaut `0`, `cap(nilSlice)` vaut `0`, et `append(nilSlice, x)` fonctionne directement sans initialisation préalable.
- **Une slice n'est pas comparable avec `==`**, sauf avec `nil` (`s == nil`, `s != nil`). Pour comparer le contenu de deux slices, utilisez `slices.Equal` (standard depuis Go 1.21) ou `bytes.Equal` pour `[]byte`.

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"unsafe"
)

func modifyElement(s []int) {
	// Modifie le backing array partagé -> visible par l'appelant.
	s[0] = 99
}

func appendLocal(s []int) {
	// Modifie uniquement la copie locale du slice header (Len et éventuellement Data).
	s = append(s, 40)
	fmt.Printf("Dans appendLocal : s=%v len=%d cap=%d ptr=%p\n", s, len(s), cap(s), unsafe.SliceData(s))
}

func main() {
	s := make([]int, 3, 5)
	s[0], s[1], s[2] = 10, 20, 30

	fmt.Printf("Taille du header : %d octets\n", unsafe.Sizeof(s))
	fmt.Printf("Initial          : s=%v len=%d cap=%d ptr=%p\n", s, len(s), cap(s), unsafe.SliceData(s))

	modifyElement(s)
	fmt.Printf("Après modifyElem : s=%v len=%d cap=%d\n", s, len(s), cap(s))

	appendLocal(s)
	// s garde len=3, même si 40 a été écrit à l'indice 3 du backing array !
	fmt.Printf("Après appendLocal: s=%v len=%d cap=%d\n", s, len(s), cap(s))

	// Vérification : en ré-étendant s jusqu'à sa capacité, l'élément 40 apparaît.
	extended := s[:4]
	fmt.Printf("Ré-étendu s[:4]  : %v\n", extended)
}
```

---

## 4. Pièges courants et compromis

- **Appeler une slice « type référence » sans nuance** : cette formulation imprécise fait croire que passer une slice permet à une fonction d'en changer la longueur chez l'appelant. En réalité, la slice est un **descripteur passé par valeur** contenant un pointeur vers le *backing array*.
- **Utiliser `reflect.SliceHeader` (obsolète)** : depuis Go 1.20+, utilisez `unsafe.SliceData(s)` et `unsafe.Slice(ptr, len)` si vous devez interagir avec du code bas niveau ou Cgo, jamais `reflect.SliceHeader`.
- **Oublier la non-comparabilité** : tenter d'utiliser une slice comme clé de `map` (`map[[]int]string`) ou dans une struct comparée avec `==` échoue à la compilation.

---

## 5. Vérification

1. Sur une architecture 64 bits, combien d'octets sont copiés sur la pile lorsqu'on passe une slice `[]int64` de 1 000 000 d'éléments à une fonction ?
2. Si `a := [5]int{1, 2, 3, 4, 5}` et `s := a[1:3]`, quelles sont les valeurs exactes de `len(s)`, `cap(s)` et `s[0]` ?
3. Pourquoi `appendLocal(s)` dans l'exemple ci-dessus a-t-il écrit `40` dans le *backing array* de `s` sans que `len(s)` ne change chez l'appelant ?

---

## 6. À retenir

- Une slice est un en-tête de 3 champs : `(Data, Len, Cap)` (24 octets sur 64 bits), pointant vers un *backing array* contigu.
- Passer une slice en paramètre copie son en-tête : la fonction peut muter les éléments existants du *backing array*, mais pas modifier `Len`/`Cap`/`Data` de la variable appelante.
- Une slice `nil` a `Data == nil`, `len == 0`, `cap == 0` et est directement utilisable avec `len`, `cap`, `for range` et `append`.
- Les slices ne sont comparables qu'à `nil` ; utilisez `slices.Equal` pour comparer leurs éléments.

### Références fiables

- *The Go Blog* — [Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- *The Go Blog* — [Arrays, slices (and strings): The mechanics of 'append'](https://go.dev/blog/slices)
- *The Go Programming Language Specification* — [Slice types](https://go.dev/ref/spec#Slice_types)

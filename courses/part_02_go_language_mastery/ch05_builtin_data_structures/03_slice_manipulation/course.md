# 5.3. Manipulation de slices (`make`, `append`, `copy`, slicing, expression à 3 indices)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Manipuler efficacement des slices en Go repose sur cinq primitives du langage : `make` pour pré-allouer avec la bonne capacité, `append` pour ajouter des éléments avec croissance amortie en $O(1)$, `copy` pour copier sans aliasing, le *slicing* `[low:high]` pour créer des sous-vues en $O(1)$, et l'expression à 3 indices `[low:high:max]` pour borner la capacité et empêcher l'écrasement involontaire du *backing array*.

Maîtriser ces cinq opérations permet d'écrire du code clair, sûr vis-à-vis du partage mémoire et économe en allocations sur le tas.

---

## 2. Explication structurée

### 2.1. Création et pré-allocation avec `make`

```go
s1 := make([]int, 5)      // len=5, cap=5, éléments initialisés à 0
s2 := make([]int, 0, 100) // len=0, cap=100, aucun élément encore présent
```

**Choix fondamental : `make([]T, n)` vs `make([]T, 0, n)`** :
- Utilisez `make([]T, n)` quand vous écrivez par **indice** (`dst[i] = transform(src[i])`) ou passez un tampon à `copy` / `io.Reader.Read`.
- Utilisez `make([]T, 0, n)` quand vous construisez la slice avec **`append`** : vous évitez les réallocations intermédiaires sans pré-remplir `n` valeurs zéro devant les éléments ajoutés.

### 2.2. Ajout avec `append` et stratégie de croissance

`append(s, elems...)` retourne toujours une slice (potentiellement avec un nouveau `Data`, `Len` et `Cap`). Il faut **toujours réaffecter** son résultat : `s = append(s, v)`.

Deux cas lors de `append(s, v)` :
1. **`len(s) < cap(s)`** : écrit `v` à l'indice `len(s)` dans le *backing array* existant et incrémente `Len`. Aucune allocation.
2. **`len(s) == cap(s)`** : le runtime alloue un nouveau *backing array* plus grand, copie les anciens éléments, ajoute les nouveaux et retourne le nouvel en-tête.

**Stratégie de croissance du runtime Go** (Go 1.18+, `runtime/slice.go`, fonction `nextslicecap`) :
- Pour les petites slices (capacité `< 256` éléments), la capacité double approximativement (`× 2`).
- Au-delà de `256` éléments, la croissance ralentit progressivement selon la formule `newcap += (newcap + 3*256) / 4`, convergeant vers un facteur de **`× 1.25`** (+25 %), puis arrondi à la classe de taille (*size class*) de l'allocateur mémoire.
- Résultat : le coût **amorti** de `append` est $O(1)$, mais pré-allouer avec `make([]T, 0, expectedLen)` quand la taille cible est connue élimine entièrement les copies et la pression sur le garbage collector.

Concaténer deux slices : `a = append(a, b...)` (l'opérateur `...` décompose `b` en arguments variadiques). Cas spécial du langage : `append([]byte, string...)` est autorisé directement.

### 2.3. Copie indépendante avec `copy`

```go
n := copy(dst, src)
```

- Copie `min(len(dst), len(src))` éléments de `src` vers `dst` et retourne ce nombre `n`.
- **Ne redimensionne jamais `dst`** : si `len(dst) == 0` (même avec `cap(dst) == 10`), `copy` copie **0 élément**.
- Gère correctement le **chevauchement mémoire** (*overlapping slices* sur un même *backing array*), comme `memmove` en C.
- Cas spécial : `copy([]byte, string)` copie les octets d'une chaîne dans une slice d'octets.

### 2.4. Slicing à 2 indices : `s[low:high]`

Pour `0 <= low <= high <= cap(s)` :
- `len(sub) = high - low`
- `cap(sub) = cap(s) - low`
- Bornes par défaut : `low = 0`, `high = len(s)` (attention : `s[:]` utilise `len(s)`, pas `cap(s)`).
- Coût : $O(1)$, **aucune copie de données**, les deux slices partagent le même *backing array*.

### 2.5. Expression de slicing à 3 indices (*full slice expression*) : `s[low:high:max]`

Pour `0 <= low <= high <= max <= cap(s)` :
- `len(sub) = high - low`
- `cap(sub) = max - low`

**Pourquoi c'est essentiel** : en fixant `max == high` (ex. `sub := s[0:2:2]`), on force `len(sub) == cap(sub)`. Dès que le consommateur appelle `append(sub, x)`, le runtime **doit** allouer un nouveau *backing array*, ce qui garantit que `s[2]` ne sera jamais écrasé par effet de bord.

### 2.6. Effacer le contenu avec `clear` (Go 1.21+)

`clear(s)` remet à leur valeur zéro tous les éléments de `s[0:len(s)]` sans changer `len(s)` ni `cap(s)`. Pour réutiliser le *backing array* tout en libérant les pointeurs contenus :

```go
clear(s)
s = s[:0]
```

---

## 3. Pratique / Code

```go
package main

import "fmt"

func main() {
	// 1. Pré-allocation optimale pour append
	squares := make([]int, 0, 5)
	for i := 1; i <= 5; i++ {
		squares = append(squares, i*i)
	}
	fmt.Println("squares :", squares, "len:", len(squares), "cap:", cap(squares))

	// 2. Copie indépendante avec copy
	clone := make([]int, len(squares))
	copied := copy(clone, squares)
	clone[0] = 999
	fmt.Printf("copied=%d, squares=%v, clone=%v\n", copied, squares, clone)

	// 3. Slicing à 2 indices vs expression à 3 indices
	base := []int{10, 20, 30, 40, 50}

	// Avec 2 indices : cap(sub2) == 5, append écrase base[2] !
	sub2 := base[:2]
	_ = append(sub2, 777)
	fmt.Println("base après append sur sub2 (2 indices) :", base) // [10 20 777 40 50]

	// Avec 3 indices : cap(sub3) == 2, append force une réallocation
	base = []int{10, 20, 30, 40, 50}
	sub3 := base[:2:2]
	sub3 = append(sub3, 888)
	fmt.Println("base après append sur sub3 (3 indices) :", base) // [10 20 30 40 50]
	fmt.Println("sub3 après append                      :", sub3) // [10 20 888]
}
```

---

## 4. Pièges courants et compromis

- **`make([]int, 5)` suivi de `append`** : produit `[0 0 0 0 0 x]` au lieu de `[x]`. Utilisez `make([]int, 0, 5)` avant des `append`.
- **`copy(dst, src)` avec `dst` de longueur 0** : `dst := make([]int, 0, len(src))` suivi de `copy(dst, src)` copie 0 élément car `copy` borne par `len(dst)`, jamais `cap(dst)`. Il faut `make([]int, len(src))`.
- **Oublier de réaffecter `append`** : `append(s, x)` seul est rejeté par le compilateur (valeur non utilisée), mais ignorer le retour dans une variable distincte (`_ = append(s, x)`) laisse `s` avec l'ancienne longueur tout en ayant éventuellement muté son *backing array*.
- **Compromis pré-allocation vs sur-allocation** : pré-allouer avec une estimation exacte ou proche (`len(input)`) réduit drastiquement le nombre d'allocations ; sur-allouer aveuglément (ex. `make([]T, 0, 1_000_000)` pour 10 éléments) gaspille de la RAM.

---

## 5. Vérification

1. Que contient `s` après l'exécution de :
   ```go
   s := make([]int, 3, 6)
   s = append(s, 10)
   ```
2. Que vaut `n` après :
   ```go
   src := []int{1, 2, 3}
   dst := make([]int, 0, 3)
   n := copy(dst, src)
   ```
3. **Mini-exercice** : écrivez une fonction `safePrefix(s []string, n int) []string` qui retourne les `n` premiers éléments de `s` (ou tout `s` si `n >= len(s)`) en utilisant l'expression à 3 indices afin qu'un `append` sur le résultat ne puisse jamais modifier `s`.

---

## 6. À retenir

- `make([]T, n)` prépare une slice pour l'indexation ou `copy` ; `make([]T, 0, n)` la pré-alloue pour `append`.
- `append` a un coût amorti $O(1)$ mais peut réallouer et copier le *backing array* : réaffectez toujours son retour.
- `copy(dst, src)` copie `min(len(dst), len(src))` éléments et supporte le chevauchement mémoire.
- L'expression à 3 indices `s[low:high:max]` borne `cap` à `max - low` pour isoler une sous-slice contre tout `append` ultérieur.

### Références fiables

- *The Go Programming Language Specification* — [Slice expressions](https://go.dev/ref/spec#Slice_expressions), [Appending to and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices)
- *The Go Blog* — [Arrays, slices (and strings): The mechanics of 'append'](https://go.dev/blog/slices)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi), Chapitre 3 — *Data types* (#20 à #26)

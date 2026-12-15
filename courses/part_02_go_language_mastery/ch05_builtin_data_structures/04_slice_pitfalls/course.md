# 5.4. Pièges des slices : partage de mémoire, réallocation, fuites mémoire et `nil` vs slice vide

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

La majorité des bugs subtils liés aux slices en production ne viennent pas d'une erreur de syntaxe, mais de quatre comportements directs de leur modèle mémoire :
1. **Partage involontaire du *backing array*** entre deux slices après un slicing ou un `append`.
2. **Désynchronisation après réallocation** : deux slices qui partageaient la même mémoire cessent brusquement de la partager dès qu'un `append` dépasse `cap`.
3. **Fuites mémoire** : une petite sous-slice ou des éléments supprimés peuvent retenir en vie un énorme *backing array* ou des pointeurs empêchant le garbage collector (GC) de libérer la mémoire.
4. **Distinction `nil` vs slice vide (`[]T{}`)** : identiques pour `len`, `cap` et `for range`, mais différentes lors de la sérialisation JSON ou avec `reflect.DeepEqual`.

---

## 2. Explication structurée

### 2.1. Piège 1 : partage de mémoire et corruption par `append`

Quand `sub := s[:2]` conserve la capacité restante de `s` (`cap(sub) == cap(s)`), un `append(sub, x)` écrit `x` à l'indice `2` du *backing array* commun, écrasant silencieusement `s[2]`.

Deux parades idiomatiques :
- **Expression à 3 indices** `sub := s[:2:2]` (ou `slices.Clip(s[:2])`) si vous voulez empêcher `append` d'écraser la suite de `s` (attention : modifier `sub[0]` modifie encore `s[0]`).
- **Copie complète** avec `slices.Clone(s[:2])` (ou `make` + `copy`) si vous voulez une isolation totale en lecture et en écriture.

### 2.2. Piège 2 : réallocation silencieuse et perte de partage

Inversement, si deux variables `a` et `b` partagent le même *backing array*, toute mutation `b[0] = 1` est visible dans `a[0]` **jusqu'au moment où** un `append` sur `b` dépasse `cap(b)`. À cet instant, le runtime alloue un nouveau *backing array* pour `b`, et les mutations suivantes sur `b` n'affectent plus `a`. Ce comportement non uniforme selon la capacité résiduelle crée des bugs intermittents difficiles à diagnostiquer.

Règle d'ingénierie : ne vous appuyez jamais sur un partage implicite de *backing array* à travers des `append`. Rendez la propriété des données explicite (retourner la slice ou cloner).

### 2.3. Piège 3 : fuites mémoire via *backing array* et pointeurs résiduels

Il existe **deux formes distinctes** de fuite mémoire avec les slices :

#### A. Rétention d'un grand *backing array* par une petite sous-slice
Supposons qu'une fonction lise un tampon de 10 MiB (`buf := make([]byte, 10<<20)`) et retourne `buf[:32]` (un en-tête de 32 octets). Tant que cette slice de 32 octets reste référencée, son pointeur `Data` maintient en vie **les 10 MiB entiers** dans le tas : le GC ne peut pas collecter le reste du tableau.

**Correction** : copier les 32 octets dans une nouvelle slice dédiée (`slices.Clone(buf[:32])` ou `copy` dans `make([]byte, 32)`).

#### B. Rétention de pointeurs hors `len` mais dans `cap`
Soit `s := make([]*Session, 1000)`. Si vous réduisez la slice avec `s = s[:2]` (ou supprimez un élément en fin de slice avec `s = s[:len(s)-1]`), les indices `2..999` du *backing array* contiennent toujours des pointeurs valides vers les 998 structs `Session`. Comme le *backing array* entier est encore vivant, le GC parcourt tous ses emplacements et **ne libère aucune des 998 structs `Session`**.

**Correction** : remettre à zéro les éléments retirés avant de rétrécir la slice :
- Pour un élément en fin : `s[len(s)-1] = nil; s = s[:len(s)-1]`
- Pour une plage : `clear(s[2:])` (Go 1.21+) avant `s = s[:2]`
- Pour une suppression au milieu : utiliser `slices.Delete(s, i, j)` (depuis Go 1.22, `slices.Delete`, `slices.DeleteFunc`, `slices.Compact` et `slices.Replace` remettent automatiquement à zéro la queue libérée).

### 2.4. Piège 4 : slice `nil` vs slice vide non-`nil`

| Propriété | Slice `nil` (`var s []int`) | Slice vide (`s := []int{}` ou `make([]int, 0)`) |
| :--- | :--- | :--- |
| `s == nil` | `true` | `false` |
| `len(s)` / `cap(s)` | `0` / `0` | `0` / `0` |
| Pointeur `Data` | `0x0` (`nil`) | Pointeur vers `runtime.zerobase` (non `nil`) |
| `encoding/json.Marshal(s)` | **`null`** | **`[]`** |
| `slices.Equal(a, b)` | Considère `nil` et `[]int{}` **égales** (`true`) | Considère `nil` et `[]int{}` **égales** (`true`) |
| `reflect.DeepEqual(a, b)` | Considère `nil` et `[]int{}` **différentes** (`false`) | Considère `nil` et `[]int{}` **différentes** (`false`) |

**Conventions idiomatiques Go** :
- Préférez `var s []T` (slice `nil`) par défaut dans la logique métier : zéro allocation, valeur zéro naturelle.
- Pour tester si une slice est vide, écrivez **toujours** `len(s) == 0` (jamais `s == nil`, qui échoue pour `[]T{}`).
- N'utilisez explicitement `make([]T, 0)` / `[]T{}` qu'aux **frontières de sérialisation** (ex. réponse JSON d'API REST où le contrat exige `[]` plutôt que `null`).

---

## 3. Pratique / Code

Les exercices exécutables et testés pour ce point se trouvent dans [`exercises/`](./exercises/) :
- [`exercises/pitfalls.go`](./exercises/pitfalls.go) : fonctions illustrant l'extraction d'en-tête sans fuite de *backing array*, le découpage protégé contre l'aliasing par `append`, la suppression sans rétention de pointeurs (`pop` et `truncate`), et la normalisation pour encodage JSON.
- [`exercises/pitfalls_test.go`](./exercises/pitfalls_test.go) : tests unitaires vérifiant l'isolation mémoire, la capacité bornée, la mise à `nil` des références supprimées et la différence JSON `null` vs `[]`.

Extrait clé :

```go
// ExtractHeader copie uniquement les n premiers octets afin de ne pas retenir
// un backing array volumineux en mémoire.
func ExtractHeader(payload []byte, n int) []byte {
	if n <= 0 || len(payload) == 0 {
		return nil
	}
	if n > len(payload) {
		n = len(payload)
	}
	header := make([]byte, n)
	copy(header, payload[:n])
	return header
}

// TruncatePointers réduit s à n éléments en mettant à zéro les pointeurs retirés
// pour permettre au garbage collector de collecter les objets référencés.
func TruncatePointers[T any](s []*T, n int) []*T {
	if n < 0 {
		n = 0
	}
	if n >= len(s) {
		return s
	}
	clear(s[n:])
	return s[:n]
}
```

Exécution des tests :

```bash
cd exercises
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Copier systématiquement vs partager consciemment** : cloner une slice à chaque appel protège de l'aliasing mais ajoute des allocations et du travail au GC. Dans du code interne de traitement de flux (parsers, codecs), partager un tampon en lecture seule est normal et performant ; c'est aux **frontières d'API** ou lorsque la durée de vie de la sous-slice dépasse celle du tampon parent qu'il faut copier.
- **Confondre `s = s[:0]` et libération mémoire** : `s = s[:0]` est excellent pour réutiliser un tampon dans une boucle (zéro allocation), mais si `s` contient des pointeurs (ou des structs contenant des pointeurs/strings/slices), il faut appeler `clear(s)` avant `s = s[:0]`.
- **Tests fragiles avec `reflect.DeepEqual`** : préférer `slices.Equal` pour comparer des slices dans les tests lorsque la distinction `nil` vs `[]T{}` n'est pas contractuelle.

---

## 5. Vérification

1. Pourquoi `header := bigBuf[:16]` peut-il provoquer une fuite mémoire en production, et quelle fonction du package `slices` (ou primitive intégrée) corrige ce problème ?
2. Vous avez une slice `tasks []*Task` de longueur 100. Vous écrivez `tasks = tasks[:10]`. Les 90 objets `*Task` aux indices `10..99` sont-ils éligibles à la collecte par le GC ? Pourquoi ?
3. **Mini-exercice** : dans [`exercises/pitfalls.go`](./exercises/pitfalls.go), ajoutez une fonction `PopPointer[T any](s []*T) ([]*T, *T, bool)` qui retire et retourne le dernier élément tout en mettant son emplacement dans le *backing array* à `nil`, puis écrivez le test correspondant dans `pitfalls_test.go`.

---

## 6. À retenir

- Utilisez `s[low:high:high]` (`slices.Clip`) pour empêcher `append` d'écraser le *backing array* parent, ou `slices.Clone` / `copy` pour une isolation complète.
- Copiez toujours une petite sous-slice destinée à survivre longtemps à un grand tampon afin d'éviter la rétention du *backing array*.
- Appelez `clear` (ou `slices.Delete` en Go 1.22+) lors de la réduction d'une slice contenant des pointeurs pour ne pas bloquer le GC.
- Testez la vacuité avec `len(s) == 0`, préférez les slices `nil` par défaut, et n'allouez `[]T{}` que lorsqu'un contrat externe (ex. JSON `[]`) l'impose.

### Références fiables

- *The Go Blog* — [Go Slices: usage and internals — A possible "gotcha"](https://go.dev/blog/slices-intro#a-possible-gotcha)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi), #22 (*Being confused about nil vs. empty slices*), #25 (*Unexpected side effects using slice append*), #26 (*Slices and memory leaks*)
- *Go Wiki* — [SliceTricks](https://go.dev/wiki/SliceTricks)

# Synthèse — Chapitre 5 : Structures de données intégrées

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées (`5.1` à `5.10`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[5.1 — Tableaux (*arrays*)](./01_arrays/course.md)** | Type `[N]T` (taille intégrée au type) ; type valeur (copie complète à l'affectation/appel) ; comparables avec `==` et utilisables comme clés de map ; cas d'usage (`[32]byte`, `[16]byte`, tampons sur la pile). |
| **[5.2 — Anatomie interne des slices](./02_slices_internals/course.md)** | Descripteur 3 mots `(Data, Len, Cap)` (24 octets sur 64 bits) pointant vers un *backing array* ; passage par valeur du *slice header* ; mutations d'éléments partagées vs mutations de `Len`/`Cap`/`Data` locales ; non comparables avec `==`. |
| **[5.3 — Manipulation de slices](./03_slice_manipulation/course.md)** | `make([]T, n)` (indexation/`copy`) vs `make([]T, 0, n)` (`append`) ; croissance amortie de `append` (`× 2` puis `→ × 1.25`) ; `copy` borné par `min(len(dst), len(src))` ; slicing `[low:high]` et expression à 3 indices `[low:high:max]` pour borner `cap` ; `clear`. |
| **[5.4 — Pièges des slices](./04_slice_pitfalls/course.md)** | Aliasing/écrasement par `append` ; perte de partage après réallocation ; fuites mémoire (rétention d'un grand *backing array* et pointeurs résiduels hors `len` → `copy`/`slices.Clone` et `clear`) ; `nil` vs `[]T{}` (`len(s) == 0`, JSON `null` vs `[]`). |
| **[5.5 — Le package standard `slices`](./05_slices_package/course.md)** | Fonctions génériques : `Contains`, `Index`, `Equal`, `BinarySearch`, `Sort`/`SortFunc` (+ `cmp.Compare`), `Delete`/`DeleteFunc`/`Compact` (remise à zéro automatique depuis Go 1.22), `Clone`, `Clip`, `Concat`, `Chunk`, `Sorted`. |
| **[5.6 — Maps : bases](./06_maps_basics/course.md)** | Table de hachage native (*Swiss Tables* depuis Go 1.24) en $O(1)$ amorti ; pré-allocation `make(map[K]V, n)` ; idiome *comma ok* (`v, ok := m[k]`) ; `delete` et `clear` ; itération volontairement aléatoire (`slices.Sorted(maps.Keys(m))`) ; ensembles `map[T]struct{}` ; valeurs non adressables. |
| **[5.7 — Pièges des maps et package `maps`](./07_map_pitfalls_and_maps_package/course.md)** | Écriture sur map `nil` → `panic` ; clés `comparable` (piège `NaN`, `map[any]V`) ; accès concurrent avec écriture → `fatal error` irrécupérable (protéger par `sync.Mutex` + `go test -race`) ; tables internes non rétrécies après `delete` ; package `maps` (`Clone`, `Copy`, `Equal`, `DeleteFunc`, `Keys`, `Values`, `Collect`). |
| **[5.8 — Structs](./08_structs/course.md)** | Type valeur contigu ; littéraux à champs nommés ; valeur zéro utile ; structs anonymes et `struct{}` (0 octet) ; alignement mémoire (*padding*) ; comparabilité conditionnelle ; *struct tags* lus par réflexion (`json:"name,omitempty"`, `json:"-"`). |
| **[5.9 — Imbrication (*struct embedding*)](./09_struct_embedding/course.md)** | Composition sans héritage ; promotion des champs et méthodes (satisfaction d'interfaces) ; récepteur restant le type imbriqué (pas de dispatch dynamique) ; masquage (*shadowing*) et résolution d'ambiguïté ; ne pas imbriquer `sync.Mutex` dans un type exporté. |
| **[5.10 — Choisir la bonne structure](./10_choosing_data_structures/course.md)** | Matrice `struct` / `[]T` / `[N]T` / `map[K]V` ; localité de cache CPU et pression GC (`[]T` vs `[]*T`) ; combinaisons idiomatiques (slice + map d'indices, slice triée + `BinarySearch`) ; mesurer avec `go test -bench -benchmem`. |

---

## Antisèche rapide

```go
// Slice pré-allouée pour append vs pour copy
s := make([]int, 0, n)   // pour append
dst := make([]int, n)    // pour copy / indexation

// Isoler une sous-slice contre append ou contre une fuite de backing array
safeCap := s[:k:k]       // ou slices.Clip(s[:k]) (empêche append d'écraser s[k:])
isolated := slices.Clone(s[:k]) // copie dans un nouveau backing array (libère le parent)

// Réduire une slice de pointeurs sans fuite mémoire
clear(ptrs[n:])
ptrs = ptrs[:n]

// Idiome comma ok et parcours déterministe d'une map
if v, ok := m[key]; ok {
	_ = v
}
for _, k := range slices.Sorted(maps.Keys(m)) {
	_ = m[k]
}

// Ensemble à 0 octet par valeur
seen := make(map[string]struct{}, n)
seen["item"] = struct{}{}
```

---

## Checklist de validation du Chapitre 5

- [ ] Je sais expliquer la structure interne d'une slice `(Data, Len, Cap)` et pourquoi `append` doit toujours être réaffecté.
- [ ] Je sais éviter les deux types de fuites mémoire sur les slices (grand *backing array* retenu et pointeurs hors `len`) et tester la vacuité avec `len(s) == 0`.
- [ ] Je maîtrise les fonctions clés des packages standard `slices` et `maps` (y compris `slices.Sorted(maps.Keys(m))`).
- [ ] Je sais expliquer pourquoi une map `nil` panique à l'écriture, pourquoi `&m[k]` est interdit et pourquoi les écritures concurrentes nécessitent une synchronisation.
- [ ] Je sais concevoir des structs avec tags JSON valides et distinguer composition par *struct embedding* et héritage.
- [ ] J'ai exécuté les tests des exercices [`5.4`](./04_slice_pitfalls/exercises/), [`5.6`](./06_maps_basics/exercises/) et [`5.9`](./09_struct_embedding/exercises/) avec `gofmt`, `go vet` et `go test -v -race ./...`.

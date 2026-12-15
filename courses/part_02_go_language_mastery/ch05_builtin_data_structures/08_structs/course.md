# 5.8. Structs : définition, littéraux, champs anonymes, comparabilité et *struct tags*

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.8` (`sources/table_of_contents.md`)

---

## 1. Intuition

Pour regrouper sous un seul type composite plusieurs champs de types potentiellement différents (par exemple un utilisateur possédant un identifiant `int64`, un nom `string` et un indicateur `bool`), Go propose les **structs** (`struct`).

Une struct Go est un **type valeur** stocké en bloc mémoire contigu : elle est la brique de base pour modéliser les données métier, les messages sérialisés (JSON, SQL, Protobuf), les configurations et les états d'objets auxquels on attache des méthodes (Chapitre 6).

---

## 2. Explication structurée

### 2.1. Définition, visibilité et littéraux

```go
type User struct {
	ID    int64  // Exporté (majuscule) : accessible depuis d'autres packages
	Email string // Exporté
	hash  string // Non exporté (minuscule) : privé au package courant
}
```

Modes d'instanciation :
- **Valeur zéro** : `var u User` initialise chaque champ à sa propre valeur zéro (`0`, `""`, `""`). En Go idiomatique, on conçoit les structs pour que leur **valeur zéro soit directement utile** sans constructeur obligatoire (ex. `sync.Mutex`, `bytes.Buffer`).
- **Littéral avec noms de champs (recommandé)** : `u := User{ID: 1, Email: "a@b.com"}`. L'ordre des champs n'importe pas, les champs omis prennent leur valeur zéro, et l'ajout d'un champ futur dans `User` ne casse pas l'appelant.
- **Littéral positionnel (à éviter hors petits types locaux)** : `User{1, "a@b.com", "xyz"}`. Fragile dès qu'un champ est ajouté ou réordonné ; interdit si la struct provient d'un autre package avec des champs non exportés (`go vet` signale les littéraux non nommés de structs externes).
- **Pointeur vers struct** : `u := &User{ID: 1}` alloue une `User` et retourne son adresse `*User`. Go déréférence automatiquement les pointeurs lors de l'accès aux champs : `u.Email` équivaut à `(*u).Email`.

### 2.2. Structs anonymes et struct vide `struct{}`

- **Struct anonyme** : déclarée à la volée sans `type Name`. Très utilisée pour les **tests table-driven** (`tests := []struct{ name string; in, want int }{...}`) et le décodage JSON ponctuel d'une charge utile HTTP.
- **Struct vide `struct{}`** : occupe **0 octet** en mémoire (`unsafe.Sizeof(struct{}{}) == 0`). Utilisée pour les ensembles (`map[K]struct{}`) et les canaux de signalisation (`chan struct{}`).

### 2.3. Alignement mémoire (*padding*)

Le compilateur aligne chaque champ en mémoire sur un multiple de son exigence d'alignement matériel (1 octet pour `bool`/`byte`, 4 pour `int32`, 8 pour `int64`/`string`/pointeur sur 64 bits), ce qui peut insérer des octets de remplissage (*padding*) entre les champs :

```go
// Mauvais ordre : 24 octets (bool + 7 padding + int64 + bool + 7 padding)
type BadLayout struct {
	Active bool
	Count  int64
	Admin  bool
}

// Bon ordre (du plus grand alignement au plus petit) : 16 octets
type GoodLayout struct {
	Count  int64
	Active bool
	Admin  bool
}
```

L'optimisation de l'ordre des champs n'est utile que pour les structs instanciées par millions en mémoire ; pour les structs ordinaires, privilégiez la lisibilité et le regroupement logique.

### 2.4. Comparabilité des structs

Deux valeurs d'un même type struct sont comparables avec `==` et `!=` **si et seulement si tous leurs champs sont comparables** (y compris les champs non exportés).
- Si la struct contient une slice, une map ou une fonction, `a == b` ne compile pas.
- Les champs blancs (`_`) sont ignorés lors de la comparaison.
- Astuce standard pour rendre volontairement une struct non comparable : ajouter un champ `_ [0]func()` (taille 0 octet).

### 2.5. *Struct tags* (métadonnées lues par réflexion)

Un champ de struct peut porter une chaîne brute (*raw string literal* entre backticks `` `...` ``) appelée ***struct tag***. Les tags n'ont aucun effet sur le compilateur Go lui-même : ils sont lus à l'exécution via `reflect.StructTag` par des bibliothèques de sérialisation ou de validation (`encoding/json`, `encoding/xml`, `database/sql` / `sqlx`, validateurs).

```go
type Product struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	PriceEUR  float64 `json:"price_eur,omitempty"`
	Internal  string  `json:"-"` // ignoré lors du Marshal/Unmarshal JSON
	unexported string // toujours ignoré par encoding/json (car non exporté)
}
```

Convention de syntaxe (vérifiée par `go vet`) : paires `clé:"valeur"` séparées par **un espace** (pas de virgule entre deux clés distinctes, pas d'espace autour du `:`), par exemple `` `json:"user_id" db:"user_id"` ``.

---

## 3. Pratique / Code

```go
package main

import (
	"encoding/json"
	"fmt"
	"unsafe"
)

type BadLayout struct {
	Active bool
	Count  int64
	Admin  bool
}

type GoodLayout struct {
	Count  int64
	Active bool
	Admin  bool
}

type Account struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Note     string `json:"note,omitempty"`
	Secret   string `json:"-"`
}

func main() {
	// 1. Impact du padding mémoire
	fmt.Printf("Sizeof(BadLayout)=%d, Sizeof(GoodLayout)=%d\n",
		unsafe.Sizeof(BadLayout{}), unsafe.Sizeof(GoodLayout{}))

	// 2. Comparabilité directe (tous les champs sont comparables)
	a1 := Account{ID: 1, Username: "alice", Secret: "s3cr3t"}
	a2 := Account{ID: 1, Username: "alice", Secret: "s3cr3t"}
	fmt.Println("a1 == a2 :", a1 == a2)

	// 3. Struct tags avec encoding/json
	raw, err := json.Marshal(a1)
	if err != nil {
		panic(err)
	}
	// Note est omis (omitempty) et Secret est ignoré ("-")
	fmt.Println("JSON :", string(raw))

	// 4. Struct anonyme pour décodage ponctuel
	var resp struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		panic(err)
	}
	fmt.Printf("Décodé : %+v\n", resp)
}
```

---

## 4. Pièges courants et compromis

- **Champ non exporté avec tag JSON** : écrire ``secret string `json:"secret"` `` ne sérialise rien car le package `encoding/json` ne peut pas lire/écrire un champ non exporté via la réflexion. Un champ sérialisé doit commencer par une majuscule.
- **Syntaxe de tag invalide** : `` `json: "id"` `` (espace après `:`) est silencieusement ignoré par `reflect.StructTag.Get`, mais détecté par `go vet`. Exécutez toujours `go vet ./...`.
- **Oublier la sémantique de valeur** : `b := a` copie tous les champs. Si un champ est une slice ou une map, seul son en-tête/pointeur est copié (copie superficielle) : modifier `b.Tags[0]` modifie `a.Tags[0]`.
- **Comparaison `==` avec champs flottants ou pointeurs** : deux structs contenant des pointeurs `*T` ne sont égales avec `==` que si les pointeurs contiennent la **même adresse**, pas deux adresses différentes pointant vers des valeurs égales.

---

## 5. Vérification

1. Pourquoi `BadLayout` (`bool`, `int64`, `bool`) occupe-t-il 24 octets sur architecture 64 bits alors que `GoodLayout` (`int64`, `bool`, `bool`) n'en occupe que 16 ?
2. Que produit `json.Marshal` sur une struct dont un champ est défini par ``token string `json:"token"` `` ?
3. **Mini-exercice** : définissez une struct `Config` avec des tags `json` pour `Host string`, `Port int`, `TimeoutSec int` (avec `omitempty`), et un champ `APIKey string` exclu du JSON. Sérialisez une instance puis vérifiez le résultat avec `encoding/json`.

---

## 6. À retenir

- Une struct est un type valeur stocké en mémoire contiguë, dont la valeur zéro initialise chaque champ à sa valeur zéro.
- Privilégiez les littéraux à champs nommés (`T{Field: val}`) et la conception « valeur zéro utile ».
- Deux structs du même type sont comparables avec `==` si tous leurs champs sont comparables.
- Les *struct tags* (`` `json:"name,omitempty"` ``) sont des métadonnées lues par réflexion ; seuls les champs exportés sont visibles par `encoding/json`.

### Références fiables

- *The Go Programming Language Specification* — [Struct types](https://go.dev/ref/spec#Struct_types)
- *Effective Go* — [Allocation with `new` / Composite literals](https://go.dev/doc/effective_go#composite_literals)
- Documentation officielle — [`reflect.StructTag`](https://pkg.go.dev/reflect#StructTag), [`encoding/json`](https://pkg.go.dev/encoding/json)

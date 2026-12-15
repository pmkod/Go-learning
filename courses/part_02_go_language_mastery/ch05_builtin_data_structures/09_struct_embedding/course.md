# 5.9. Composition par imbrication (*struct embedding*) et promotion de champs/méthodes

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.9` (`sources/table_of_contents.md`)

---

## 1. Intuition

Go ne possède ni classes ni héritage de types. Pour réutiliser des champs, des comportements (méthodes) et des implémentations d'interfaces entre plusieurs structs sans dupliquer du code de délégation, Go fournit l'**imbrication de types (*struct embedding*)** : inclure un type (struct ou interface) dans une struct **sans lui donner de nom de champ explicite**.

Les champs et méthodes du type imbriqué sont alors **promus** sur la struct englobante, qui peut y accéder directement comme s'ils lui appartenaient tout en restant une pure **composition** (jamais du sous-typage).

---

## 2. Explication structurée

### 2.1. Syntaxe et promotion de champs et méthodes

```go
type Metadata struct {
	ID        string
	CreatedAt int64
}

func (m Metadata) Summary() string {
	return "id=" + m.ID
}

type Document struct {
	Metadata // Champ imbriqué (anonyme) : nom implicite = "Metadata"
	Title    string
}
```

Ce qui se passe concrètement à la compilation :
1. `Document` contient réellement un champ nommé `Metadata` de type `Metadata` (accessible explicitement via `doc.Metadata`).
2. Les champs (`ID`, `CreatedAt`) et méthodes (`Summary()`) de `Metadata` sont **promus** : on peut écrire `doc.ID` (raccourci de `doc.Metadata.ID`) et `doc.Summary()` (raccourci de `doc.Metadata.Summary()`).
3. **Important** : lors de l'initialisation par littéral composite, on ne peut **pas** utiliser les champs promus directement dans `Document{ID: "1"}` ; il faut initialiser le champ imbriqué : `Document{Metadata: Metadata{ID: "1"}, Title: "Spec"}`.

### 2.2. Composition ≠ Héritage : le récepteur reste le type imbriqué

C'est la différence fondamentale avec l'héritage orienté objet :
1. **Pas de sous-typage** : une valeur de type `Document` **n'est pas** un `Metadata`. Une fonction `func logMeta(m Metadata)` refuse un `Document` à la compilation (il faut passer `doc.Metadata`).
2. **Pas de dispatch dynamique vers la struct englobante** : quand `doc.Summary()` s'exécute, le récepteur reçu par `Summary` est `doc.Metadata` (de type `Metadata`), **pas** `doc` (de type `Document`). Si `Summary()` appelle une autre méthode `m.Label()`, elle appellera toujours `Metadata.Label()`, jamais un éventuel `Document.Label()`.
3. **Satisfaction d'interfaces** : en revanche, comme les méthodes de `Metadata` sont promues dans l'ensemble de méthodes (*method set*) de `Document`, si `Metadata` implémente une interface `I`, alors `Document` implémente aussi `I`.

### 2.3. Masquage (*shadowing*) et résolution d'ambiguïté

Règles de résolution de sélecteur (spécification Go) :
- **Profondeur minimale prioritaire** : si `Document` définit son propre champ ou méthode `Summary()`, il **masque** (*shadows*) `Metadata.Summary()`. La méthode imbriquée reste appelable explicitement via `doc.Metadata.Summary()`.
- **Conflit à même profondeur** : si une struct imbrique deux types `A` et `B` qui exposent tous deux un champ ou une méthode `ID`, alors `x.ID` est **rejeté à la compilation** (*ambiguous selector*). Il faut lever l'ambiguïté explicitement (`x.A.ID` ou `x.B.ID`) ou définir un sélecteur sur la struct englobante.

### 2.4. Imbrication par valeur (`T`) vs par pointeur (`*T`)

- **Par valeur (`Metadata`)** : les champs de `Metadata` sont stockés directement inline dans la mémoire de `Document`. La valeur zéro de `Document` est directement utilisable sans risque de `nil pointer dereference`.
- **Par pointeur (`*Logger`)** : `Document` stocke un pointeur (8 octets). Permet de partager une même instance entre plusieurs structs ou de recevoir des méthodes à *pointer receiver* même sur une copie par valeur de `Document`, **mais** un appel sur un `*Logger` resté `nil` provoque un `panic` à l'exécution si la méthode déréférence le récepteur.

---

## 3. Pratique / Code

Les exercices exécutables et testés pour ce point se trouvent dans [`exercises/`](./exercises/) :
- [`exercises/embedding.go`](./exercises/embedding.go) : composition de `AuditInfo` dans `Order` et `Invoice`, surcharge (*shadowing*) d'une méthode `Describe()` qui délègue à `o.AuditInfo.Describe()`, démonstration de l'absence de dispatch dynamique sur le récepteur imbriqué, et résolution explicite d'un conflit de champs à même profondeur.
- [`exercises/embedding_test.go`](./exercises/embedding_test.go) : tests unitaires vérifiant la promotion des champs/méthodes, la satisfaction d'interface par promotion, le masquage et le comportement exact du récepteur.

Extrait clé :

```go
type AuditInfo struct {
	ID        string
	CreatedBy string
}

func (a AuditInfo) Tag() string {
	return "audit:" + a.ID
}

type Order struct {
	AuditInfo // promotion des champs ID, CreatedBy et de la méthode Tag()
	TotalCents int
}

// Tag masque AuditInfo.Tag tout en pouvant lui déléguer explicitement.
func (o Order) Tag() string {
	return "order(" + o.AuditInfo.Tag() + ")"
}
```

Exécution des tests :

```bash
cd exercises
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Promouvoir accidentellement des méthodes dans l'API publique** : imbriquer `sync.Mutex` directement dans une struct exportée (`type Cache struct { sync.Mutex; ... }`) **expose publiquement** `cache.Lock()` et `cache.Unlock()` aux appelants ! Utilisez un champ nommé non exporté (`mu sync.Mutex`) dès que vous ne souhaitez pas exposer les méthodes du type interne.
- **Imbriquer un pointeur `*T` et oublier de l'initialiser** : appeler une méthode promue sur un champ `*T` valant `nil` déclenche un `panic` au premier accès à un champ du récepteur.
- **Effet sur `encoding/json`** : les champs exportés d'une struct imbriquée sont **aplatis** (*flattened*) au niveau racine du JSON généré, sauf si deux champs entrent en conflit ou si le champ imbriqué porte un tag JSON explicite.
- **Quand imbriquer vs utiliser un champ nommé** :
  - **Imbriquez** lorsque vous souhaitez réellement exposer le comportement/les méthodes du type interne (ex. décorer un `io.Reader`, partager un bloc de métadonnées communes, satisfaire une interface).
  - **Nommez le champ** (`mu sync.Mutex`, `db *sql.DB`) lorsque le type interne est un **détail d'implémentation** qui ne doit pas fuiter dans l'API publique de la struct.

---

## 5. Vérification

1. Pourquoi est-il déconseillé d'écrire `type Store struct { sync.Mutex; data map[string]int }` pour un type exporté ? Comment faut-il l'écrire à la place ?
2. Si `B` imbrique `A`, que `A` possède deux méthodes `Foo()` et `Bar()` où `Foo()` appelle `a.Bar()`, et que `B` définit sa propre méthode `Bar()`, quelle méthode `Bar()` est appelée lors de `b.Foo()` ?
3. **Mini-exercice** : dans [`exercises/embedding.go`](./exercises/embedding.go), créez une interface `Tagger interface { Tag() string }` et ajoutez un test vérifiant qu'à la fois `AuditInfo`, `Order` (avec surcharge) et `Invoice` (par promotion directe) satisfont `Tagger`.

---

## 6. À retenir

- Le *struct embedding* inclut un type sans nom de champ afin de promouvoir ses champs et méthodes sur la struct englobante.
- C'est de la **composition**, pas de l'héritage : aucun sous-typage, et le récepteur d'une méthode promue reste le type imbriqué.
- Les méthodes promues font partie du *method set* de la struct englobante et lui permettent de satisfaire des interfaces.
- N'imbriquez pas de détails d'implémentation comme `sync.Mutex` dans une struct exportée : utilisez un champ nommé non exporté (`mu sync.Mutex`).

### Références fiables

- *Effective Go* — [Embedding](https://go.dev/doc/effective_go#embedding)
- *The Go Programming Language Specification* — [Struct types (embedded fields)](https://go.dev/ref/spec#Struct_types), [Selectors](https://go.dev/ref/spec#Selectors)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi), #10 (*Not being aware of the possible problems with type embedding*)

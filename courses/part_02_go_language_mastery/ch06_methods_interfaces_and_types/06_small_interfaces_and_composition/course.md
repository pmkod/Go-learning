# 6.6. Petites interfaces, composition d'interfaces et règle « accepter des interfaces, retourner des structs »

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

Plus une interface exige de méthodes, moins de types concrets peuvent la satisfaire, plus il est coûteux de la simuler en test, et plus elle couple fortement ses appelants à une implémentation particulière.

En Go, la conception d'interfaces suit trois principes complémentaires :
1. Garder les interfaces **très petites** (souvent 1 à 3 méthodes).
2. Construire les comportements plus riches par **composition d'interfaces**.
3. Appliquer avec discernement la ligne directrice **« accepter des interfaces, retourner des structs »**.

---

## 2. Explication structurée

### 2.1. « Plus l'interface est grande, plus l'abstraction est faible »

C'est l'un des *Go Proverbs* formulés par Rob Pike (*"The bigger the interface, the weaker the abstraction"*).

Constat dans la bibliothèque standard Go :
- `io.Reader` : 1 méthode (`Read`)
- `io.Writer` : 1 méthode (`Write`)
- `io.Closer` : 1 méthode (`Close`)
- `fmt.Stringer` : 1 méthode (`String`)
- `error` : 1 méthode (`Error`)
- `http.Handler` : 1 méthode (`ServeHTTP`)

Pourquoi une interface à 1 ou 2 méthodes est-elle une abstraction plus forte qu'une interface à 10 méthodes ?
Parce que **davantage de types concrets** (existants et futurs) peuvent la satisfaire. Une fonction qui accepte `io.Reader` fonctionne indifféremment avec un fichier, une socket réseau, un tampon mémoire, un flux décompressé ou un lecteur de test. Si cette fonction acceptait `*os.File` ou une interface `FileSystem` de 12 méthodes, elle serait couplée à un seul cas d'usage.

### 2.2. Composition d'interfaces (*interface embedding*)

Plutôt que de dupliquer des signatures, Go permet d'imbriquer des petites interfaces pour en composer de plus spécifiques. C'est le modèle exact du package `io` :

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}

// Composition par imbrication
type ReadWriter interface {
    Reader
    Writer
}

type ReadCloser interface {
    Reader
    Closer
}

type ReadWriteCloser interface {
    Reader
    Writer
    Closer
}
```

Depuis Go 1.14, deux interfaces imbriquées dans une même interface peuvent même déclarer la même méthode tant que leurs signatures sont strictement identiques (par exemple imbriquer `io.ReadCloser` et `io.WriteCloser`, qui incluent tous deux `io.Closer`).

### 2.3. La règle « accepter des interfaces, retourner des structs »

Cette maxime (popularisée par Jack Lindamood et reprise largement dans l'écosystème Go) s'explique par deux effets techniques directs :

1. **Accepter des interfaces** (en paramètres de fonctions/constructeurs) :
   - La fonction ne demande que le comportement minimal dont elle a réellement besoin.
   - L'appelant peut fournir n'importe quel type concret satisfaisant cette interface (implémentation réelle, wrapper décorateur, doublure de test).
2. **Retourner des structs** (ou des types concrets `*MyType`) :
   - L'appelant reçoit toutes les méthodes du type concret et peut choisir librement quelle petite interface il veut satisfaire côté consommateur.
   - Le package producteur peut ajouter de nouvelles méthodes à la struct sans casser les appelants ni imposer une interface rigide.
   - Le compilateur connaît le type exact retourné (meilleure lisibilité, pas de masquage de méthodes utiles).

### 2.4. Quand NE PAS suivre cette règle (exceptions légitimes)

C'est une **ligne directrice**, pas un dogme absolu. Il est tout à fait idiomatique de **retourner une interface** dans plusieurs cas précis de la bibliothèque standard :

| Cas légitime de retour d'interface | Exemple dans la bibliothèque standard | Raison technique |
| :--- | :--- | :--- |
| Type d'erreur | `error` | L'appelant inspecte l'erreur par comportement (`Error()`, `errors.Is`, `errors.As`), pas par type concret fixe. |
| Fabrique retournant plusieurs implémentations privées | `hash.Hash` (`sha256.New()`), `context.Context` (`context.WithCancel`) | Masquer des implémentations internes interchangeables ou optimiser selon les paramètres. |
| Décorateur / combinateur de flux | `io.LimitReader(r, n) io.Reader`, `io.MultiWriter(...) io.Writer` | L'appelant n'a besoin que du contrat de flux ; le type concret wrapper n'apporte aucune API supplémentaire utile. |
| Type concret non exportable ou dépendant de l'OS | `fs.FS` (`os.DirFS`) | Protéger l'encapsulation et garantir la portabilité. |

De même, **ne prenez pas une interface en paramètre** si la fonction n'a aucun besoin d'abstraction (par exemple une fonction pure sur un `time.Time` ou une struct de configuration `Config`).

---

## 3. Pratique / Code

Exemple montrant comment découper un dépôt de données en petites interfaces côté consommateur, les composer si nécessaire, et retourner un type concret depuis le constructeur du dépôt :

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("utilisateur introuvable")

type User struct {
	ID   int64
	Name string
}

// --- Producteur : retourne un type concret (*MemoryUserStore), pas une interface ---

type MemoryUserStore struct {
	users map[int64]User
}

func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{users: make(map[int64]User)}
}

func (s *MemoryUserStore) Get(id int64) (User, error) {
	u, ok := s.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (s *MemoryUserStore) Save(u User) error {
	s.users[u.ID] = u
	return nil
}

func (s *MemoryUserStore) Delete(id int64) error {
	delete(s.users, id)
	return nil
}

// --- Consommateurs : petites interfaces ciblées + composition ---

type UserGetter interface {
	Get(id int64) (User, error)
}

type UserSaver interface {
	Save(u User) error
}

// Composition uniquement là où lecture ET écriture sont nécessaires.
type UserReadWriter interface {
	UserGetter
	UserSaver
}

// Ce service n'a besoin que de lire : il accepte UserGetter (pas le store complet).
func FormatUserLabel(getter UserGetter, id int64) (string, error) {
	u, err := getter.Get(id)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("#%d (%s)", u.ID, u.Name), nil
}

// Cette fonction a besoin de lire et d'écrire : elle accepte l'interface composée.
func RenameUser(rw UserReadWriter, id int64, newName string) error {
	u, err := rw.Get(id)
	if err != nil {
		return err
	}
	u.Name = newName
	return rw.Save(u)
}

func main() {
	store := NewMemoryUserStore() // type concret *MemoryUserStore
	_ = store.Save(User{ID: 1, Name: "Alice"})

	label, _ := FormatUserLabel(store, 1)
	fmt.Println("Avant :", label)

	_ = RenameUser(store, 1, "Alice Martin")
	label, _ = FormatUserLabel(store, 1)
	fmt.Println("Après :", label)
}
```

---

## 4. Pièges courants et compromis

### Piège 1 : l'interface monolithique (« God interface »)

Définir une interface `Repository` de 15 méthodes (`CreateUser`, `UpdateUser`, `DeleteUser`, `ListOrders`, `ArchiveInvoice`, etc.) oblige chaque test unitaire à mocker les 15 méthodes même si la fonction testée n'en appelle qu'une seule. Découpez toujours par besoin réel du consommateur.

### Piège 2 : retourner une interface sans raison dans un constructeur

```go
// À éviter si une seule implémentation existe :
func NewClient(url string) ClientInterface { ... }

// Préférer :
func NewClient(url string) *Client { ... }
```

Si `NewClient` retourne `*Client`, l'appelant peut toujours assigner `*Client` à sa propre interface locale `type Fetcher interface { Fetch(ctx context.Context) error }` sans rien demander au package `client`.

### Compromis : granulométrie des interfaces

Découper systématiquement chaque méthode unique en une interface séparée alors que 2 ou 3 méthodes forment un tout indissociable (par exemple `sort.Interface` qui regroupe `Len`, `Less`, `Swap`, ou `Transaction` qui regroupe `Commit` et `Rollback`) nuit à la lisibilité. Une bonne taille d'interface en Go se situe généralement entre **1 et 3 méthodes cohérentes**.

---

## 5. Vérification

1. Pourquoi une fonction qui prend `io.Reader` en paramètre est-elle plus réutilisable qu'une fonction qui prend `*os.File` ?
2. Citez deux exemples de fonctions de la bibliothèque standard qui retournent volontairement une interface plutôt qu'une struct, et expliquez pourquoi ce choix est justifié.
3. **Mini-exercice** : dans l'exemple de la section 3, écrivez une fonction `UserExists(getter UserGetter, id int64) bool` et vérifiez que `*MemoryUserStore` la satisfait sans modifier `MemoryUserStore`.

---

## 6. À retenir

- Privilégiez les **petites interfaces** (1 à 3 méthodes) : plus une interface est petite, plus elle est réutilisable et facile à tester.
- Utilisez l'**imbrication d'interfaces** pour composer des contrats plus riches (`io.ReadWriter`, `io.ReadWriteCloser`).
- Appliquez la règle **« accepter des interfaces, retourner des structs »** par défaut : les paramètres restent découplés et les retours conservent toute la souplesse côté appelant.
- Retourner une interface reste légitime pour `error`, les fabriques masquant plusieurs implémentations internes (`context.Context`, `hash.Hash`) et les combinateurs de flux (`io.LimitReader`).

---

### Références fiables

- Rob Pike, *Go Proverbs* — `go-proverbs.github.io`
- *Effective Go — Interfaces and other types* — `go.dev/doc/effective_go#interfaces`
- *Go Code Review Comments — Interfaces* — `go.dev/wiki/CodeReviewComments#interfaces`
- Jon Bodner, *Learning Go*, chapitre 7 (*Types, Methods, and Interfaces*).

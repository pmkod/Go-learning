# 9.1. Packages, visibilité (identifiants exportés vs non exportés) et cycles d'importation

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'un programme Go dépasse quelques centaines de lignes, tout placer dans un seul fichier ou un seul package `main` rend le code difficile à tester, à réutiliser et à maintenir. Go organise le code en **packages** : un package est à la fois l'unité de compilation, l'unité d'espace de noms et l'unité d'encapsulation.

Contrairement aux langages disposant de mots-clés `public`, `private` ou `protected`, Go contrôle la visibilité directement par la **casse de la première lettre** de chaque identifiant, et impose que le graphe des importations entre packages reste strictement **acyclique**.

---

## 2. Explication structurée

### 2.1. Définition d'un package en Go

En Go, un **package** est constitué de tous les fichiers `.go` situés dans un **même répertoire** et partageant la même clause `package <nom>` en première ligne non commentée.

Règles fondamentales de la spécification Go :
- **Un répertoire = un package** : tous les fichiers `.go` d'un même répertoire doivent déclarer le même nom de package.
- **Exception des tests boîte noire** : les fichiers `*_test.go` d'un répertoire peuvent déclarer `package <nom>_test` afin de tester uniquement l'API exportée du package `<nom>` comme un consommateur externe.
- **Portée au niveau du package (*package block*)** : deux fichiers `.go` appartenant au même package partagent directement tous leurs identifiants (exportés et non exportés) sans `import` entre eux. La séparation en fichiers est purement organisationnelle.
- **Package exécutable** : seul un package nommé `main` contenant une fonction `func main()` est compilé en binaire exécutable. Tous les autres packages sont des bibliothèques compilées et liées dans un binaire ou un binaire de test.

### 2.2. Règle de visibilité : exporté vs non exporté

La spécification Go définit une règle unique, vérifiée à la compilation :

> Un identifiant est **exporté** s'il commence par une lettre majuscule Unicode (catégorie Unicode `Lu`, par exemple `A`–`Z`) et est déclaré dans le bloc de package, ou s'il s'agit d'un nom de champ ou de méthode d'un type. Tout autre identifiant est **non exporté**.

| Élément | Exporté (accessible hors du package) | Non exporté (accessible uniquement dans le même package) |
| :--- | :--- | :--- |
| Type | `type Invoice struct` | `type lineItem struct` |
| Fonction | `func NewClient(...)` | `func parseHeader(...)` |
| Méthode | `func (c *Client) Do(...)` | `func (c *Client) retry(...)` |
| Champ de struct | `Amount int64` | `retries int` |
| Variable / Constante | `var ErrNotFound = ...` / `const MaxRetries = 3` | `var defaultTimeout = ...` / `const maxBuf = 4096` |

Conséquences techniques directes :
1. **Encapsulation par package, pas par type** : un champ non exporté `u.passwordHash` d'une struct `User` est accessible depuis toutes les fonctions et méthodes définies dans le même package, même dans un autre fichier `.go`.
2. **Sérialisation et réflexion (`encoding/json`, `reflect`)** : le package `encoding/json` étant un package externe au vôtre, il ne peut lire et écrire que les champs **exportés** d'une struct. Un champ non exporté est ignoré lors du marshaling/unmarshaling JSON.
3. **Type non exporté retourné par une fonction exportée** : légal techniquement, mais déconseillé (signalé par les linters comme `revive`/`golint`), car l'appelant ne peut pas nommer explicitement le type dans une signature de fonction ou un champ de struct.

### 2.3. Syntaxe d'importation et nommage idiomatique

Le chemin d'importation (*import path*) identifie un répertoire dans le module ou dans la bibliothèque standard :

```go
import (
	"fmt"
	"net/http"

	"example.com/shop/internal/order"
	stdjson "encoding/json" // alias d'importation en cas de conflit de noms
)
```

- Par convention, le **nom du package** (clause `package order`) correspond au **dernier segment** du chemin d'importation (`.../order`).
- Le compilateur interdit les **imports inutilisés** (erreur de compilation), ce qui maintient le graphe de dépendances minimal et accélère les compilations.
- Deux formes spéciales existent :
  - `import _ "pkg"` (*blank import*) : exécute uniquement l'initialisation du package (`init()`) sans rendre ses identifiants accessibles (voir fiche `9.2`).
  - `import . "pkg"` (*dot import*) : injecte les identifiants exportés dans le bloc du fichier courant. À éviter en code de production car cela rend la provenance des identifiants ambiguë.

Conventions de nommage des packages (d'après *Effective Go* et *Go Blog: Package names*) :
- Noms courts, en minuscules, au singulier, sans underscores ni camelCase : `http`, `strconv`, `order`, `billing`.
- Éviter le bégaiement (*stuttering*) entre nom de package et identifiant exporté : écrire `order.Service` et `order.New()`, et non `order.OrderService` ou `order.NewOrder()`.
- Éviter les noms génériques sans responsabilité claire : `util`, `utils`, `common`, `helpers`, `misc`, `base`. Un package doit porter un nom qui décrit ce qu'il **fournit**, pas ce qu'il **contient**.

### 2.4. Cycles d'importation : pourquoi Go les interdit

En Go, le graphe des importations entre packages doit être un **graphe orienté acyclique (DAG — *Directed Acyclic Graph*)**. Si un package `A` importe `B` et `B` importe `A` (directement ou via `A -> B -> C -> A`), le compilateur échoue immédiatement avec l'erreur :

```text
import cycle not allowed
package example.com/app/a
	imports example.com/app/b
	imports example.com/app/a
```

Pourquoi cette contrainte est inscrite dans la conception du compilateur Go :
1. **Compilation rapide et incrémentale** : chaque package peut être compilé indépendamment dès que ses dépendances directes le sont, sans avoir à charger plusieurs packages mutuellement dépendants en mémoire simultanément.
2. **Ordre d'initialisation déterministe** : l'initialisation des variables globales et des fonctions `init()` suit un ordre topologique strict sur le DAG. Un cycle rendrait cet ordre ambigu.
3. **Architecture découplée** : un cycle d'importation révèle presque toujours un couplage excessif entre deux responsabilités mal découpées.

### 2.5. Trois techniques concrètes pour briser un cycle d'importation

Supposons que `order` importe `billing` pour facturer une commande, et que `billing` importe `order` pour lire les données d'une `order.Order`.

```text
Cycle interdit :
  order ──▶ billing
    ▲          │
    └──────────┘
```

| Technique | Mécanisme | Quand l'utiliser |
| :--- | :--- | :--- |
| **1. Inversion de dépendance par interface** | `order` définit une petite interface `type Biller interface { Charge(orderID string, cents int64) error }` et ne dépend plus de `billing`. `billing` (ou `main`) satisfait implicitement cette interface. | Quand `order` a seulement besoin d'un comportement de `billing` (cas le plus idiomatique en Go). |
| **2. Extraction dans un package partagé** | Déplacer les types de données communs (`OrderID`, `Money`) dans un package feuille (ex. `domain` ou `model`) importé par `order` et `billing`. | Quand plusieurs packages partagent des types de valeur fondamentaux sans dépendre des traitements les uns des autres. |
| **3. Fusion des deux packages** | Si deux packages s'appellent mutuellement sur presque tous leurs types, c'est en réalité une seule unité logique : fusionnez-les en un seul package. | Quand la séparation initiale était prématurée ou artificielle. |

---

## 3. Pratique / Code

Voici un exemple minimal illustrant l'encapsulation par casse et l'inversion de dépendance pour éviter un cycle entre `order` et `billing`.

```go
// Fichier : billing/billing.go
package billing

import "fmt"

// Invoice est exporté ; amountCents est non exporté et protégé des modifications directes.
type Invoice struct {
	OrderID     string
	amountCents int64
}

func (i Invoice) AmountCents() int64 {
	return i.amountCents
}

// Service implémente la facturation sans avoir besoin d'importer le package order.
type Service struct{}

func (s *Service) Charge(orderID string, cents int64) error {
	if cents <= 0 {
		return fmt.Errorf("billing: invalid amount %d for order %s", cents, orderID)
	}
	return nil
}
```

```go
// Fichier : order/order.go
package order

import "fmt"

// Biller est défini côté consommateur (package order) :
// order ne connaît pas le package billing, aucun cycle n'est possible.
type Biller interface {
	Charge(orderID string, cents int64) error
}

type Order struct {
	ID         string
	TotalCents int64
	paid       bool // non exporté : seul le package order peut modifier cet état
}

func (o *Order) IsPaid() bool {
	return o.paid
}

func (o *Order) Checkout(b Biller) error {
	if err := b.Charge(o.ID, o.TotalCents); err != nil {
		return fmt.Errorf("order checkout %s: %w", o.ID, err)
	}
	o.paid = true
	return nil
}
```

Dans `main`, le câblage assemble les deux packages sans cycle (`main -> order` et `main -> billing`) :

```go
// Fichier : main.go
package main

import (
	"fmt"
	"log"

	"example.com/shop/billing"
	"example.com/shop/order"
)

func main() {
	b := &billing.Service{}
	o := &order.Order{ID: "ORD-42", TotalCents: 1990}

	if err := o.Checkout(b); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Commande %s payée : %v\n", o.ID, o.IsPaid())
}
```

---

## 4. Pièges courants et compromis

1. **Créer trop de petits packages prématurément** : en Go, un package n'est pas l'équivalent d'une classe Java (un fichier par classe dans des sous-dossiers profonds). Sur-découper force à exporter artificiellement des types et des champs pour que les sous-packages communiquent, ce qui détruit l'encapsulation et favorise les cycles d'importation.
2. **Exporter des champs mutables par inadvertance** : dès qu'un champ de struct commence par une majuscule, n'importe quel package appelant peut le modifier et casser les invariants du type. Gardez les champs internes non exportés et exposez un constructeur (`New...`) et des méthodes contrôlant les transitions d'état.
3. **Confondre nom de répertoire et nom de package** : bien que Go autorise techniquement que le répertoire `foo` contienne `package bar`, cela déroute les développeurs et les outils. Gardez toujours le nom de package identique au nom du répertoire (hors suffixe de version majeure `/v2`).
4. **Cycle caché dans les tests** : un test dans `package order` qui importe `billing` alors que `billing` importe `order` provoque un cycle de compilation lors de `go test`. Solution : placer le test d'intégration dans `package order_test` (test boîte noire).

---

## 5. Vérification

1. **Question 1** : Dans un même répertoire `internal/auth`, le fichier `token.go` définit `func sign(payload []byte) []byte`. Le fichier `middleware.go` du même répertoire peut-il appeler `sign` ? Pourquoi ?
2. **Question 2** : Pourquoi une struct avec un champ `email string` (minuscule) et un tag `` `json:"email"` `` produit-elle `{}` lorsqu'on la passe à `json.Marshal` ?
3. **Mini-exercice** : Vous avez deux packages `users` et `notifications`. `users.Register` doit envoyer un e-mail de bienvenue via `notifications`, et `notifications` a besoin de l'adresse e-mail de l'utilisateur. Dessinez le graphe d'importation sans cycle en précisant où se situe l'interface et quels types traversent la frontière.

---

## 6. À retenir

- Un **package** correspond à tous les fichiers `.go` d'un même répertoire (hors `package <nom>_test` pour les tests boîte noire).
- La **visibilité** est déterminée uniquement par la casse de la première lettre : majuscule = exporté, minuscule = restreint au package entier.
- Le graphe d'importation est obligatoirement un **DAG** (aucun cycle autorisé par le compilateur).
- Pour briser un cycle d'importation, privilégiez l'**inversion de dépendance** via une petite interface définie côté consommateur, l'extraction des types communs ou la fusion de packages trop fragmentés.

### Références fiables

- *The Go Programming Language Specification* — [Packages](https://go.dev/ref/spec#Packages) et [Exported identifiers](https://go.dev/ref/spec#Exported_identifiers)
- *Effective Go* — [Package names](https://go.dev/doc/effective_go#package-names)
- *The Go Blog* — [Package names](https://go.dev/blog/package-names)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi) — Chapitre 2 (Code and Project Organization)

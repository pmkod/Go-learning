# 6.4. Interfaces en Go : satisfaction implicite et conception orientée comportement

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'une fonction ou un composant dépend d'une implémentation concrète (par exemple un client PostgreSQL précis ou un fichier `*os.File`), il devient difficile à réutiliser avec une autre source de données et difficile à tester en isolation.

En Go, une **interface** définit uniquement un **ensemble de signatures de méthodes** (un comportement). Tout type concret dont le *method set* contient ces méthodes satisfait l'interface **automatiquement**, sans aucune déclaration `implements`. Ce mécanisme de **satisfaction implicite** permet de découpler totalement le code qui *fournit* une implémentation de celui qui *consomme* un comportement.

---

## 2. Explication structurée

### 2.1. Définition d'une interface

Une interface est un type qui spécifie un ensemble de méthodes (et éventuellement d'autres interfaces imbriquées) :

```go
type Notifier interface {
    Notify(recipient string, message string) error
}
```

Une variable de type `Notifier` peut stocker toute valeur concrète `x` dont le *method set* inclut exactement `Notify(string, string) error` (mêmes types de paramètres et de retours ; les noms de paramètres n'ont pas besoin d'être identiques).

### 2.2. Satisfaction implicite : vérification statique sans couplage

Dans des langages comme Java ou C#, le type concret doit déclarer explicitement `class EmailSender implements Notifier`, ce qui impose que le package de `EmailSender` importe le package de `Notifier`.

En Go, **il n'existe pas de mot-clé `implements`** :
- Le compilateur vérifie la satisfaction d'interface **à la compilation** (*structural typing* statique) dès qu'une valeur concrète est assignée ou passée à une interface.
- Le package qui définit `EmailSender` n'a pas besoin de connaître ni d'importer le package qui définit `Notifier`.
- Un type existant issu de la bibliothèque standard ou d'un module tiers (par exemple `*bytes.Buffer` ou `*os.File`) peut satisfaire une interface que vous définissez aujourd'hui dans votre propre code, sans modifier le type d'origine.

### 2.3. Où définir une interface : côté consommateur

Une règle d'architecture majeure en Go découle directement de la satisfaction implicite :

> **Définissez l'interface dans le package consommateur (là où elle est utilisée), pas dans le package producteur (là où l'implémentation concrète est définie).**

Comparaison :
- **Approche Java transposée en Go (à éviter)** : le package `storage` définit `type Store interface { ... }` et `type PostgresStore struct { ... }`. Le consommateur `orders` doit importer `storage` et dépend de toutes les méthodes de `Store`, même celles dont il n'a pas besoin.
- **Approche Go idiomatique** : `storage` exporte simplement le type concret `*PostgresStore` avec ses méthodes. Le package `orders` déclare sa propre petite interface `type OrderSaver interface { SaveOrder(ctx context.Context, o Order) error }`. `*PostgresStore` la satisfait implicitement. Dans les tests de `orders`, un *stub* minimal de 5 lignes suffit pour tester la logique métier sans base de données.

### 2.4. Assertion de satisfaction à la compilation

Parce que la satisfaction est implicite, une modification de signature sur un type concret peut casser la conformité à une interface sans erreur immédiate tant qu'aucun appelant dans le même package n'assigne ce type à l'interface.

Lorsque vous voulez **garantir dès la compilation** qu'un type concret satisfait une interface précise (sans coût mémoire ni exécution), utilisez l'idiome suivant au niveau du package :

```go
// Vérifie à la compilation que *EmailSender satisfait Notifier.
// (*EmailSender)(nil) ne fait aucune allocation : c'est une conversion de nil.
var _ Notifier = (*EmailSender)(nil)
```

Si la signature de `Notify` diverge, le code ne compile plus immédiatement dans le package où cette ligne est déclarée.

---

## 3. Pratique / Code

Exemple démontrant le découplage entre un service métier (`AlertService`) et deux implémentations concrètes (`EmailSender` et `MemoryRecorder` pour les tests), sans aucun couplage vers l'interface côté implémentations :

```go
package main

import (
	"fmt"
)

// --- Côté consommateur : définition du comportement minimal requis ---

type MessageSender interface {
	Send(to, body string) error
}

type AlertService struct {
	sender MessageSender
}

func NewAlertService(s MessageSender) *AlertService {
	return &AlertService{sender: s}
}

func (a *AlertService) Trigger(user, reason string) error {
	return a.sender.Send(user, "[ALERTE] "+reason)
}

// --- Côté implémentations concrètes : aucune référence à MessageSender ---

type ConsoleSender struct {
	Prefix string
}

func (c ConsoleSender) Send(to, body string) error {
	fmt.Printf("%s to=%s msg=%q\n", c.Prefix, to, body)
	return nil
}

type MemorySender struct {
	Sent []string
}

func (m *MemorySender) Send(to, body string) error {
	m.Sent = append(m.Sent, to+": "+body)
	return nil
}

// Garanties de satisfaction vérifiées à la compilation :
var (
	_ MessageSender = ConsoleSender{}
	_ MessageSender = (*MemorySender)(nil)
)

func main() {
	prodSvc := NewAlertService(ConsoleSender{Prefix: "[PROD]"})
	_ = prodSvc.Trigger("ops@example.com", "CPU > 90%")

	recorder := &MemorySender{}
	testSvc := NewAlertService(recorder)
	_ = testSvc.Trigger("dev@example.com", "disque plein")
	fmt.Println("Messages enregistrés :", recorder.Sent)
}
```

---

## 4. Pièges courants et compromis

### Piège 1 : créer une interface prématurément pour chaque `struct`

Déclarer systématiquement `type UserService interface` + `type userService struct` alors qu'il n'existe qu'une seule implémentation et aucun besoin réel de polymorphisme ou d'isolation alourdit le code, nuit à la navigation dans l'IDE (« Go to Definition » mène à l'interface plutôt qu'au code) et peut empêcher certaines optimisations du compilateur (inlining).

En Go : **commencez par des types concrets**, et introduisez une interface lorsque vous avez un besoin concret de découplage (plusieurs implémentations, frontière I/O à tester, extension externe).

### Piège 2 : confondre *method set* de `T` et de `*T` lors de la satisfaction

Dans l'exemple ci-dessus, `MemorySender.Send` a un récepteur pointeur `*MemorySender`. Passer `MemorySender{}` (par valeur) à `NewAlertService` échoue à la compilation : il faut passer `&MemorySender{}`.

### Compromis : dispatch dynamique vs appels directs

Un appel de méthode sur un type concret est résolu **statiquement** à la compilation et peut être **inliné** par le compilateur. Un appel de méthode sur une valeur d'interface passe par un **dispatch dynamique** via une table de pointeurs de fonctions (`itab`), ce qui empêche l'inlining (sauf dévirtualisation par le compilateur / PGO) et ajoute un faible surcoût (quelques nanosecondes). Sur un chemin réseau ou base de données, ce coût est négligeable ; dans une boucle numérique serrée exécutée des millions de fois par seconde, il peut devenir mesurable.

---

## 5. Vérification

1. Pourquoi la satisfaction implicite permet-elle de définir une interface côté consommateur plutôt que côté producteur ?
2. Que fait exactement l'instruction `var _ io.Writer = (*MyWriter)(nil)` ? A-t-elle un coût à l'exécution ?
3. **Mini-exercice** : écrivez une interface `Clock` avec une seule méthode `Now() time.Time`. Implémentez un `RealClock` (appelant `time.Now()`) et un `FixedClock` (retournant un `time.Time` fixe), puis utilisez `Clock` dans une fonction `IsExpired(c Clock, deadline time.Time) bool`.

---

## 6. À retenir

- Une interface Go définit un **ensemble de signatures de méthodes** (un comportement), pas des champs de données.
- La satisfaction est **implicite** et vérifiée **à la compilation** : aucun mot-clé `implements`, aucun import mutuel requis.
- Définissez vos interfaces **côté consommateur**, uniquement lorsqu'un besoin concret de découplage ou de testabilité existe.
- Utilisez `var _ MyInterface = (*MyType)(nil)` pour verrouiller la conformité d'un type concret dès la compilation.

---

### Références fiables

- *The Go Programming Language Specification — Interface types* — `go.dev/ref/spec#Interface_types`
- *Effective Go — Interfaces and other types* — `go.dev/doc/effective_go#interfaces`
- *Go Code Review Comments — Interfaces* — `go.dev/wiki/CodeReviewComments#interfaces`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, erreurs #5 (*Interface pollution*) et #6 (*Interface on the producer side*).

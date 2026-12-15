# 6.3. Types nommés, définitions de types (`type T U`) et alias de types (`type T = U`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Le système de types de Go est statique et nominal pour les types définis : deux types ayant exactement la même représentation mémoire (par exemple deux `int64`) peuvent être rendus **incompatibles entre eux à la compilation** pour éviter de mélanger des identifiants, des unités ou des concepts métier.

À l'inverse, lors de la refactorisation d'une base de code (par exemple déplacer un type d'un package à un autre sans casser tous les appelants), on a besoin qu'un nouveau nom désigne **exactement le même type** qu'un nom existant, sans aucune conversion requise.

Go distingue ces deux besoins par un seul caractère — le signe `=` :
- **Définition de type** : `type T U` crée un **nouveau type distinct**.
- **Alias de type** : `type T = U` crée un **synonyme exact** du type `U`.

---

## 2. Explication structurée

### 2.1. Type sous-jacent (*underlying type*) et type défini (*defined type*)

En Go, tout type possède un **type sous-jacent** (*underlying type*) :
- Pour les types pré-déclarés (`int`, `string`, `bool`, etc.) et les types littéraux (`[]byte`, `struct{...}`, `map[string]int`, `func(int)`), le type sous-jacent est le type lui-même.
- Pour une définition de type `type T U`, le type sous-jacent de `T` est **le type sous-jacent de `U`** (et non `U` lui-même).

Exemple :
```go
type A int
type B A
```
Le type sous-jacent de `A` est `int`, et celui de `B` est également `int`.

### 2.2. Définition de type : `type T U`

Une déclaration `type T U` crée un **nouveau type défini** `T` :
- `T` et `U` sont **deux types distincts** : on ne peut pas affecter une variable de type `U` à une variable de type `T` sans conversion explicite `T(u)`.
- `T` **n'hérite pas** des méthodes de `U`. Il démarre avec un *method set* vide sur lequel vous pouvez déclarer de nouvelles méthodes.
- `T` conserve les opérations du type sous-jacent (ex. `+`, `<` si le type sous-jacent est `int64`, ou l'accès aux champs si le type sous-jacent est une `struct`).
- Exception importante pour les **constantes non typées** : une constante non typée (ex. `42`, `"abc"`) est assignable directement à `T` si elle est représentable par le type sous-jacent de `T`.

```go
type UserID int64
type OrderID int64

var uid UserID = 100 // OK : 100 est une constante non typée
var oid OrderID = 100

// uid = oid          // Erreur de compilation : cannot use oid (OrderID) as UserID
uid = UserID(oid)     // OK : conversion explicite (même type sous-jacent int64)
```

### 2.3. Alias de type : `type T = U`

Une déclaration `type T = U` ne crée **pas** de nouveau type : `T` et `U` désignent le **même type** pour le compilateur et à l'exécution (`reflect.TypeOf` retourne le même type).

Conséquences :
- Aucune conversion n'est nécessaire entre `T` et `U`.
- `T` possède exactement les mêmes méthodes que `U`.
- On **ne peut pas** déclarer de nouvelles méthodes sur `T` si `U` est défini dans un autre package (car `T` est `U`).

Exemples pré-déclarés dans la bibliothèque standard Go :
- `type byte = uint8`
- `type rune = int32`
- `type any = interface{}` (introduit en Go 1.18)

À partir de **Go 1.24**, les **alias de types génériques** (*parameterized type aliases*) sont également supportés par le langage, par exemple `type Set[T comparable] = map[T]struct{}`.

### 2.4. Tableau comparatif : `type T U` vs `type T = U`

| Critère | Définition de type (`type T U`) | Alias de type (`type T = U`) |
| :--- | :--- | :--- |
| Crée un nouveau type distinct ? | **Oui** | **Non** (même type que `U`) |
| Assignable sans conversion depuis `U` ? | Non (sauf si `U` est un type non nommé/littéral de même type sous-jacent) | **Oui**, dans les deux sens |
| Hérite des méthodes de `U` ? | **Non** | **Oui** (c'est le même type) |
| Peut recevoir de nouvelles méthodes ? | **Oui** (dans le même package) | Uniquement si `U` est défini dans le même package (ce qui ajoute la méthode à `U`) |
| Cas d'usage principal | Sûreté de typage métier, attacher des méthodes, implémenter des interfaces | Refactorisation progressive entre packages sans casser la compatibilité API |

### 2.5. Cas subtil : assignabilité entre un type défini et un type littéral (non nommé)

En Go, une valeur d'un **type non nommé** (littéral comme `[]string`, `map[string]int`, `struct{ X int }`) est assignable directement à un type défini ayant le même type sous-jacent, **sans conversion explicite**, et inversement :

```go
type Tags []string

var raw []string = []string{"go", "backend"}
var t Tags = raw // Compile ! []string est un type non nommé.
```

En revanche, si deux types sont tous les deux **nommés** (`type Tags []string` et `type Labels []string`), ils ne sont pas assignables l'un à l'autre sans conversion explicite `Labels(t)`.

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"time"
)

// 1. Définitions de types pour éviter toute confusion entre unités.
type Milliseconds int64
type Seconds int64

func (m Milliseconds) ToDuration() time.Duration {
	return time.Duration(m) * time.Millisecond
}

// 2. Définition de type sur une signature de fonction (pattern standard http.HandlerFunc).
type ValidatorFunc func(string) error

func (f ValidatorFunc) Validate(input string) error {
	return f(input)
}

// 3. Alias de type : utilisé pour exposer un type déplacé vers un autre package
// sans casser les appelants existants.
type LegacyTimeout = Milliseconds

func schedule(timeout Milliseconds) {
	fmt.Printf("Planifié pour %v\n", timeout.ToDuration())
}

func main() {
	var timeout Milliseconds = 250
	var legacy LegacyTimeout = 500 // exactement le même type que Milliseconds

	schedule(timeout)
	schedule(legacy) // aucune conversion nécessaire grâce à l'alias

	var s Seconds = 2
	// schedule(s) // Erreur de compilation : cannot use s (variable of type Seconds) as Milliseconds
	schedule(Milliseconds(s * 1000)) // conversion explicite sûre

	// Utilisation d'une fonction comme type portant une méthode
	nonEmpty := ValidatorFunc(func(v string) error {
		if v == "" {
			return fmt.Errorf("chaîne vide")
		}
		return nil
	})
	fmt.Println("Validation :", nonEmpty.Validate("ok"))
}
```

---

## 4. Pièges courants et compromis

### Piège 1 : croire que `type MyTime time.Time` conserve les méthodes de `time.Time`

Avec `type MyTime time.Time`, toutes les méthodes de `time.Time` (`Add`, `Format`, `IsZero`, etc.) **disparaissent** de `MyTime`.
- Si vous voulez conserver les méthodes de `time.Time` tout en en ajoutant d'autres, utilisez l'imbrication de struct (*struct embedding*) : `type MyTime struct { time.Time }`.
- Si vous voulez précisément *empêcher* l'accès direct aux méthodes de `time.Time` (par exemple pour restreindre son API ou contrôler la sérialisation JSON), `type MyTime time.Time` est alors le bon choix.

### Piège 2 : utiliser `type T = U` pour créer un « nouveau type métier »

Écrire `type UserID = int64` et `type OrderID = int64` n'offre **aucune** protection à la compilation : `UserID` et `OrderID` sont tous deux `int64`, donc `GetUser(orderID)` compile sans avertissement. Utilisez `type UserID int64` (sans `=`) dès que vous souhaitez une distinction de type.

### Piège 3 : multiplier les définitions de types pour tout

Créer un type défini pour chaque champ primitif (`type FirstName string`, `type LastName string`, `type Email string`) multiplie les conversions explicites dans toute l'application. Réservez les définitions de types aux valeurs qui :
- portent une **unité ou un domaine critique** où une inversion causerait un bug silencieux (`UserID` vs `OrgID`, `Cents` vs `Euros`, `time.Duration`) ;
- doivent **porter des méthodes** ou **satisfaire une interface** (`http.HandlerFunc`, `net/url.Values`).

---

## 5. Vérification

1. Quelle est la différence exacte entre `type Status int` et `type Status = int` en termes d'assignabilité et de méthodes ?
2. Si vous écrivez `type MyDuration time.Duration`, pouvez-vous appeler `MyDuration(10).String()` ? Pourquoi ?
3. **Mini-exercice** : déclarez `type Cents int64` avec une méthode `FormatEUR() string` retournant par exemple `"12.50 EUR"` pour `1250`. Vérifiez qu'un `int64` ne peut pas être passé directement à une fonction attendant `Cents`, alors qu'une constante entière `1250` le peut.

---

## 6. À retenir

- `type T U` (définition de type) crée un **nouveau type distinct** avec le même type sous-jacent que `U`, sans hériter des méthodes de `U`.
- `type T = U` (alias de type) crée un **synonyme exact** de `U` : même type, mêmes méthodes, aucune conversion.
- Utilisez `type T U` pour la sûreté métier (identifiants, unités) et pour attacher des méthodes à des types non-`struct`.
- Réservez `type T = U` à la compatibilité lors de refactorisations (déplacement de types entre packages) ou aux raccourcis de types complexes.

---

### Références fiables

- *The Go Programming Language Specification — Type declarations* — `go.dev/ref/spec#Type_declarations`
- *The Go Programming Language Specification — Assignability* — `go.dev/ref/spec#Assignability`
- *Codebase Refactoring (with help from Go)* — `go.dev/talks/2016/refactor.article`
- *Go 1.24 Release Notes — Generic type aliases* — `go.dev/doc/go1.24`

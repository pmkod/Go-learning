# 6.1. Méthodes et récepteurs (*receivers*)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

En Go, il n'existe pas de mot-clé `class`. Pour associer un comportement (une fonction) à un type de données précis, le langage propose les **méthodes** : une fonction déclarée avec un paramètre supplémentaire placé avant son nom, appelé **récepteur** (*receiver*).

Techniquement, une méthode n'est pas un mécanisme magique : à la compilation, une méthode `func (r T) M(a int)` est équivalente à une fonction ordinaire qui reçoit `r` comme premier paramètre implicite. L'intérêt d'utiliser une méthode plutôt qu'une fonction libre est double :
1. Exprimer clairement qu'une opération appartient à un type précis (`u.Validate()` plutôt que `ValidateUser(u)`).
2. Permettre au type de **satisfaire des interfaces** (point `6.4`), ce qu'une fonction libre ne peut pas faire.

---

## 2. Explication structurée

### 2.1. Syntaxe d'une méthode

Une déclaration de méthode ajoute une liste de récepteur (toujours un seul paramètre) entre le mot-clé `func` et le nom de la méthode :

```go
func (receiverName ReceiverType) MethodName(params...) (returns...) {
    // corps de la méthode
}
```

Le récepteur peut être :
- un **type valeur** (`T`) : la méthode reçoit une copie de la valeur ;
- un **type pointeur** (`*T`) : la méthode reçoit l'adresse mémoire de la valeur et peut modifier son état.

### 2.2. Types autorisés comme récepteurs

Contrairement à de nombreux langages orientés objet où les méthodes sont réservées aux classes/structs, Go permet d'attacher des méthodes à **n'importe quel type défini** (*defined type*) déclaré dans le **même package**, y compris des types basés sur des entiers, des slices, des maps ou des fonctions.

Trois restrictions strictes de la spécification Go s'appliquent :

| Règle | Autorisé ? | Raison technique |
| :--- | :--- | :--- |
| Type défini dans le même package (`type Celsius float64`) | Oui | Le compilateur contrôle l'ensemble des méthodes du type dans un seul package. |
| Type défini dans un autre package (ex. `time.Time`, `int`) | Non | Interdit le *monkey-patching* et garantit que l'ensemble de méthodes d'un type ne dépend pas des imports. |
| Type de base qui est déjà un pointeur (`type P *int`) | Non | Évite l'ambiguïté entre `P` et `*P` lors de la résolution des appels. |
| Type de base qui est une interface | Non | Une interface définit déjà son propre ensemble de méthodes. |

Si vous souhaitez ajouter des méthodes à un type issu d'un autre package, vous devez créer un nouveau type défini localement (par exemple `type MyTime time.Time`) ou l'imbriquer dans une `struct`.

### 2.3. Conventions de nommage du récepteur

Les conventions officielles Go (*Effective Go* et *Go Code Review Comments*) sont strictes :
- Utilisez un identifiant court de **1 à 2 lettres**, dérivé du nom du type (ex. `c` pour `Client`, `r` pour `Reader`, `sb` pour `StringBuilder`).
- Utilisez le **même nom de récepteur** sur toutes les méthodes d'un même type pour préserver la cohérence lors de la lecture et du refactoring.
- **N'utilisez jamais `this` ou `self`** : le récepteur est un paramètre Go ordinaire, pas un mot-clé du langage.
- Si le corps de la méthode n'utilise pas la valeur du récepteur, omettez son nom : `func (MyType) Version() int`.

### 2.4. *Method values* et *method expressions*

En Go, les méthodes sont des valeurs de première classe manipulables comme des fonctions sous deux formes :

1. **Method value** (`instance.Method`) : lie le récepteur à une instance précise. La signature résultante ne contient plus le récepteur.
2. **Method expression** (`Type.Method` ou `(*Type).Method`) : ne lie aucune instance. La signature résultante expose le récepteur comme **premier paramètre explicite**.

```go
type Counter struct {
    n int
}

func (c *Counter) Add(delta int) {
    c.n += delta
}

// 1. Method value : le récepteur (&cnt) est capturé
cnt := Counter{n: 10}
addToCnt := cnt.Add      // type : func(int)
addToCnt(5)              // cnt.n vaut maintenant 15

// 2. Method expression : le récepteur est passé en premier argument
addExpr := (*Counter).Add // type : func(*Counter, int)
addExpr(&cnt, 3)          // cnt.n vaut maintenant 18
```

### 2.5. Appeler une méthode sur un récepteur pointeur `nil`

En Go, invoquer une méthode sur un pointeur `nil` **ne provoque pas automatiquement de `panic`**, à condition que le corps de la méthode vérifie `r == nil` et ne déréférence pas ce pointeur.

C'est une propriété fondamentale du modèle de Go : le récepteur est un simple paramètre transmis à la fonction. Si l'appelant passe `(*Node)(nil)`, la méthode s'exécute normalement avec `n == nil`. C'est très utile pour rendre la valeur zéro d'un pointeur exploitable (arbres, listes chaînées, configurations optionnelles).

---

## 3. Pratique / Code

Voici un exemple compilable illustrant les méthodes sur une `struct`, sur un type défini non-`struct`, un récepteur pointeur `nil`, ainsi qu'une *method value* et une *method expression*.

```go
package main

import (
	"fmt"
	"strings"
)

// Type défini sur un type primitif : on peut lui attacher des méthodes.
type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
	return float64(c)*9/5 + 32
}

// Liste chaînée simple illustrant un récepteur pointeur nil sûr.
type IntNode struct {
	Value int
	Next  *IntNode
}

// Sum gère explicitement le cas n == nil : la valeur zéro (*IntNode)(nil) est valide.
func (n *IntNode) Sum() int {
	if n == nil {
		return 0
	}
	return n.Value + n.Next.Sum()
}

// Format applique une fonction de transformation à une chaîne.
type PrefixFormatter struct {
	Prefix string
}

func (p PrefixFormatter) Format(msg string) string {
	return p.Prefix + ": " + strings.TrimSpace(msg)
}

func applyAll(items []string, fn func(string) string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = fn(s)
	}
	return out
}

func main() {
	temp := Celsius(20)
	fmt.Printf("%.1f°C = %.1f°F\n", temp, temp.ToFahrenheit())

	var emptyList *IntNode
	list := &IntNode{Value: 10, Next: &IntNode{Value: 25}}
	fmt.Println("Somme liste nil :", emptyList.Sum()) // 0, pas de panic
	fmt.Println("Somme liste     :", list.Sum())      // 35

	// Method value passée comme callback func(string) string
	fmttr := PrefixFormatter{Prefix: "INFO"}
	logs := applyAll([]string{" démarrage ", " prêt "}, fmttr.Format)
	fmt.Println(logs)

	// Method expression : le récepteur devient le premier argument
	formatFn := PrefixFormatter.Format
	fmt.Println(formatFn(fmttr, "arrêt"))
}
```

---

## 4. Pièges courants et compromis

### Piège 1 : oublier qu'un récepteur valeur reçoit une copie dans une *method value*

Lorsque vous créez une *method value* sur un récepteur valeur (`fn := s.Method`), Go **copie la valeur de `s` au moment où la *method value* est créée**, pas au moment où elle est appelée. Les modifications ultérieures de `s` ne seront pas visibles dans `fn`.

```go
p := PrefixFormatter{Prefix: "V1"}
fn := p.Format // copie p avec Prefix == "V1"
p.Prefix = "V2"
fmt.Println(fn("test")) // affiche "V1: test", et non "V2: test"
```

### Piège 2 : déréférencer un récepteur pointeur `nil` sans garde

Autoriser les appels sur `nil` est utile uniquement si la méthode vérifie `if r == nil`. Si une méthode sur `*T` accède directement à `r.Field`, un appel sur un pointeur `nil` déclenchera un `panic: runtime error: invalid memory address or nil pointer dereference`. Ne supportez `nil` que lorsque cela a un sens métier clair, et documentez-le dans le commentaire de la méthode.

### Piège 3 : attacher des méthodes inutiles au lieu d'écrire une fonction

En Go, tout n'a pas besoin d'être une méthode. Si une fonction opère sur plusieurs types indépendants ou n'a pas d'état principal clair (par exemple une fonction utilitaire pure `Min(a, b int) int`), une fonction de package est plus simple et plus idiomatique.

---

## 5. Vérification

1. Pourquoi est-il interdit en Go de déclarer `func (s string) Reverse() string` dans votre propre package ? Comment contourner proprement cette limite si besoin ?
2. Quelle est la différence exacte de signature entre la *method value* `p.Format` et la *method expression* `PrefixFormatter.Format` ?
3. **Mini-exercice** : définissez un type `type DurationMs int64` avec une méthode `Seconds() float64` et une méthode `(d *DurationMs) Add(delta DurationMs)`. Testez ensuite l'appel de `Add` via une *method expression* `(*DurationMs).Add`.

---

## 6. À retenir

- Une méthode est une fonction associée à un type défini du même package via un **récepteur** (`T` ou `*T`).
- N'importe quel type défini localement (sauf un type défini sur un pointeur ou une interface) peut posséder des méthodes, pas seulement les `struct`.
- Nommez le récepteur de façon courte (1 à 2 lettres) et uniforme sur toutes les méthodes du type ; n'utilisez pas `this` ni `self`.
- Les *method values* capturent une instance ; les *method expressions* exposent le récepteur comme premier paramètre.
- Un récepteur pointeur `nil` est légal en Go tant que la méthode gère `r == nil` sans déréférencement.

---

### Références fiables

- *The Go Programming Language Specification — Method declarations* — `go.dev/ref/spec#Method_declarations`
- *The Go Programming Language Specification — Method values & Method expressions* — `go.dev/ref/spec#Method_values`
- *Effective Go — Methods* — `go.dev/doc/effective_go#methods`
- *Go Code Review Comments — Receiver Names* — `go.dev/wiki/CodeReviewComments#receiver-names`
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, chapitre 6 (*Methods*).

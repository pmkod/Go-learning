# 6.8. Représentation interne d'une interface et piège de l'interface non-`nil` contenant un pointeur `nil`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.8` (`sources/table_of_contents.md`)

---

## 1. Intuition

L'un des bugs les plus fréquents en Go — y compris chez des développeurs expérimentés — consiste à retourner un pointeur `nil` d'un type d'erreur personnalisé dans une fonction qui retourne `error`, puis à constater que `if err != nil` s'évalue à **`true`**.

Ce comportement n'est pas une bizarrerie arbitraire : il découle directement de la **représentation mémoire en deux mots** d'une valeur d'interface dans le runtime Go : un pointeur vers la description du **type dynamique** et un pointeur vers la **valeur dynamique**. Une interface n'est égale à `nil` que si **ces deux composantes** sont nulles.

---

## 2. Explication structurée

### 2.1. Représentation mémoire dans le runtime Go (`eface` et `iface`)

Sur architecture 64 bits, toute variable de type interface occupe exactement **16 octets** (2 mots machine de 8 octets). Dans le package `runtime` de Go (`src/runtime/runtime2.go`), il existe deux structures internes selon que l'interface est vide ou non :

1. **Interface vide (`any` / `interface{}`) — structure `eface`** :
   ```text
   +---------------------+---------------------+
   |  _type (*_type)     |  data (unsafe.Ptr)  |   16 octets (64-bit)
   +---------------------+---------------------+
   ```
   - `_type` : pointeur vers le descripteur du type concret stocké (taille, alignement, nom, méthode d'égalité, etc.).
   - `data` : pointeur vers la donnée stockée (ou copie allouée sur le tas).

2. **Interface non vide (ex. `error`, `io.Reader`) — structure `iface`** :
   ```text
   +---------------------+---------------------+
   |  tab (*itab)        |  data (unsafe.Ptr)  |   16 octets (64-bit)
   +---------------------+---------------------+
            |
            v
   +-------------------------------------------+
   | itab (mis en cache par le runtime)        |
   |  - inter  : *interfacetype (ex. error)    |
   |  - _type  : *_type (ex. *ValidationError) |
   |  - hash   : uint32 (copie du hash type)   |
   |  - fun    : [1]uintptr (table des         |
   |             adresses des méthodes)        |
   +-------------------------------------------+
   ```
   - `tab` (`*itab`) : table d'interface reliant le type interface attendu au type concret, et contenant les adresses des fonctions correspondant aux méthodes de l'interface. C'est ce tableau `fun` qui permet le **dispatch dynamique** en temps constant $O(1)$ lors d'un appel `r.Read(p)`.
   - `data` : pointeur vers la valeur concrète.

### 2.2. Règle exacte de comparaison avec `nil`

La spécification Go définit :

> Une valeur d'interface est égale à `nil` **si et seulement si son type dynamique est `nil` ET sa valeur dynamique est `nil`**.

Comparons les deux états en mémoire :

| État de `var err error` | `tab` (type dynamique) | `data` (valeur dynamique) | `err == nil` |
| :--- | :--- | :--- | :--- |
| `var err error = nil` | `nil` | `nil` | **`true`** |
| `var e *MyError = nil`<br>`var err error = e` | `*itab(error, *MyError)` (non-`nil` !) | `nil` | **`false`** |

Dans le second cas, l'interface contient bien un type dynamique connu (`*MyError`) associé à une valeur pointeur `nil` — on parle couramment de ***typed `nil`*** (`nil` typé). Comme `tab != nil`, la comparaison `err == nil` retourne **`false`**.

De plus, si `(*MyError).Error()` ne gère pas `e == nil`, appeler `err.Error()` après `if err != nil` provoquera un `panic` par déréférencement de pointeur `nil` !

### 2.3. Pourquoi Go fonctionne ainsi ?

Parce qu'une méthode sur un récepteur pointeur `nil` est **valide en Go** (point `6.1`). Si un type `*Buffer` ou `*MyError` possède des méthodes qui savent traiter un récepteur `nil`, stocker `(*Buffer)(nil)` dans une interface conserve son type dynamique afin que le dispatch dynamique puisse toujours appeler `(*Buffer).Read(...)` avec un récepteur `nil`. Si l'assignation effaçait le type dynamique, ce comportement serait impossible.

### 2.4. Comparaison (`==`) entre deux interfaces et risque de `panic`

Deux valeurs d'interface `a` et `b` peuvent être comparées avec `a == b` :
- Si les deux sont `nil` → `true`.
- Si leurs types dynamiques diffèrent → `false`.
- Si elles ont le **même type dynamique** :
  - Si ce type est **comparable** (`int`, `string`, pointeur, struct de champs comparables) → compare leurs valeurs dynamiques.
  - Si ce type est **non comparable** (`slice`, `map`, `func`, ou struct contenant un champ non comparable) → **`panic: runtime error: comparing uncomparable type`** !

### 2.5. Coût mémoire et *escape analysis* (boxing)

Stocker une valeur concrète (comme un `int` ou une `struct`) dans une interface oblige généralement le compilateur à allouer une copie de cette valeur sur le tas (*heap*) afin que le champ `data` de `eface`/`iface` puisse pointer vers une adresse valide (*boxing*). Exceptions où le runtime/compilateur évite l'allocation :
- valeurs qui sont déjà des pointeurs (`*T`) ;
- petites constantes entières statiques (`0`..`255`) ou chaînes/données en lecture seule (table `staticuint64s` dans le runtime) ;
- cas où le compilateur prouve par *escape analysis* que la valeur d'interface ne s'échappe pas de la fonction courante.

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) (`typed_nil.go` et `typed_nil_test.go`).

Extrait illustrant le bug classique du *typed `nil`* et les deux façons propres de l'éviter :

```go
package typednil

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("champ %s invalide : %s", e.Field, e.Message)
}

// ValidateBroken illustre le piège classique :
// elle déclare une variable locale de type concret *ValidationError,
// puis la retourne comme type interface error.
func ValidateBroken(name string) error {
	var err *ValidationError // valeur zéro : (*ValidationError)(nil)
	if name == "" {
		err = &ValidationError{Field: "name", Message: "obligatoire"}
	}
	// BUG quand name != "" :
	// err est (*ValidationError)(nil), donc l'interface retournée a :
	//   tab = *itab(error, *ValidationError), data = nil
	// => l'appelant observera (err != nil) == true !
	return err
}

// ValidateFixed évite le piège :
// 1. retourner littéralement nil quand il n'y a pas d'erreur, ou
// 2. déclarer la variable locale directement avec le type interface error.
func ValidateFixed(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "obligatoire"}
	}
	return nil // interface véritablement nil : (tab = nil, data = nil)
}
```

Pour exécuter les tests de l'exercice :

```bash
cd exercises
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

### Piège 1 : déclarer `var err *MyError` dans une fonction retournant `error`

C'est la cause numéro 1 de ce bug. **Règle absolue** : dans une fonction dont le type de retour est `error`, déclarez toujours votre variable d'erreur de type `error` (jamais `*MyError`), et retournez explicitement `return nil` sur le chemin nominal.

### Piège 2 : passer un pointeur `nil` typé à une fonction prenant une interface optionnelle

```go
func WriteReport(w io.Writer) error {
    if w == nil {
        return nil // garde supposée ignorer l'absence de Writer
    }
    _, err := w.Write([]byte("rapport"))
    return err
}

var buf *bytes.Buffer // nil
_ = WriteReport(buf)  // BUG : w != nil (type dynamique *bytes.Buffer, data = nil) -> PANIC dans buf.Write !
```

**Solution** : côté appelant, ne passez `buf` que s'il est non-`nil` ; sinon passez explicitement `nil` (ou `io.Discard`).

### Piège 3 : comparer deux variables `any` contenant des slices ou des maps

```go
var a any = []int{1, 2}
var b any = []int{1, 2}
_ = (a == b) // PANIC à l'exécution : comparing uncomparable type []int
```

Utilisez `reflect.DeepEqual` (ou des comparaisons typées comme `slices.Equal` / `maps.Equal`) si les types dynamiques peuvent ne pas être comparables.

---

## 5. Vérification

1. De quels deux champs se compose une valeur d'interface non vide (`iface`) dans le runtime Go ? Quelle est sa taille sur une architecture 64 bits ?
2. Si `var p *bytes.Buffer = nil` et `var w io.Writer = p`, que vaut `w == nil` ? Expliquez précisément pourquoi en termes de `tab` et `data`.
3. Que se passe-t-il à l'exécution lors de `a == b` si `a` et `b` sont deux variables `any` contenant chacune un `map[string]int` ?
4. **Mini-exercice** : exécutez `go test -v -race ./...` dans [`exercises/`](./exercises/) et inspectez la différence entre `ValidateBroken` et `ValidateFixed` ainsi que le test démontrant le `panic` sur comparaison de types non comparables dans `any`.

---

## 6. À retenir

- Une valeur d'interface en Go est une paire de 2 mots (16 octets en 64 bits) : `(_type, data)` pour `any` (`eface`) ou `(tab *itab, data)` pour une interface avec méthodes (`iface`).
- Une interface est `nil` **uniquement si son type dynamique ET sa valeur dynamique sont tous deux `nil`**.
- Un pointeur `nil` assigné à une interface produit une interface **non-`nil`** (*typed `nil`*).
- Dans une fonction retournant `error`, utilisez toujours `var err error` et `return nil` — jamais `var err *MyError` retourné directement.
- Comparer deux interfaces ayant le même type dynamique non comparable (`slice`, `map`, `func`) provoque un `panic` à l'exécution.

---

### Références fiables

- *Go FAQ — Why is my nil error value not equal to nil?* — `go.dev/doc/faq#nil_error`
- *The Go Programming Language Specification — Comparison operators* — `go.dev/ref/spec#Comparison_operators`
- Russ Cox, *Go Data Structures: Interfaces* — `research.swtch.com/interfaces`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, erreur #7 (*Returning interfaces*) et erreur #49 / #50 sur `nil` et interfaces.

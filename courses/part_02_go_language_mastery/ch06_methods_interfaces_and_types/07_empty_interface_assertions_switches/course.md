# 6.7. Interface vide (`any` / `interface{}`), *type assertions* et *type switches*

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

Certaines fonctions doivent accepter des valeurs dont le type concret n'est pas connu à l'avance et qui ne partagent aucune méthode commune (par exemple `fmt.Println`, `encoding/json.Marshal`, ou des données JSON dynamiques).

En Go, une interface sans aucune méthode — notée **`interface{}`** ou son alias pré-déclaré **`any`** (introduit en Go 1.18 : `type any = interface{}`) — est satisfaite par **absolument tous les types** du langage. Pour retrouver ensuite le type concret (ou une autre interface) stocké dans une interface, Go fournit deux constructions vérifiées à l'exécution : la ***type assertion*** et le ***type switch***.

---

## 2. Explication structurée

### 2.1. `any` et `interface{}`

Dans la bibliothèque standard (`builtin`), `any` est défini exactement comme :

```go
type any = interface{}
```

Il n'y a **aucune différence** entre `any` et `interface{}` à la compilation ni à l'exécution. En Go moderne (1.18+), `any` est privilégié pour sa lisibilité.

**Point crucial** : `any` n'est **pas** un type dynamique universel permettant d'effectuer des opérations arbitraires (`a + b` ne compile pas si `a` et `b` sont de type `any`). `any` ne garantit aucune méthode : pour exploiter la valeur qu'il contient, il faut d'abord en extraire un type plus précis (ou utiliser la réflexion via `reflect`).

### 2.2. *Type assertion* : `x.(T)`

Étant donnée une variable `x` de type **interface** (vide ou non vide), une *type assertion* vérifie à l'exécution la valeur concrète stockée dans `x` :

1. **Forme sûre (*comma ok*, recommandée)** :
   ```go
   v, ok := x.(T)
   ```
   - Si `T` est un **type concret** : `ok` vaut `true` si le type dynamique de `x` est exactement `T` ; `v` reçoit la valeur de type `T`. Sinon, `ok` vaut `false` et `v` reçoit la valeur zéro de `T` (aucun `panic`).
   - Si `T` est un **type interface** : `ok` vaut `true` si le type dynamique de `x` satisfait l'interface `T` ; `v` a le type interface `T`. Sinon, `ok` vaut `false` et `v` vaut `nil`.

2. **Forme non vérifiée (dangereuse)** :
   ```go
   v := x.(T)
   ```
   Si `x` est `nil` ou ne contient pas une valeur compatible avec `T`, le programme déclenche un **`panic: interface conversion`** à l'exécution. N'utilisez cette forme que si un invariant garanti par le code environnant rend l'échec impossible.

**Remarque sur les assertions interface → interface** : les *type assertions* ne servent pas qu'à `any`. La bibliothèque standard les utilise fréquemment pour détecter une capacité optionnelle sur une interface déjà typée :
```go
// Exemple réel inspiré de io.WriteString :
if sw, ok := w.(io.StringWriter); ok {
    return sw.WriteString(s) // chemin optimisé sans allouer []byte(s)
}
return w.Write([]byte(s))
```

### 2.3. *Type switch* : `switch v := x.(type)`

Lorsque vous devez traiter plusieurs types possibles à partir d'une valeur d'interface `x`, utilisez un *type switch* :

```go
switch v := x.(type) {
case nil:
    // x est une interface nil (type dynamique nil et valeur nil)
case int:
    // ici, v a le type concret int
case string:
    // ici, v a le type concret string
case fmt.Stringer:
    // ici, v a le type interface fmt.Stringer
case float32, float64:
    // ATTENTION : dans un case multi-types, v conserve le type de x (l'interface) !
default:
    // aucun cas précédent n'a correspondu ; v a le type de x
}
```

Règles importantes du *type switch* :
- L'expression `x.(type)` n'est autorisée **que** dans l'en-tête d'un `switch`.
- Les cas sont évalués **dans l'ordre d'écriture** : placez les types concrets ou interfaces les plus spécifiques **avant** les interfaces plus générales (par exemple `case *os.File` avant `case io.Reader`).
- `fallthrough` est **interdit** dans un *type switch*.
- Dans une clause `case T1, T2:` regroupant plusieurs types, la variable `v` garde le **type interface d'origine `x`** (le compilateur ne pouvant pas lui attribuer deux types concrets simultanément).

### 2.4. Quand éviter `any`

Rob Pike résume la discipline attendue en Go : ***« `interface{}` says nothing »*** (*`any` ne dit rien*).
Avant d'utiliser `any`, vérifiez toujours si l'une des trois alternatives suivantes est plus adaptée :

| Besoin réel | Mauvais choix | Meilleur choix en Go |
| :--- | :--- | :--- |
| Accepter plusieurs types partageant un comportement | `any` + *type switch* | Une **interface ciblée** (ex. `io.Reader`, `fmt.Stringer`) |
| Écrire un conteneur ou algorithme réutilisable sur plusieurs types | `any` + *type assertions* | Les **génériques** (`[T any]`, `[T comparable]`, Chapitre 8) |
| Données structurées avec schéma connu (JSON, config) | `map[string]any` | Une **`struct` typée** avec *struct tags* |
| Données véritablement hétérogènes ou formatage générique | — | `any` est légitime (`fmt.Printf`, `slog.Any`, JSON arbitraire) |

---

## 3. Pratique / Code

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
)

// FormatValue convertit une valeur arbitraire en représentation lisible via un type switch.
func FormatValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "<nil>"
	case string:
		return fmt.Sprintf("%q", x)
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	case fmt.Stringer:
		return x.String()
	case float32, float64:
		// Ici x est encore de type any (cas multi-types).
		return fmt.Sprintf("float(%v)", x)
	default:
		return fmt.Sprintf("type inconnu (%T)", x)
	}
}

// WriteOptimized illustre une type assertion d'interface à interface
// pour exploiter une optimisation optionnelle (io.StringWriter).
func WriteOptimized(w io.Writer, s string) (int, error) {
	if sw, ok := w.(io.StringWriter); ok {
		return sw.WriteString(s)
	}
	return w.Write([]byte(s))
}

func main() {
	values := []any{nil, "go", 42, true, 3.14, []int{1, 2}}
	for _, val := range values {
		fmt.Println(FormatValue(val))
	}

	var buf bytes.Buffer // *bytes.Buffer implémente io.Writer ET io.StringWriter
	n, err := WriteOptimized(&buf, "bonjour")
	fmt.Printf("Écrit %d octets (%v) : %q\n", n, err, buf.String())

	// Type assertion sûre (comma ok)
	var raw any = "texte"
	if s, ok := raw.(string); ok {
		fmt.Println("Longueur :", len(s))
	}
	if _, ok := raw.(int); !ok {
		fmt.Println("raw n'est pas un int (pas de panic)")
	}
}
```

---

## 4. Pièges courants et compromis

### Piège 1 : oublier la forme `v, ok` sur une *type assertion*

```go
var x any = "42"
n := x.(int) // PANIC à l'exécution : interface conversion: interface {} is string, not int
```

Même si le code semble sûr aujourd'hui, un changement chez un appelant peut introduire un autre type. Utilisez quasi systématiquement `v, ok := x.(T)` et retournez une erreur explicite si `!ok`.

### Piège 2 : croire que `[]T` est assignable à `[]any`

En Go, même si chaque élément `T` satisfait `any`, une slice `[]string` **n'est pas** assignable à `[]any`.
Pourquoi ? Parce que la disposition mémoire est différente : un `string` fait 16 octets (pointeur + longueur), tandis qu'une valeur d'interface `any` fait 16 octets structurés en paire `(_type, data)`. Convertir `[]string` en `[]any` exigerait de réallouer et recopier chaque élément en $O(n)$, ce que Go refuse de faire implicitement. Vous devez écrire une boucle explicite (ou utiliser un paramètre générique `[]T`).

### Piège 3 : vérifier des erreurs avec une *type assertion* au lieu de `errors.As`

```go
// Fragile : échoue si l'erreur a été encapsulée avec fmt.Errorf("...: %w", err)
if pathErr, ok := err.(*os.PathError); ok { ... }

// Idiomatique (voir Chapitre 7) : traverse toute la chaîne d'erreurs wrappées
var pathErr *os.PathError
if errors.As(err, &pathErr) { ... }
```

---

## 5. Vérification

1. Quelle est la différence entre `any` et `interface{}` en Go ?
2. Dans un *type switch*, quel est le type statique de `v` dans la branche `case int, int64:` ?
3. Pourquoi ne peut-on pas passer une `[]int` à une fonction dont la signature est `func PrintAll(items []any)` ?
4. **Mini-exercice** : écrivez une fonction `ToInt64(v any) (int64, bool)` utilisant un *type switch* qui accepte `int`, `int32`, `int64` et `uint32` et retourne `(0, false)` pour tout autre type (y compris `nil`).

---

## 6. À retenir

- `any` est un alias exact de `interface{}` satisfait par tous les types, mais il n'expose aucune méthode.
- Utilisez la *type assertion* sûre `v, ok := x.(T)` pour éviter les `panic` à l'exécution ; elle fonctionne aussi d'une interface vers une autre interface pour détecter des capacités optionnelles (`io.StringWriter`).
- Utilisez `switch v := x.(type)` pour aiguiller proprement sur plusieurs types possibles (en plaçant les cas spécifiques avant les interfaces générales).
- Préférez les interfaces comportementales ou les génériques (`[T any]`) à `any` chaque fois que le contrat ou le typage statique peut être exprimé à la compilation.

---

### Références fiables

- *The Go Programming Language Specification — Type assertions* — `go.dev/ref/spec#Type_assertions`
- *The Go Programming Language Specification — Type switches* — `go.dev/ref/spec#Type_switches`
- *Effective Go — Interface conversions and type assertions* — `go.dev/doc/effective_go#interface_conversions`
- *Go FAQ — Why can't I convert a `[]T` to an `[]interface{}`?* — `go.dev/doc/faq#convert_slice_of_interface`

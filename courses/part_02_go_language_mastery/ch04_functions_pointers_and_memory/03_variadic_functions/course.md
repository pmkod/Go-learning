# 4.3. Fonctions variadiques (`...T`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Certaines opérations acceptent naturellement un nombre variable d'arguments de même type : calculer la somme de 2, 5 ou 100 entiers, formater un message avec un nombre quelconque de valeurs (`fmt.Printf`), ou concaténer des chemins (`filepath.Join`). Sans mécanisme dédié, l'appelant devrait systématiquement construire une slice explicite (`sum([]int{1, 2, 3})`).

Go résout ce besoin avec les **fonctions variadiques** : le dernier paramètre peut être préfixé par `...T`, ce qui autorise l'appelant à passer zéro, un ou plusieurs arguments de type `T`, ou à déplier une slice existante avec `s...`.

---

## 2. Explication structurée

### 2.1. Déclaration et représentation interne

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

Fonctionnement exact selon la spécification Go :
- **Position unique** : seul le **dernier** paramètre d'une fonction peut être variadique. Une fonction ne peut pas avoir deux paramètres variadiques.
- **Type interne** : à l'intérieur du corps de la fonction, `nums` est une **slice ordinaire** de type `[]int`. On peut donc lui appliquer `len(nums)`, `for range`, l'indexation `nums[i]`, etc.
- **Type de la fonction** : en revanche, le type de la fonction `sum` est `func(...int) int`, qui est **distinct** de `func([]int) int` (ils ne sont pas assignables l'un à l'autre).

### 2.2. Les trois formes d'appel et ce que fait le compilateur

| Appel | Ce que reçoit `nums` dans la fonction | Allocation d'un tableau sous-jacent ? |
| :--- | :--- | :--- |
| `sum()` | `nil` (slice `[]int` de longueur 0) | Non |
| `sum(1, 2, 3)` | Nouvelle slice `[]int{1, 2, 3}` créée par le compilateur | Oui (sur la pile ou le tas selon l'analyse d'échappement) |
| `sum(slice...)` | **La même slice** `slice` passée directement (même tableau sous-jacent) | Non (aucune copie des éléments) |

L'opérateur de dépliage `...` (*unpacking*) à l'appel permet de transmettre une slice existante à une fonction variadique sans recopier ses éléments :

```go
values := []int{10, 20, 30}
total := sum(values...)
```

**Important** : lorsqu'on passe `slice...`, il est interdit d'ajouter d'autres arguments individuels pour le même paramètre variadique (`sum(1, values...)` ne compile pas). En revanche, les paramètres fixes précédents restent normaux : `fmt.Printf("%d %d", args...)`.

### 2.3. Variadique hétérogène avec `...any`

Comme `any` (alias de `interface{}`) accepte toute valeur, une fonction comme `fmt.Println(a ...any)` peut recevoir des arguments de types différents (`fmt.Println("id=", 42, true)`). Le compilateur encapsule chaque argument dans une valeur d'interface `any` dans la slice construite pour l'appel.

### 2.4. Imposer « au moins un argument »

Un paramètre variadique accepte 0 argument. Si votre fonction exige au moins une valeur (par exemple un calcul de maximum), déclarez un premier paramètre fixe suivi du paramètre variadique :

```go
func maxInt(first int, rest ...int) int {
    m := first
    for _, v := range rest {
        if v > m {
            m = v
        }
    }
    return m
}
```

Le compilateur garantit ainsi dès la compilation qu'au moins un `int` est fourni : `maxInt()` est rejeté à la compilation.

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"strings"
)

// joinNonEmpty concatène les chaînes non vides avec un séparateur.
func joinNonEmpty(sep string, parts ...string) string {
	filtered := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			filtered = append(filtered, p)
		}
	}
	return strings.Join(filtered, sep)
}

// scaleInPlace multiplie chaque élément par factor.
// Démonstration : si l'appelant passe slice..., le tableau sous-jacent est partagé.
func scaleInPlace(factor int, nums ...int) {
	for i := range nums {
		nums[i] *= factor
	}
}

func main() {
	fmt.Println("0 arg  :", joinNonEmpty(","))
	fmt.Println("3 args :", joinNonEmpty("-", "api", "", "v1", "users"))

	tags := []string{"go", "", "backend"}
	fmt.Println("slice  :", joinNonEmpty("/", tags...))

	data := []int{2, 4, 6}
	scaleInPlace(10, data...)
	fmt.Println("data après scaleInPlace(10, data...) :", data) // [20 40 60]
}
```

Sortie attendue :

```text
0 arg  : 
3 args : api-v1-users
slice  : go/backend
data après scaleInPlace(10, data...) : [20 40 60]
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Muter le paramètre variadique lorsqu'une slice a été dépliée (`s...`)** : lors de `f(s...)`, Go ne copie pas le tableau sous-jacent de `s`. Si `f` modifie `nums[i]`, elle modifie directement la slice de l'appelant (comme démontré avec `scaleInPlace`). Une fonction variadique ne doit pas muter sa slice d'entrée sauf si c'est son contrat explicite.
2. **Oublier `...` lors du relais vers une autre fonction variadique** :
   ```go
   func logInfo(args ...any) {
       fmt.Println(args)    // PIÈGE : affiche une seule slice [a b c]
       fmt.Println(args...) // CORRECT : transmet chaque élément séparément
   }
   ```
3. **Passer une `[]int` à une fonction `func(...any)`** : `[]int` n'est pas convertible en `[]any` en Go (leurs représentations mémoire diffèrent). `var s []int; fmt.Println(s...)` ne compile pas.
4. **Confondre `func(...T)` et `func([]T)`** : ce sont deux types de fonctions distincts. Si une interface ou un callback attend `func([]int) int`, vous ne pouvez pas lui passer directement `sum` de type `func(...int) int`.

### Compromis d'ingénierie

- **Variadique vs slice explicite (`[]T`)** : privilégiez `...T` quand l'appelant passe généralement quelques valeurs littérales ou optionnelles (ex. `NewServer(addr, WithTimeout(5*time.Second), WithLogger(l))`). Privilégiez `[]T` quand les données proviennent presque toujours d'une slice déjà construite ou que la fonction attend plusieurs collections.
- **Coût mémoire** : passer `f(a, b, c)` dans une boucle chaude peut allouer une petite slice sur le tas si le paramètre s'échappe (par exemple s'il est passé à `fmt.Printf` ou stocké dans une structure). Sur un chemin critique, vérifiez les allocations avec `-gcflags="-m"` ou un benchmark (`go test -bench -benchmem`).

---

## 5. Vérification

1. **Question 1** : Quelle est la valeur de `nums` (et `len(nums)`) dans `func f(nums ...int)` lorsqu'on appelle `f()` sans argument ?
2. **Question 2** : Pourquoi le code suivant affiche-t-il `[[1 2]]` au lieu de `1 2` ? Comment le corriger ?
   ```go
   func debug(items ...any) {
       fmt.Println(items)
   }
   ```
3. **Mini-exercice** : Écrivez une fonction `average(first float64, rest ...float64) float64` qui garantit à la compilation qu'au moins un nombre est passé, et retourne la moyenne arithmétique de tous les arguments. Testez-la avec un seul argument, plusieurs arguments, puis avec une slice `[]float64` dépliée.

---

## 6. À retenir

- Seul le dernier paramètre d'une fonction peut être variadique (`...T`) ; dans le corps de la fonction, il a le type `[]T`.
- Appeler sans argument passe une slice `nil` ; appeler avec `s...` transmet directement la slice existante **sans copier son tableau sous-jacent**.
- Pour imposer au moins un argument dès la compilation, combinez un paramètre fixe et un paramètre variadique (`first T, rest ...T`).
- Pensez à relayer les arguments avec `args...` (et non `args`) lors d'un appel en cascade vers une autre fonction variadique.

### Références fiables

- *The Go Programming Language Specification* — [Passing arguments to `...` parameters](https://go.dev/ref/spec#Passing_arguments_to_..._parameters)
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 5 (§5.7 *Variadic Functions*)
- Jon Bodner, *Learning Go* (2nd ed.), Chapitre 5 (*Functions*)

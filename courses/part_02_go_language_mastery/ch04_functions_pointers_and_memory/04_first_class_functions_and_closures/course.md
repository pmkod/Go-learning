# 4.4. Fonctions comme valeurs de première classe, fonctions anonymes et closures

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

En Go, une fonction n'est pas seulement un bloc de code figé que l'on appelle par son nom : c'est une **valeur de première classe** (*first-class value*), au même titre qu'un `int` ou une `string`. On peut la stocker dans une variable, la passer en argument à une autre fonction, la retourner comme résultat ou la ranger dans une slice ou une map.

Lorsqu'une fonction anonyme référence des variables définies dans sa portée englobante, elle forme une **closure** (fermeture) : la fonction conserve un accès direct à ces variables même après que la fonction englobante a terminé son exécution. Ce mécanisme permet d'implémenter des middlewares HTTP, des filtres paramétrés, des générateurs d'état localisés et le motif *functional options* sans déclarer de types supplémentaires.

---

## 2. Explication structurée

### 2.1. Types de fonctions et valeur zéro

Tout type de fonction s'écrit `func(TypesParamètres) TypesRetours`. On peut lui donner un nom pour clarifier les signatures :

```go
type Predicate func(int) bool
type BinaryOp func(a, b int) int
```

Propriétés clés des valeurs de type fonction :
- **Valeur zéro** : la valeur zéro d'un type fonction est `nil`. Appeler une fonction `nil` provoque un `panic` à l'exécution (`runtime error: invalid memory address or nil pointer dereference`).
- **Comparabilité** : une valeur fonction ne peut être comparée qu'à `nil` (`fn == nil` ou `fn != nil`). Comparer deux fonctions entre elles (`fn1 == fn2`) est une erreur de compilation.

### 2.2. Fonctions d'ordre supérieur et fonctions anonymes

Une **fonction d'ordre supérieur** (*higher-order function*) accepte une fonction en paramètre et/ou retourne une fonction :

```go
func filter(nums []int, keep func(int) bool) []int {
    var out []int
    for _, n := range nums {
        if keep(n) {
            out = append(out, n)
        }
    }
    return out
}
```

Une **fonction anonyme** (*function literal*) est définie sans nom à l'endroit où elle est utilisée :

```go
evens := filter(nums, func(n int) bool {
    return n%2 == 0
})
```

### 2.3. Fonctionnement mémoire d'une closure

Une **closure** est constituée de deux éléments au runtime :
1. un pointeur vers le code machine de la fonction ;
2. des pointeurs vers les variables capturées de la portée englobante.

**Point fondamental** : une closure capture les variables **par référence** (leur adresse mémoire), et non par copie de leur valeur au moment de la création de la closure.

```go
func newCounter(start int) func() int {
    count := start // count est capturée par la closure : le compilateur l'alloue sur le tas
    return func() int {
        count++
        return count
    }
}
```

Quand `newCounter(0)` se termine, son cadre de pile (*stack frame*) est détruit, mais la variable `count` ayant été détectée comme capturée par l'analyse d'échappement (*escape analysis*), elle a été allouée sur le tas (*heap*). Chaque appel à `newCounter` crée une nouvelle instance indépendante de `count`.

### 2.4. Motif idiomatique : *Functional Options*

Les closures permettent de configurer un composant avec des paramètres optionnels sans multiplier les constructeurs :

```go
type ServerConfig struct {
    Addr    string
    Timeout int
}

type Option func(*ServerConfig)

func WithTimeout(seconds int) Option {
    return func(c *ServerConfig) {
        c.Timeout = seconds
    }
}

func NewServerConfig(addr string, opts ...Option) ServerConfig {
    cfg := ServerConfig{Addr: addr, Timeout: 30} // valeurs par défaut explicites
    for _, opt := range opts {
        opt(&cfg)
    }
    return cfg
}
```

### 2.5. Cas particulier : closures dans une boucle `for` (évolution Go 1.22+)

Avant Go 1.22, la variable d'itération d'une boucle `for` était allouée **une seule fois** pour toute la boucle : toutes les closures créées dans la boucle capturaient la même adresse mémoire et voyaient la dernière valeur de l'itération.

**Depuis Go 1.22** (et donc en Go 1.25.6), pour les modules déclarant `go 1.22` ou supérieur dans `go.mod`, chaque itération d'une boucle `for` crée une **nouvelle instance** de la variable de boucle. Chaque closure capture donc sa propre variable.

Attention toutefois : si une variable est déclarée **avant** la boucle (`var x int; for ... { x = ... }`), elle reste unique pour toutes les itérations et partagée par toutes les closures !

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) :
- [`exercises/closures.go`](./exercises/closures.go) : générateur de compteur indépendant, filtre générique sur `int`, composition de middlewares de chaîne et motif *functional options* ;
- [`exercises/closures_test.go`](./exercises/closures_test.go) : tests unitaires (y compris vérification du comportement des closures dans une boucle `for` en Go 1.22+).

Extrait minimal illustrant le comportement de capture par référence :

```go
package main

import "fmt"

func makeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func main() {
	double := makeMultiplier(2)
	triple := makeMultiplier(3)

	fmt.Println(double(5), triple(5)) // 10 15
}
```

Pour exécuter les tests de ce point :

```bash
cd exercises && go test -v -race ./...
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Appeler une fonction `nil`** : lorsqu'un paramètre callback est optionnel (ex. `onError func(error)`), vérifiez toujours `if onError != nil { onError(err) }` avant de l'invoquer.
2. **Capture involontaire d'une variable partagée hors boucle** : si plusieurs closures capturent une même variable déclarée dans la portée englobante et sont exécutées depuis plusieurs goroutines, cela crée une *data race*. Passez la valeur en paramètre de la fonction anonyme ou synchronisez l'accès.
3. **Récursion directe avec une fonction anonyme** : une variable déclarée par `:=` n'est pas encore visible dans son propre initialiseur. Pour une closure récursive, déclarez d'abord la variable avec `var` :
   ```go
   var fib func(int) int
   fib = func(n int) int {
       if n < 2 {
           return n
       }
       return fib(n-1) + fib(n-2)
   }
   ```
4. **Rétention mémoire involontaire** : une closure maintient en vie sur le tas toutes les variables qu'elle capture tant que la closure elle-même reste référencée. Capturer une grosse structure ou un gros buffer empêche le garbage collector de libérer cette mémoire.

### Compromis d'ingénierie

- **Closure vs `struct` avec méthode** : une closure est idéale pour un comportement court avec peu d'état (un compteur, un middleware, une option). Dès que l'état devient complexe, doit être inspecté/sérialisé ou nécessite plusieurs opérations liées, préférez une `struct` explicite avec des méthodes.
- **Coût d'allocation** : chaque variable capturée et modifiée par une closure qui survit à la fonction englobante s'échappe sur le tas. Dans un chemin critique à haute fréquence, passer un contexte explicitement en paramètre évite d'allouer une closure par appel.

---

## 5. Vérification

1. **Question 1** : Que se passe-t-il à l'exécution si l'on appelle une variable `var fn func(int) int` non initialisée ?
2. **Question 2** : Dans le code suivant (en Go 1.25), qu'affiche la boucle finale ? Pourquoi ?
   ```go
   funcs := make([]func() int, 0, 3)
   shared := 0
   for i := 0; i < 3; i++ {
       shared = i
       funcs = append(funcs, func() int { return i*10 + shared })
   }
   for _, f := range funcs {
       fmt.Print(f(), " ")
   }
   ```
3. **Mini-exercice** : Dans [`exercises/`](./exercises/), ajoutez une fonction `NewRateWindow(limit int) func() bool` qui retourne une closure renvoyant `true` lors des `limit` premiers appels, puis `false` pour tous les appels suivants. Écrivez un test unitaire vérifiant que deux instances créées par `NewRateWindow` maintiennent des compteurs indépendants.

---

## 6. À retenir

- Les fonctions sont des valeurs de première classe (`func(...) ...`), de valeur zéro `nil`, uniquement comparables à `nil`.
- Une closure capture les variables de sa portée englobante **par référence** (et non par valeur au moment de la définition).
- Depuis Go 1.22, chaque itération d'une boucle `for` crée une nouvelle variable de boucle, éliminant le piège historique de capture de variable d'itération (mais pas pour les variables déclarées hors de la boucle).
- Les closures servent de socle aux callbacks, middlewares et au motif *functional options*, mais peuvent induire des allocations sur le tas si elles survivent à la fonction englobante.

### Références fiables

- *The Go Programming Language Specification* — [Function types](https://go.dev/ref/spec#Function_types) et [Function literals](https://go.dev/ref/spec#Function_literals)
- Blog officiel Go — [Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview)
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 5 (§5.5 *Function Values*, §5.6 *Anonymous Functions*)

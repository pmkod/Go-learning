# 4.6. Pointeurs (`&`, `*`, `new`) et valeur `nil`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

Chaque variable en mémoire vive occupe une zone contiguë d'octets identifiée par une **adresse mémoire** numérique (par exemple `0xc0000140a8`). Par défaut en Go, lorsqu'on affecte une variable à une autre ou qu'on la passe à une fonction, sa valeur est **copiée** : toute modification de la copie laisse l'original intact.

Un **pointeur** est une variable dont la valeur est l'adresse mémoire d'une autre variable. Il permet d'accéder directement à cet emplacement mémoire pour lire ou modifier la valeur d'origine, de partager une même instance entre plusieurs fonctions, ou de représenter explicitement l'absence de valeur (`nil`).

---

## 2. Explication structurée

### 2.1. Syntaxe et opérateurs `&` et `*`

| Élément | Rôle | Exemple |
| :--- | :--- | :--- |
| Type `*T` | Type « pointeur vers une valeur de type `T` » | `var p *int` |
| Opérateur `&x` | Opérateur d'adresse (*address-of*) : retourne l'adresse mémoire de `x` (type `*T`) | `p = &x` |
| Opérateur `*p` | Opérateur de déréférencement (*indirection*) : accède à la valeur de type `T` située à l'adresse `p` | `*p = 42` |
| Valeur zéro | `nil` (pointeur ne désignant aucune adresse valide) | `var p *int // p == nil` |

Relation fondamentale :

```go
x := 10
p := &x    // p a pour type *int et contient l'adresse mémoire de x
fmt.Println(*p) // lit la valeur à l'adresse contenue dans p -> 10
*p = 25         // écrit 25 à l'adresse contenue dans p -> modifie x
fmt.Println(x)  // 25
```

### 2.2. Ce qui est adressable (et ce qui ne l'est pas)

L'opérateur `&` ne s'applique qu'aux expressions **adressables** selon la spécification Go :
- **Adressable** : une variable (`&x`), un élément de slice ou de tableau (`&s[i]`), un champ d'une struct adressable (`&u.Name`), un littéral composite de struct/array/slice (`&User{Name: "Ada"}`).
- **Non adressable** : une constante (`&42`, `&"abc"`), le résultat d'un appel de fonction (`&compute()`), ou un élément d'une map (`&m["k"]` est interdit car une map peut réallouer et déplacer ses entrées lors de sa croissance).

### 2.3. Allouer un pointeur : `new(T)` vs `&T{...}`

Go fournit la fonction intégrée `new(T)` qui alloue une valeur de type `T` initialisée à sa valeur zéro et retourne un pointeur `*T` vers celle-ci :

```go
p := new(int) // p est de type *int, *p == 0
```

En pratique, on distingue deux cas idiomatiques :
- Pour les **structs**, les développeurs Go privilégient le littéral composite `&User{Name: "Ada"}` (ou `&User{}`), car il permet d'initialiser les champs immédiatement et exprime clairement l'intention.
- Pour les **types scalaires** (`int`, `string`, `bool`) lorsqu'un pointeur est requis (par exemple un champ optionnel dans une structure JSON ou une requête API) : `p := new(int); *p = 42` ou une fonction utilitaire générique `func Ptr[T any](v T) *T { return &v }`.

### 2.4. Déréférencement automatique sur les structs

Si `p` est un pointeur vers une struct (`*User`), la syntaxe rigoureuse pour accéder au champ `Name` est `(*p).Name`. Pour éviter ce bruit syntaxique, Go autorise directement `p.Name`, que le compilateur réécrit automatiquement en `(*p).Name` :

```go
u := &User{Name: "Grace"}
u.Name = "Grace Hopper" // équivaut exactement à (*u).Name = "Grace Hopper"
```

### 2.5. Sûreté des pointeurs en Go vs C/C++

Go adopte volontairement un modèle de pointeurs **sûr par construction** :
- **Pas d'arithmétique de pointeurs** : `p++` ou `p + 1` est interdit par le compilateur (sauf usage explicite et non sûr du package `unsafe`, réservé à du code bas niveau).
- **Pas de pointeur pendouillant (*dangling pointer*)** : retourner l'adresse d'une variable locale (`return &x`) est **totalement valide** en Go. Le compilateur détecte que `x` survit à la fonction (analyse d'échappement, voir point `4.8`) et l'alloue sur le tas, où elle restera valide tant qu'elle est référencée.
- **Comparabilité** : deux pointeurs de même type `*T` sont comparables avec `==` et `!=`. Ils sont égaux s'ils sont tous deux `nil` ou s'ils pointent vers la même adresse mémoire (exception subtile de la spécification : deux pointeurs vers des variables distinctes de taille zéro comme `struct{}` peuvent être égaux ou non).

---

## 3. Pratique / Code

```go
package main

import "fmt"

type Counter struct {
	Value int
}

// reset remet le compteur à zéro via un pointeur.
// Vérifie systématiquement nil avant de déréférencer.
func reset(c *Counter) {
	if c == nil {
		return
	}
	c.Value = 0 // déréférencement automatique : équivaut à (*c).Value = 0
}

// newCounter retourne l'adresse d'une variable locale : valide en Go
// grâce à l'analyse d'échappement (la struct est allouée sur le tas).
func newCounter(initial int) *Counter {
	c := Counter{Value: initial}
	return &c
}

func main() {
	x := 10
	px := &x
	fmt.Printf("x=%d, adresse=%p, *px=%d\n", x, px, *px)

	*px = 99
	fmt.Printf("après *px=99 -> x=%d\n", x)

	// Pointeur initialisé avec new()
	n := new(int)
	fmt.Printf("new(int) -> adresse=%p, valeur=%d\n", n, *n)

	// Struct via pointeur et garde nil
	c := newCounter(42)
	fmt.Println("avant reset :", c.Value)
	reset(c)
	fmt.Println("après reset :", c.Value)

	var nilCounter *Counter
	reset(nilCounter) // sûr grâce à la garde if c == nil
}
```

Sortie attendue (les adresses hexadécimales varient à chaque exécution) :

```text
x=10, adresse=0xc0000140a8, *px=10
après *px=99 -> x=99
new(int) -> adresse=0xc0000140c0, valeur=0
avant reset : 42
après reset : 0
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Déréférencer un pointeur `nil`** : c'est la cause la plus fréquente de `panic` en production (`runtime error: invalid memory address or nil pointer dereference`). Toute fonction acceptant un `*T` pouvant être `nil` doit vérifier `if p == nil` avant tout accès à `*p` ou `p.Field`.
2. **Tenter de prendre l'adresse d'une entrée de `map`** : `p := &m["key"]` ne compile pas (`invalid operation: cannot take address of m["key"]`). Si vous devez modifier un champ d'une struct stockée dans une map, soit vous réassignez la valeur (`v := m["k"]; v.X = 1; m["k"] = v`), soit vous stockez des pointeurs (`map[string]*User`).
3. **Confondre égalité de pointeurs et égalité de valeurs** : `p1 == p2` compare les **adresses**, pas les valeurs pointées. Deux pointeurs distincts vers deux `int` valant tous deux `42` satisfont `p1 != p2` mais `*p1 == *p2`.
4. **Réaffecter le paramètre pointeur au lieu de modifier la cible** :
   ```go
   func badReplace(p *int) {
       v := 100
       p = &v // modifie uniquement la copie locale du pointeur p, pas la variable de l'appelant !
   }
   ```
   Pour modifier la valeur pointée par l'appelant, il faut écrire `*p = 100`.

### Compromis d'ingénierie

- **Utiliser `*T` pour représenter l'optionnalité** : en Go (notamment pour les champs JSON/Protobuf optionnels où `0` ou `""` a un sens différent d'« absent »), `*int` ou `*string` permet de distinguer `nil` (absent) de `0` (présent et nul). En contrepartie, cela impose des vérifications `nil` partout où le champ est lu et ajoute des indirections mémoire (allocations sur le tas). N'utilisez `*T` pour l'optionnalité que lorsque la distinction absent vs valeur zéro est réellement nécessaire.

---

## 5. Vérification

1. **Question 1** : Quelle est la différence entre `p1 == p2` et `*p1 == *p2` lorsque `p1` et `p2` sont de type `*int` ?
2. **Question 2** : Pourquoi le code suivant ne modifie-t-il pas `a` dans `main` ?
   ```go
   func setToZero(p *int) {
       zero := 0
       p = &zero
   }
   ```
3. **Mini-exercice** : Écrivez une fonction `swap(a, b *int) bool` qui échange les valeurs pointées par `a` et `b` et retourne `true`. Si l'un des deux pointeurs est `nil`, la fonction ne doit rien modifier et retourner `false` (sans `panic`).

---

## 6. À retenir

- Un pointeur `*T` stocke l'adresse mémoire d'une valeur de type `T` ; `&x` obtient l'adresse, `*p` accède à la valeur pointée.
- La valeur zéro d'un pointeur est `nil` ; déréférencer `nil` déclenche un `panic`.
- En Go, pas d'arithmétique de pointeurs, et retourner l'adresse d'une variable locale (`&x`) est sûr grâce à l'analyse d'échappement.
- L'accès aux champs d'un pointeur de struct (`p.Field`) déréférence automatiquement `p`.
- Les pointeurs eux-mêmes sont passés par valeur : modifier `p` ne change pas le pointeur de l'appelant ; seul `*p = ...` modifie la valeur ciblée.

### Références fiables

- *The Go Programming Language Specification* — [Pointer types](https://go.dev/ref/spec#Pointer_types) et [Address operators](https://go.dev/ref/spec#Address_operators)
- *A Tour of Go* — [Pointers](https://go.dev/tour/moretypes/1)
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 2 (§2.3.2 *Pointers*)

# 3.3. Constantes, constantes non typées et `iota`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Une constante en Go est une valeur **calculée à la compilation** et immuable. Contrairement à une variable, elle n'occupe pas d'emplacement mémoire adressable à l'exécution : le compilateur substitue directement sa valeur là où elle est utilisée.

Go introduit deux mécanismes particulièrement utiles en ingénierie : les **constantes non typées** (qui évitent les conversions verbeuses tout en offrant une précision numérique arbitraire à la compilation) et **`iota`** (un générateur séquentiel pour définir des énumérations et des masques de bits).

---

## 2. Explication structurée

### 2.1. Ce qui peut être `const` en Go

Une constante ne peut être que de type fondamental :
- booléen (`bool`) ;
- rune (`rune`) ;
- entier (`int`, `uint`, etc.) ;
- flottant (`float32`, `float64`) ;
- complexe (`complex64`, `complex128`) ;
- chaîne de caractères (`string`).

Il est **impossible** de déclarer un tableau, un slice, une map ou une struct en `const` (une struct ou un slice immuable est déclaré en `var` non exporté ou protégé par une fonction). De même, la valeur d'une constante doit être évaluable à la compilation : `const now = time.Now()` est interdit.

### 2.2. Constantes typées vs constantes non typées (*untyped constants*)

```go
const typedLimit int = 100     // constante typée : uniquement assignable à un int
const untypedLimit = 100       // constante non typée (type par défaut : int)
```

Une constante **non typée** appartient à un *genre* (*kind*) — entier, flottant, rune, chaîne ou booléen — et s'adapte automatiquement à n'importe quel type compatible lors de son utilisation :

```go
const factor = 10

var a int32 = factor   // valide : factor prend le type int32
var b float64 = factor // valide : factor prend le type float64
var c uint8 = factor   // valide : 10 tient dans uint8 (0..255)
```

En revanche, avec `const typedFactor int = 10`, `var a int32 = typedFactor` échoue à la compilation car Go n'effectue aucune conversion implicite entre types distincts (`int` ≠ `int32`).

Si une constante non typée est utilisée sans type cible explicite (par exemple `x := factor`), elle reçoit son **type par défaut** :
- booléen → `bool`
- rune (`'a'`) → `rune` (`int32`)
- entier (`42`) → `int`
- flottant (`3.14`) → `float64`
- complexe (`1i`) → `complex128`
- chaîne (`"go"`) → `string`

**Précision arbitraire à la compilation** : les constantes numériques non typées sont évaluées avec une précision d'au moins 256 bits par le compilateur. On peut ainsi écrire :

```go
const (
	big   = 1 << 100         // dépasse int64, mais valide tant qu'on reste en constante
	small = big >> 99        // vaut 2, assignable à un int
)
```

### 2.3. Le générateur `iota`

Dans un bloc `const (...)`, l'identifiant prédéclaré `iota` représente un compteur entier non typé qui :
- démarre à **`0`** à la première spécification de constante du bloc `const` ;
- s'incrémente de **`1`** à chaque nouvelle ligne de spécification de constante (pas sur les lignes vides ni les commentaires) ;
- repart à **`0`** dans le bloc `const` suivant.

De plus, lorsqu'une ligne dans un bloc `const` omet son expression, Go **répète implicitement l'expression de la ligne précédente** :

```go
type Role int

const (
	RoleUnknown Role = iota // 0 (valeur zéro = état inconnu/invalide)
	RoleViewer              // 1 (répète Role = iota)
	RoleEditor              // 2
	RoleAdmin               // 3
)
```

`iota` permet également des expressions arithmétiques ou binaires, notamment les **masques de bits** (*bitflags*) et les unités binaires :

```go
type Permission uint8

const (
	PermRead    Permission = 1 << iota // 1 << 0 = 1 (0001)
	PermWrite                          // 1 << 1 = 2 (0010)
	PermExecute                        // 1 << 2 = 4 (0100)
)

const (
	_  = iota             // ignore 0
	Ki = 1 << (10 * iota) // 1 << 10 = 1024
	Mi                    // 1 << 20 = 1 048 576
	Gi                    // 1 << 30 = 1 073 741 284
)
```

---

## 3. Pratique / Code

```go
package main

import "fmt"

// Constantes non typées : réutilisables avec plusieurs types numériques.
const (
	maxRetries = 3
	baseDelay  = 0.5
)

// Énumération typée avec valeur zéro sentinelle.
type LogLevel int

const (
	LogUnknown LogLevel = iota
	LogDebug
	LogInfo
	LogWarn
	LogError
)

// Masques de bits avec iota.
type FileFlag uint8

const (
	FlagRead   FileFlag = 1 << iota // 1
	FlagWrite                       // 2
	FlagAppend                      // 4
)

func main() {
	var retries int32 = maxRetries
	var delay float32 = baseDelay

	level := LogWarn
	flags := FlagRead | FlagWrite

	fmt.Printf("retries=%d delay=%.1f\n", retries, delay)
	fmt.Printf("level=%d flags=%03b (hasWrite=%t)\n", level, flags, flags&FlagWrite != 0)
}
```

---

## 4. Pièges courants et compromis

- **Oublier que la valeur zéro vaut `0` dans une énumération `iota`** : si `StatusActive = iota` vaut `0`, une struct fraîchement allouée (dont tous les champs sont à zéro) apparaîtra déjà « active ». Placez toujours un état sentinelle `Unknown` ou `Unspecified` à `0` (ou commencez à `_ = iota` si `0` doit signifier « non défini »).
- **Insérer une constante au milieu d'un bloc `iota` sérialisé** : si les valeurs numériques sont stockées en base de données ou transmises sur le réseau, insérer une nouvelle entrée au milieu décale toutes les valeurs suivantes. Pour des codes externes stables (protocoles, BDD), assignez des entiers explicites plutôt que `iota`.
- **Utiliser des constantes typées par défaut** : privilégiez les constantes **non typées** sauf si vous souhaitez imposer un type nominal précis (comme `type LogLevel int` pour une énumération ou `time.Duration`).
- **Tenter de prendre l'adresse d'une constante (`&maxRetries`)** : erreur de compilation, car une constante n'a pas d'adresse mémoire à l'exécution.

---

## 5. Vérification

1. Quelle est la différence concrète entre `const n = 10` et `const n int = 10` lorsqu'on affecte `n` à une variable `var x float64` ?
2. Quelles sont les valeurs de `A`, `B`, `C` et `D` dans le bloc suivant ?
   ```go
   const (
       A = iota + 1
       B
       _
       C
       D = iota * 10
   )
   ```
3. Pourquoi est-il souvent risqué d'associer `iota` (valeur `0`) à un état métier valide comme `PaymentPaid` ?
4. **Mini-exercice** : définissez un type `Access uint8` et un bloc `const` avec `iota` pour les permissions `Read`, `Write`, `Delete`, `Admin`, puis vérifiez avec un opérateur bit à bit si `Read | Delete` contient la permission `Write`.

---

## 6. À retenir

- Les constantes (`const`) sont évaluées à la compilation et limitées aux types scalaires (`bool`, numérique, `rune`, `string`).
- Les **constantes non typées** disposent d'une précision arbitraire à la compilation et s'adaptent automatiquement au type attendu sans conversion explicite.
- `iota` s'incrémente de `1` à chaque spécification dans un bloc `const` et repart à `0` au bloc suivant.
- Réservez la valeur `0` d'une énumération `iota` à un état `Unknown`/`Invalid` ou à un défaut volontairement sûr, et évitez `iota` pour des valeurs numériques persistées dans un schéma externe.

---

### Références fiables

- *The Go Programming Language Specification — Constants & Iota* — `go.dev/ref/spec#Constants`, `go.dev/ref/spec#Iota`
- *The Go Blog — Constants* (Rob Pike) — `go.dev/blog/constants`
- *Effective Go — Constants* — `go.dev/doc/effective_go#constants`

# 3.6. Opérateurs arithmétiques, bit à bit, de comparaison et logiques

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

Les opérateurs définissent les calculs élémentaires sur les valeurs : arithmétique, manipulation directe de bits, comparaisons et logique booléenne.

Go a volontairement simplifié la table de précédence des opérateurs par rapport au C (seulement **5 niveaux** de précédence binaire au lieu de 15) et imposé que `++` et `--` soient des **instructions** (et non des expressions), afin de rendre le code immédiatement lisible et sans ambiguïté d'ordre d'évaluation.

---

## 2. Explication structurée

### 2.1. Opérateurs arithmétiques

| Opérateur | Effet | Types acceptés |
| :--- | :--- | :--- |
| `+` | Addition (ou concaténation pour `string`) | Entiers, flottants, complexes, `string` |
| `-` | Soustraction (ou négation unaire `-x`) | Entiers, flottants, complexes |
| `*` | Multiplication | Entiers, flottants, complexes |
| `/` | Division (tronquée vers zéro pour les entiers) | Entiers, flottants, complexes |
| `%` | Reste de la division entière (signe du dividende) | **Entiers uniquement** |

Règle du modulo `%` sur les négatifs en Go : `a == (a/b)*b + (a%b)`. Ainsi `-7 / 2 == -3` et `-7 % 2 == -1` (le reste a le signe du dividende `-7`, pas celui du diviseur).

**Incrémentation et décrémentation (`++`, `--`)** :
- Ce sont des **instructions** (*statements*), uniquement en forme postfixe (`i++`, `i--`).
- `++i` n'existe pas ; `x := i++` et `arr[i++]` ne compilent pas.

### 2.2. Opérateurs bit à bit (*bitwise*)

Applicables uniquement aux types entiers :

| Opérateur | Opération | Usage typique |
| :--- | :--- | :--- |
| `&` | ET binaire (*AND*) | Tester un bit (`flags & FlagWrite != 0`) |
| `\|` | OU binaire (*OR*) | Activer un bit (`flags \| FlagWrite`) |
| `^` | OU exclusif (*XOR*) en binaire ; complément à 1 (inversion de tous les bits) en unaire (`^x`) | Basculer un bit (`flags ^ FlagWrite`), inversion binaire (`^uint8(0) == 255`) |
| `&^` | **Bit clear (*AND NOT*)** : `x &^ y` équivaut à `x & (^y)` | Désactiver un ou plusieurs bits (`flags &^ FlagWrite`) |
| `<<` | Décalage à gauche (*left shift*) | Multiplier par $2^n$, construire un masque `1 << k` |
| `>>` | Décalage à droite (*right shift*) | Arithmétique (conserve le signe) sur entiers signés ; logique (remplit de `0`) sur entiers non signés |

Remarque : Go n'utilise pas `~` pour le complément binaire ; c'est l'opérateur unaire `^` qui joue ce rôle. L'opérateur `&^` est propre à Go et rend la suppression de drapeaux binaires très lisible.

### 2.3. Opérateurs de comparaison

| Opérateurs | Effet | Types comparables |
| :--- | :--- | :--- |
| `==`, `!=` | Égalité / inégalité | Booléens, numériques, chaînes, pointeurs, channels, interfaces, tableaux et structs dont tous les éléments/champs sont comparables |
| `<`, `<=`, `>`, `>=` | Ordre | Entiers, flottants, chaînes (ordre lexicographique octet par octet) |

**Non comparables avec `==`** : les **slices**, les **maps** et les **fonctions** ne peuvent être comparés qu'à `nil` (`s == nil`). Pour comparer deux slices ou deux maps, utilisez `slices.Equal` ou `maps.Equal`.

### 2.4. Opérateurs logiques et évaluation paresseuse (*short-circuit*)

| Opérateur | Effet | Particularité |
| :--- | :--- | :--- |
| `&&` | ET logique | Si l'opérande gauche est `false`, l'opérande droit n'est **pas évalué** |
| `\|\|` | OU logique | Si l'opérande gauche est `true`, l'opérande droit n'est **pas évalué** |
| `!` | NON logique | Inversion booléenne |

Le court-circuit garantit la sûreté d'idiomes tels que :

```go
if ptr != nil && ptr.Ready { ... }
if i < len(items) && items[i] == target { ... }
```

### 2.5. Précédence des opérateurs binaires (du plus prioritaire au moins prioritaire)

| Niveau | Opérateurs |
| :--- | :--- |
| **5 (plus élevé)** | `*`, `/`, `%`, `<<`, `>>`, `&`, `&^` |
| **4** | `+`, `-`, `\|`, `^` |
| **3** | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| **2** | `&&` |
| **1 (plus bas)** | `\|\|` |

Note importante pour les développeurs venant du C : en Go, `&` a la même précédence que `*` (niveau 5), donc plus élevée que `==` (niveau 3). On peut écrire `flags&FlagWrite != 0` sans parenthèses autour de `flags&FlagWrite` (alors qu'en C les parenthèses sont indispensables).

---

## 3. Pratique / Code

```go
package main

import "fmt"

const (
	FlagRead  uint8 = 1 << iota // 0001
	FlagWrite                   // 0010
	FlagExec                    // 0100
)

func main() {
	// Arithmétique entière et signe du modulo.
	fmt.Printf("-7 / 2 = %d, -7 %% 2 = %d\n", -7/2, -7%2)

	// Manipulation de masques de bits avec |, &, ^ et &^.
	perms := FlagRead | FlagWrite
	fmt.Printf("initial : %04b (write=%t)\n", perms, perms&FlagWrite != 0)

	perms = perms &^ FlagWrite // désactive le bit Write (AND NOT)
	fmt.Printf("après &^: %04b (write=%t)\n", perms, perms&FlagWrite != 0)

	perms ^= FlagExec // bascule le bit Exec (XOR)
	fmt.Printf("après ^ : %04b (exec=%t)\n", perms, perms&FlagExec != 0)

	// Court-circuit logique protégeant un accès potentiellement hors bornes.
	nums := []int{10, 20}
	idx := 5
	if idx < len(nums) && nums[idx] == 10 {
		fmt.Println("trouvé")
	} else {
		fmt.Println("accès hors bornes évité grâce au court-circuit &&")
	}
}
```

---

## 4. Pièges courants et compromis

- **Division entière par zéro** : `x / 0` ou `x % 0` sur des entiers provoque une **panique à l'exécution** (`runtime error: integer divide by zero`). Sur des flottants (`float64`), `1.0 / 0.0` produit `+Inf` et `0.0 / 0.0` produit `NaN` selon IEEE 754 (ne panique pas).
- **Décalage par un entier négatif** : `1 << n` où `n < 0` provoque une **panique à l'exécution** (`negative shift amount`). Assurez-vous que le compteur de décalage est non négatif (ou de type `uint`).
- **Oublier que `NaN != NaN`** : en IEEE 754, `math.NaN() == math.NaN()` vaut `false`. Testez toujours avec `math.IsNaN(x)`.
- **Opérateurs sur opérandes de types différents** : `a + b` exige que `a` et `b` aient exactement le même type (sauf si l'un des deux est une constante non typée).
- **Lisibilité vs précédence implicite** : même si la table de précédence Go est courte, ajoutez des parenthèses dès qu'une expression combine plusieurs opérateurs bit à bit et arithmétiques.

---

## 5. Vérification

1. Pourquoi `x := i++` est-il refusé par le compilateur Go ?
2. Que vaut `0b1101 &^ 0b0101` en binaire et en décimal ?
3. Dans l'expression `a != nil && a.Count > 0`, que se passe-t-il si `a` vaut `nil` ?
4. **Mini-exercice** : écrivez une fonction `isPowerOfTwo(n uint64) bool` utilisant uniquement des opérateurs bit à bit et de comparaison (indice : `n > 0 && (n&(n-1)) == 0`), puis vérifiez son comportement pour `0`, `1`, `2`, `3`, `16`.

---

## 6. À retenir

- `++` et `--` sont des instructions uniquement postfixées (`i++`), jamais des expressions.
- Go propose `&^` (*AND NOT* / *bit clear*) pour éteindre proprement des bits dans un masque, et `^x` pour l'inversion binaire.
- Les opérateurs `&&` et `||` évaluent de gauche à droite avec court-circuit.
- Go n'a que 5 niveaux de précédence binaire ; `&` et les décalages sont prioritaires sur `==` et `!=`.
- La division entière par zéro panique, contrairement à la division flottante IEEE 754 (`±Inf`, `NaN`).

---

### Références fiables

- *The Go Programming Language Specification — Operators & Operator precedence* — `go.dev/ref/spec#Operators`
- *The Go Programming Language Specification — Comparison operators* — `go.dev/ref/spec#Comparison_operators`
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 3

# 3.4. Types fondamentaux (`int`/`uint`, `float`, `bool`, `byte`, `rune`) et conversions explicites

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

Go est un langage **statiquement et fortement typé** : chaque valeur possède une représentation binaire exacte en mémoire (nombre d'octets, signé ou non signé, virgule flottante IEEE 754) et le compilateur refuse toute conversion implicite entre deux types différents, même lorsqu'aucune perte de précision ne semble possible (par exemple entre `int32` et `int64`).

Cette discipline élimine une catégorie entière de bugs silencieux (troncatures, changements de signe, comparaisons invalides) courants en C ou C++.

---

## 2. Explication structurée

### 2.1. Tableau complet des types fondamentaux

| Famille | Types Go | Taille mémoire | Plage / Remarques |
| :--- | :--- | :--- | :--- |
| **Booléen** | `bool` | 1 octet | `true` ou `false` uniquement (aucune conversion vers/depuis `int`) |
| **Entiers signés** | `int8`, `int16`, `int32`, `int64` | 1, 2, 4, 8 octets | Complément à deux (ex. `int8` : `-128` à `127`) |
| **Entier natif signé** | `int` | 4 octets (32 bits) ou 8 octets (64 bits) | Dépend de `GOARCH` ; type distinct de `int32` et `int64` |
| **Entiers non signés** | `uint8`, `uint16`, `uint32`, `uint64` | 1, 2, 4, 8 octets | Valeurs `>= 0` (ex. `uint8` : `0` à `255`) |
| **Entier natif non signé** | `uint` | 4 ou 8 octets | Dépend de `GOARCH` ; type distinct de `uint32` et `uint64` |
| **Entier pointeur** | `uintptr` | 4 ou 8 octets | Assez grand pour stocker les bits d'un pointeur (`unsafe`, bas niveau) |
| **Alias standard** | `byte` (= `uint8`), `rune` (= `int32`) | 1 octet / 4 octets | **Alias exacts** (`type byte = uint8`, `type rune = int32`) : interchangeables sans conversion |
| **Flottants IEEE 754** | `float32`, `float64` | 4 octets / 8 octets | Simple (~7 chiffres décimaux) et double précision (~15-17 chiffres) |
| **Complexes** | `complex64`, `complex128` | 8 octets / 16 octets | Paires de `float32` ou `float64` (`real()`, `imag()`) |
| **Chaîne** | `string` | 16 octets (en-tête 64 bits : pointeur + longueur) | Séquence immuable d'octets (étudiée en détail en `3.5`) |

Les bornes exactes de chaque type numérique sont disponibles dans le package standard **`math`** (`math.MaxInt64`, `math.MinInt32`, `math.MaxUint8`, `math.MaxFloat64`, etc.).

### 2.2. Quel type choisir en pratique ?

- **`int`** par défaut pour les compteurs, index de slices, longueurs (`len()` retourne toujours `int`) et calculs généraux.
- **`int64` / `uint64`** lorsque la taille sur 64 bits doit être garantie quelle que soit l'architecture (identifiants BDD, tailles de fichiers `os.FileInfo.Size()`, horodatages Unix).
- **`byte` / `uint8`** pour les données binaires brutes, tampons I/O (`[]byte`).
- **`float64`** par défaut pour les calculs en virgule flottante (la bibliothèque `math` opère sur `float64`). N'utilisez `float32` que pour des contraintes mémoire/GPU mesurées.
- **Évitez `uint`** pour de simples quantités qui ne peuvent pas être négatives (ex. un nombre d'éléments) : une soustraction `a - b` avec `a < b` provoque un dépassement silencieux (*underflow*) vers un très grand nombre positif (`math.MaxUint`). Préférez `int` sauf pour des masques de bits, des protocoles binaires ou de la cryptographie.

### 2.3. Conversions explicites `T(v)`

En Go, on convertit une valeur `v` vers le type `T` avec la syntaxe **`T(v)`** :

```go
var i int = 42
var f float64 = float64(i)
var u uint = uint(f)
```

Règles importantes :
- **Aucune conversion implicite** : `var a int32 = 10; var b int64 = a` échoue à la compilation. Il faut écrire `var b int64 = int64(a)`.
- **Troncature flottant → entier** : `int(3.9)` vaut `3` et `int(-3.9)` vaut `-3` (troncature vers zéro, pas arrondi). Pour arrondir, utilisez `math.Round`.
- **Dépassement silencieux (*wrap-around*) entier → entier plus petit** : `uint8(256)` vaut `0`, `int8(128)` vaut `-128` (les bits de poids fort sont coupés). Go ne panique pas sur un débordement entier.
- **Conversion entier → `string` : piège classique** : `string(65)` ne produit **pas** `"65"` mais `"A"` (le point de code Unicode U+0041 encodé en UTF-8). Pour convertir un entier en représentation décimale, utilisez **`strconv.Itoa(65)`** ou **`strconv.FormatInt`**.

### 2.4. Littéraux numériques lisibles (Go 1.13+)

Go accepte le séparateur `_` ainsi que les préfixes de base :

```go
const (
	million = 1_000_000
	hexVal  = 0xFF_00_AA
	binVal  = 0b1010_0101
	octVal  = 0o755
)
```

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	var a int32 = 1_000
	var b int64 = 2_500

	// Conversion explicite obligatoire avant addition.
	sum := int64(a) + b
	fmt.Printf("sum = %d (type %T)\n", sum, sum)

	// Division entière vs division flottante.
	x, y := 7, 2
	fmt.Printf("7 / 2 (int) = %d | float64(7)/float64(2) = %.2f\n", x/y, float64(x)/float64(y))

	// Précision flottante IEEE 754.
	fmt.Printf("0.1 + 0.2 == 0.3 ? %t (valeur: %.17f)\n", 0.1+0.2 == 0.3, 0.1+0.2)

	// Conversion correcte d'un entier vers une chaîne décimale.
	code := 65
	fmt.Printf("strconv.Itoa(65) = %q | string(rune(65)) = %q\n", strconv.Itoa(code), string(rune(code)))

	// Vérification de bornes avant rétrécissement de type.
	val := 300
	if val >= 0 && val <= math.MaxUint8 {
		fmt.Println("uint8 valide:", uint8(val))
	} else {
		fmt.Printf("débordement évité : %d hors plage [0, %d]\n", val, math.MaxUint8)
	}
}
```

---

## 4. Pièges courants et compromis

- **Utiliser `float64` pour des montants financiers** : `0.1 + 0.2` vaut `0.30000000000000004` en IEEE 754 binaire. En finance, stockez les montants en **entiers dans la plus petite unité** (`int64` en centimes) ou utilisez une bibliothèque décimale exacte (ex. `shopspring/decimal`).
- **Comparer deux flottants avec `==`** : à cause des erreurs d'arrondi binaires, comparez plutôt avec une tolérance (`math.Abs(a-b) <= eps`).
- **Débordement silencieux (*integer overflow*)** : en Go, `var u uint8 = 255; u++` donne `0` sans erreur ni panique. Vérifiez explicitement les bornes avec les constantes `math.Max*` / `math.Min*` lors de conversions rétrécissantes ou de calculs sensibles.
- **Confondre `string(n)` et `strconv.Itoa(n)`** : `go vet` signale d'ailleurs `conversion from int to string yields a string of one rune, not a string of digits`. Utilisez toujours `strconv.Itoa` / `strconv.FormatInt` pour obtenir des chiffres.
- **Choisir `int` pour un format binaire ou réseau** : la taille d'`int` dépend de la plateforme (32 ou 64 bits). Pour la sérialisation binaire (`encoding/binary`), utilisez toujours des types à largeur fixe (`int32`, `uint64`, etc.).

---

## 5. Vérification

1. Pourquoi `var a int = 10; var b int64 = a` échoue-t-il à la compilation, même sur une machine 64 bits où `int` fait 64 bits ?
2. Quelle est la différence entre `byte` et `uint8` ? Faut-il une conversion explicite entre les deux ?
3. Quelle valeur produit `uint8(260)` en Go, et pourquoi le programme ne panique-t-il pas ?
4. **Mini-exercice** : écrivez une fonction `safeIntToUint8(n int) (uint8, error)` qui vérifie que `n` est dans `[0, math.MaxUint8]` avant d'effectuer la conversion et retourne une erreur descriptive sinon.

---

## 6. À retenir

- Go interdit toute conversion implicite entre types différents ; toute conversion s'écrit explicitement `T(v)`.
- `byte` est un alias exact de `uint8`, `rune` est un alias exact de `int32`.
- Utilisez `int` par défaut pour les compteurs/index, `int64` pour les entiers 64 bits portables, `float64` pour le calcul scientifique et des entiers (centimes) pour la monnaie.
- Les débordements entiers bouclent silencieusement (*wrap-around*) : validez les bornes avant de rétrécir un type numérique.
- Pour convertir un entier en texte décimal, utilisez `strconv.Itoa` / `strconv.FormatInt`, jamais `string(n)`.

---

### Références fiables

- *The Go Programming Language Specification — Numeric types & Conversions* — `go.dev/ref/spec#Numeric_types`, `go.dev/ref/spec#Conversions`
- Documentation de la bibliothèque standard : `pkg.go.dev/math`, `pkg.go.dev/strconv`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 3 (Erreurs #17 à #19 sur les nombres et flottants)

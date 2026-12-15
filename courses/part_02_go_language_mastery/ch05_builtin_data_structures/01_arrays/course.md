# 5.1. Tableaux (*arrays*) : taille fixe, valeur et cas d'usage

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 5 — Structures de données intégrées
- **Point du sommaire** : `5.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

En informatique, stocker une séquence d'éléments de même type dans un bloc mémoire contigu permet un accès par indice en temps constant $O(1)$ et une excellente localité de cache CPU. En Go, le **tableau (*array*)** représente exactement cette primitive : une séquence de longueur fixe, connue à la compilation, dont la taille fait partie intégrante du type.

Contrairement à C où le nom d'un tableau dégénère en pointeur vers son premier élément, un tableau Go est un **type valeur** (*value type*) : son affectation ou son passage en argument copie l'intégralité de ses éléments. Cette propriété le distingue fondamentalement des *slices* (vus en `5.2`), qui sont la structure utilisée dans l'immense majorité du code Go.

---

## 2. Explication structurée

### 2.1. Type, déclaration et initialisation

La syntaxe d'un type tableau est `[N]T`, où `N` est une constante entière non négative connue à la compilation et `T` le type des éléments.

- `[3]int` et `[4]int` sont **deux types distincts et incompatibles** : une fonction attendant `[3]int` refuse un `[4]int` à la compilation.
- La **valeur zéro** d'un tableau `[N]T` est un tableau de `N` éléments tous initialisés à la valeur zéro de `T`. Aucune allocation supplémentaire n'est nécessaire pour le lire ou l'écrire.

Formes d'initialisation courantes :

| Forme | Exemple | Résultat |
| :--- | :--- | :--- |
| Valeur zéro | `var a [3]int` | `[0 0 0]` |
| Littéral complet | `b := [3]int{10, 20, 30}` | `[10 20 30]` |
| Littéral partiel | `c := [4]int{1, 2}` | `[1 2 0 0]` |
| Taille inférée (`...`) | `d := [...]string{"GET", "POST"}` | Type `[2]string` |
| Initialisation par indice | `e := [5]int{1: 100, 4: 400}` | `[0 100 0 0 400]` |

### 2.2. Disposition mémoire et sémantique de valeur

Un tableau `[4]int64` occupe exactement `4 × 8 = 32` octets contigus en mémoire (sans en-tête caché ni indirection par pointeur).

```text
Mémoire pour a := [4]int64{10, 20, 30, 40} :
+----------+----------+----------+----------+
| a[0] =10 | a[1] =20 | a[2] =30 | a[3] =40 |
+----------+----------+----------+----------+
0          8         16         24         32 octets
```

Conséquences directes de la sémantique de valeur :
1. **Copie complète à l'affectation** : `b := a` duplique les `N` éléments. Modifier `b[0]` ne modifie jamais `a[0]`.
2. **Copie complète lors d'un appel de fonction** : passer un `[1024]byte` par valeur copie 1 KiB sur la pile. Si l'on souhaite éviter cette copie ou muter le tableau appelant, on passe un pointeur `*[1024]byte` (ou plus idiomatiquement une slice `[]byte` via `buf[:]`).
3. **Comparabilité native** : deux tableaux de même type `[N]T` sont comparables avec `==` et `!=` dès lors que `T` est comparable. Ils peuvent donc servir de **clés de `map`** (ex. `map[[32]byte]string` pour indexer par empreinte SHA-256).

### 2.3. Fonctions intégrées et accès aux bornes

- `len(a)` et `cap(a)` retournent toutes deux la constante `N` (égales pour un tableau).
- L'accès `a[i]` vérifie les bornes (*bounds checking*) : un indice `< 0` ou `>= len(a)` provoque une erreur de compilation si l'indice est constant, ou un `panic` à l'exécution (*index out of range*) sinon.
- Les tableaux multidimensionnels sont des tableaux de tableaux : `[2][3]int` représente 6 entiers contigus en ordre *row-major*.

### 2.4. Cas d'usage légitimes des tableaux en Go

Même si les slices dominent le code Go quotidien, les tableaux restent le bon outil dans plusieurs cas précis :

1. **Données de taille cryptographique ou protocolaire fixe** : empreintes (`[32]byte` retourné par `crypto/sha256.Sum256`), adresses IPv4/IPv6 (`[4]byte`, `[16]byte`), UUID (`[16]byte`).
2. **Clés de `map` composites à taille fixe** : `map[[16]byte]Session` évite de convertir en `string` (donc zéro allocation sur le tas).
3. **Tampons de taille connue sur la pile (*stack-allocated buffers*)** : déclarer `var buf [64]byte` puis passer `buf[:]` évite une allocation dynamique si le tampon ne s'échappe pas sur le tas (*escape analysis*).
4. **Tables de correspondance indexées par constantes (`iota`)** : `var statusLabels = [...]string{StatusOK: "ok", StatusErr: "error"}` garantit un accès $O(1)$ sans table de hachage.

---

## 3. Pratique / Code

```go
package main

import (
	"crypto/sha256"
	"fmt"
)

// mutateByValue reçoit une copie complète du tableau : l'appelant n'est pas modifié.
func mutateByValue(a [3]int) {
	a[0] = 999
}

// mutateByPointer reçoit l'adresse du tableau : la mutation affecte l'appelant.
func mutateByPointer(a *[3]int) {
	a[0] = 999 // déréférencement automatique équivalent à (*a)[0] = 999
}

func main() {
	// Taille inférée à la compilation : type [3]int
	nums := [...]int{10, 20, 30}
	copyNums := nums // copie complète des 3 éléments

	mutateByValue(nums)
	fmt.Println("Après mutateByValue  :", nums) // [10 20 30]

	mutateByPointer(&nums)
	fmt.Println("Après mutateByPointer:", nums) // [999 20 30]
	fmt.Println("copyNums inchangé    :", copyNums)

	// Comparabilité directe avec ==
	fmt.Println("nums == copyNums     :", nums == copyNums) // false

	// Cas d'usage réel : empreinte SHA-256 ([32]byte) utilisable comme clé de map
	digest := sha256.Sum256([]byte("payload"))
	cache := map[[32]byte]string{
		digest: "validé",
	}
	fmt.Printf("SHA-256 : %x -> %s\n", digest[:4], cache[digest])
}
```

---

## 4. Pièges courants et compromis

- **Copie coûteuse involontaire** : passer un grand tableau (ex. `[1 << 20]byte`, soit 1 MiB) par valeur dans une fonction ou dans une boucle `for _, v := range bigArray` copie l'intégralité du tableau (note : `for i := range bigArray` ne copie pas le tableau). Utilisez un pointeur `*[N]T` ou une slice `[]T`.
- **Incompatibilité de types entre longueurs** : impossible d'écrire une fonction générique en taille qui accepte à la fois `[3]int` et `[5]int` directement. Si la longueur peut varier, acceptez une slice `[]int`.
- **Confusion `[...]T` vs `[]T`** : `[...]int{1, 2, 3}` crée un **tableau** `[3]int` ; `[]int{1, 2, 3}` crée une **slice** `[]int`. L'omission des trois points change radicalement la sémantique (type valeur vs descripteur de slice).
- **Compromis mémoire** : un tableau offre une disposition contiguë sans surcoût d'en-tête et favorise l'allocation sur la pile, mais perd toute flexibilité de redimensionnement.

---

## 5. Vérification

1. Pourquoi le code suivant ne compile-t-il pas ?
   ```go
   func sum(a [3]int) int { return a[0] + a[1] + a[2] }
   x := [4]int{1, 2, 3, 4}
   _ = sum(x)
   ```
2. Quelle est la différence en mémoire et en coût d'exécution entre `for i, v := range bigArr` et `for i := range bigArr` lorsque `bigArr` est de type `[10000]int64` ?
3. **Mini-exercice** : écrivez une fonction `countASCII(s string) [128]int` qui compte les occurrences de chaque octet ASCII (`< 128`) dans `s` sans utiliser de `map`, puis vérifiez que deux chaînes anagrammes produisent des tableaux égaux avec `==`.

---

## 6. À retenir

- Un tableau `[N]T` a une longueur fixe intégrée à son type et occupe `N × sizeof(T)` octets contigus.
- C'est un **type valeur** : toute affectation ou passage par valeur copie l'ensemble des éléments.
- Deux tableaux `[N]T` sont comparables avec `==`/`!=` (si `T` est comparable) et utilisables comme clés de `map`.
- En pratique, utilisez les tableaux pour les tailles fixes connues à la compilation (`[32]byte`, `[16]byte`, tampons de pile) et les **slices** pour tout le reste.

### Références fiables

- *The Go Programming Language Specification* — [Array types](https://go.dev/ref/spec#Array_types)
- *Effective Go* — [Arrays](https://go.dev/doc/effective_go#arrays)
- *The Go Programming Language* (Donovan & Kernighan), Chapitre 4.1 — *Arrays*

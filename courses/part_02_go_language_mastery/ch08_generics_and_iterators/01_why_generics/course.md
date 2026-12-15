# 8.1. Pourquoi les génériques en Go : problèmes résolus et limites

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes
- **Point du sommaire** : `8.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Avant Go 1.18, Go ne disposait pas de polymorphisme paramétrique (génériques). Lorsqu'un algorithme ou une structure de données fonctionnait de manière identique sur plusieurs types concrets — par exemple trier un slice, filtrer des éléments, inverser un slice ou implémenter une pile LIFO — un développeur n'avait que trois options imparfaites :

1. **Dupliquer le code** pour chaque type (`MinInt`, `MinFloat64`, `MinString`, etc.).
2. **Utiliser `any` (`interface{}`)** avec des *type assertions* (ou `reflect`), en perdant la vérification statique des types à la compilation et en introduisant des allocations mémoire supplémentaires (*boxing*).
3. **Générer du code** via `go generate`, au prix d'une étape de build supplémentaire et de fichiers générés à maintenir.

Les **génériques** (introduits dans **Go 1.18**) permettent de paramétrer des fonctions et des types par un ou plusieurs **paramètres de type** vérifiés statiquement à la compilation, sans sacrifier la lisibilité ni la sécurité de typage.

---

## 2. Explication structurée

### 2.1. Les trois problèmes résolus par les génériques

| Problème avant Go 1.18 | Conséquence technique | Solution apportée par les génériques |
| :--- | :--- | :--- |
| **Duplication de fonctions utilitaires** | Fonctions répétées (`ContainsInt`, `ContainsString`, `KeysStringInt`, …) ; coût de maintenance élevé | Une seule fonction paramétrée (`slices.Contains[S ~[]E, E comparable]`, `maps.Keys`) |
| **Perte de sécurité de type avec `any`** | Erreurs détectées uniquement au runtime (`panic` sur type assertion), conversions manuelles et coût d'allocation d'interface | Vérification complète à la compilation ; aucune type assertion nécessaire côté appelant |
| **Structures de données génériques** | `container/list` et `container/heap` manipulaient `any`, obligeant à caster chaque valeur extraite | Types paramétrés sûrs statiquement (`Stack[T]`, `Set[T]`, `Cache[K, V]`) |

### 2.2. Impact direct dans la bibliothèque standard

L'introduction des génériques a permis d'ajouter des packages standards modernes qui éliminent une grande partie du code répétitif :

- **`slices`** (Go 1.21+) : `slices.Contains`, `slices.Sort`, `slices.SortFunc`, `slices.BinarySearch`, `slices.Compact`, `slices.Clone`, `slices.Collect`.
- **`maps`** (Go 1.21+) : `maps.Clone`, `maps.Equal`, `maps.Keys`, `maps.Values`, `maps.Collect`.
- **`cmp`** (Go 1.21+) : contrainte `cmp.Ordered`, fonctions `cmp.Compare`, `cmp.Less`, `cmp.Or`.
- **`sync`** (Go 1.21+) : `sync.OnceValue[T]`, `sync.OnceValues[T1, T2]`.
- **`iter`** (Go 1.23+) : `iter.Seq[V]`, `iter.Seq2[K, V]`, `iter.Pull`, `iter.Pull2`.
- **Fonctions intégrées `min` et `max`** (Go 1.21+) : acceptent tout type ordonné (`cmp.Ordered`).

### 2.3. Fonctionnement au niveau du compilateur (GCShape stenciling)

En Go, les génériques ne sont ni purement effacés à l'exécution (comme en Java avec *type erasure*) ni systématiquement monomorphisés pour chaque type concret (comme en C++ ou Rust). Le compilateur Go utilise une stratégie hybride appelée **GCShape stenciling avec dictionnaires** :

1. Le compilateur regroupe les arguments de type ayant la même **forme mémoire vis-à-vis du Garbage Collector (*GC shape*)** : par exemple, tous les types pointeurs (`*int`, `*User`, `*bytes.Buffer`) partagent le même code machine généré.
2. Les opérations qui dépendent du type exact (comme l'appel d'une méthode ou la taille exacte d'une conversion) passent par un **dictionnaire** passé implicitement à la fonction.
3. **Conséquence pratique** :
   - Les temps de compilation restent rapides et la taille des binaires n'explose pas (contrairement à une monomorphisation complète).
   - Les opérations sur les valeurs primitives (`int`, `float64`, `string`) évitent le *boxing* dans une interface `any`.
   - Dans des boucles très chaudes appelant des méthodes via un paramètre de type, l'appel via dictionnaire empêche parfois l'*inlining* : il faut toujours mesurer (`go test -bench`) si la performance est critique.

### 2.4. Limites volontaires des génériques en Go

La conception des génériques en Go privilégie la simplicité du langage et de la spécification. Plusieurs fonctionnalités présentes dans d'autres langages sont **intentionnellement absentes** :

1. **Pas de paramètres de type sur les méthodes** : une méthode peut utiliser les paramètres de type de son récepteur (`func (s *Stack[T]) Push(v T)`), mais ne peut pas déclarer ses propres paramètres de type (`func (s *Stack[T]) Map[U any](...)` est interdit). Il faut écrire une fonction libre `Map[T, U any](s *Stack[T], fn func(T) U)`.
2. **Pas de spécialisation** : impossible d'écrire une implémentation générique par défaut et une implémentation surchargée spécifique pour `string` ou `int` (en dehors d'un *type switch* explicite après conversion vers `any`).
3. **Pas de covariance/contravariance sur les conteneurs** : `[]int` n'est pas convertible en `[]any`, et `Stack[MyError]` n'est pas un sous-type de `Stack[error]`.
4. **Pas de paramètres non-types (constantes génériques)** : impossible de paramétrer la taille d'un tableau fixe à la compilation comme `[N]T` (contrairement à Rust ou C++).
5. **Pas d'opérateurs personnalisés** : les opérateurs (`+`, `<`, `==`) ne sont pas surchargeables ; ils ne s'appliquent qu'aux types intégrés (et types dérivés) autorisés par la contrainte.

---

## 3. Pratique / Code

Comparaison directe des trois approches historiques pour une fonction `Contains` :

```go
package main

import (
	"fmt"
	"slices"
)

// Approche 1 (pré-Go 1.18) : duplication par type.
func ContainsInt(items []int, target int) bool {
	for _, v := range items {
		if v == target {
			return true
		}
	}
	return false
}

// Approche 2 (pré-Go 1.18) : interface vide any.
// Problème : l'appelant doit convertir son slice en []any, et une erreur
// de type (ex. chercher une string dans un []int) compile sans erreur.
func ContainsAny(items []any, target any) bool {
	for _, v := range items {
		if v == target {
			return true
		}
	}
	return false
}

// Approche 3 (Go 1.18+) : fonction générique typée statiquement.
func Contains[T comparable](items []T, target T) bool {
	for _, v := range items {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	nums := []int{10, 20, 30}
	words := []string{"go", "generics", "iter"}

	fmt.Println(ContainsInt(nums, 20))           // true
	fmt.Println(Contains(nums, 20))              // true (T inféré comme int)
	fmt.Println(Contains(words, "iter"))         // true (T inféré comme string)
	fmt.Println(slices.Contains(words, "rust"))  // false (bibliothèque standard)

	// Erreur de compilation immédiate avec les génériques :
	// Contains(nums, "20") // cannot use "20" (untyped string constant) as int
}
```

---

## 4. Pièges courants et compromis

- **Sur-généralisation prématurée** : ne pas écrire du code générique tant qu'il n'existe pas un besoin réel d'opérer sur plusieurs types avec un algorithme identique. Le principe idiomatique en Go reste : *« écrire du code concret d'abord, abstraire ensuite si la duplication devient réelle »*.
- **Confondre génériques et interfaces** : si la fonction ne fait qu'appeler une méthode d'un comportement (ex. `io.Reader`), une interface classique suffit et reste plus simple (détaillé au point `8.6`).
- **Réinventer la bibliothèque standard** : avant d'écrire vos propres helpers génériques (`Contains`, `Sort`, `Clone`, `Keys`, `Min`, `Max`), vérifiez toujours les packages `slices`, `maps`, `cmp` et les builtins `min`/`max`.

---

## 5. Vérification

1. Pourquoi une fonction acceptant `[]any` ne peut-elle pas recevoir directement un `[]int` en Go ?
2. Pourquoi la signature `func (c *Cache[K, V]) Transform[R any](fn func(V) R) R` ne compile-t-elle pas en Go, et comment contourner proprement cette limite ?
3. Quelle différence existe-t-il entre la compilation des génériques en Go (*GCShape stenciling*) et la monomorphisation complète en C++/Rust en termes de temps de compilation et de taille de binaire ?

---

## 6. À retenir

- Les génériques (Go 1.18+) introduisent le **polymorphisme paramétrique** vérifié statiquement à la compilation, supprimant la duplication de code et les conversions non sûres via `any`.
- La bibliothèque standard moderne (`slices`, `maps`, `cmp`, `iter`) repose directement sur les génériques : utilisez-la en priorité.
- Go impose des limites volontaires (pas de méthodes avec leurs propres paramètres de type, pas de spécialisation, pas de constantes comme paramètres de type) pour préserver la simplicité du langage et la rapidité de compilation.

### Références fiables

- *The Go Programming Language Specification — Type parameters* : `go.dev/ref/spec#Type_parameter_declarations`
- Blog officiel Go — *An Introduction To Generics* (Robert Griesemer & Ian Lance Taylor, 2022) : `go.dev/blog/intro-generics`
- Blog officiel Go — *When To Use Generics* (Ian Lance Taylor, 2022) : `go.dev/blog/when-generics`
- Documentation standard `slices`, `maps`, `cmp` : `pkg.go.dev/slices`, `pkg.go.dev/maps`, `pkg.go.dev/cmp`

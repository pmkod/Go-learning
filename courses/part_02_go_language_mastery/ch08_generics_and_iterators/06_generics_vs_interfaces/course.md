# 8.6. Quand utiliser les génériques vs les interfaces

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes
- **Point du sommaire** : `8.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

Go dispose de deux mécanismes de polymorphisme complémentaires :
- Les **interfaces** (polymorphisme dynamique / comportemental) : une fonction appelle des **méthodes** sur une valeur dont le type concret peut varier à l'exécution.
- Les **génériques** (polymorphisme paramétrique / statique) : une fonction ou une structure de données applique le **même code** à différents types connus à la compilation, en préservant le type exact sans *type assertion*.

Choisir le mauvais outil alourdit les signatures, complique la lecture ou nuit à la flexibilité des API. La règle d'ingénierie en Go consiste à choisir selon **ce qui varie** : le comportement (implémentation différente par type → interface) ou la représentation de données (algorithme identique sur des types différents → génériques).

---

## 2. Explication structurée

### 2.1. Tableau de décision : Interfaces vs Génériques

| Critère | Privilégier une **Interface** | Privilégier les **Génériques** |
| :--- | :--- | :--- |
| **Ce qui varie** | L'**implémentation** d'une opération selon le type (ex. `io.Reader` pour fichier, socket TCP, buffer mémoire) | Le **type des données** manipulées par un algorithme ou un conteneur identique |
| **Opérations utilisées** | Appels de **méthodes** uniquement | Opérateurs (`==`, `<`, `+`), indexation de slice/map, ou préservation du type concret en sortie |
| **Collections hétérogènes** | **Oui** (`[]io.Closer`, `[]http.Handler`) : des types concrets différents coexistent dans le même slice | **Non** : un `[]T` est strictement homogène (tous les éléments ont le même type `T`) |
| **Type de retour** | Retourne une interface (perte du type concret, type assertion nécessaire si l'appelant en a besoin) | Préserve le **type concret exact** (`func Clone[S ~[]E, E any](s S) S`) |
| **Découplage / tests** | Idéal pour l'injection de dépendances (`UserRepository`, `Clock`, `Mailer`) et les doublures de test (*stubs*/*fakes*) | Rarement adapté aux dépendances métier ; préférer des interfaces simples |
| **Coût à l'exécution** | Dispatch dynamique via `itable` + allocation possible sur le tas lors du *boxing* | Pas de *boxing* pour les types valeurs ; code spécialisé par *GC shape* |

### 2.2. Les trois cas où les génériques sont clairement le bon choix

D'après la recommandation officielle de l'équipe Go (*When To Use Generics*, Ian Lance Taylor) :

1. **Fonctions opérant sur les conteneurs intégrés** (slices, maps, channels) sans dépendre du type des éléments :
   - Exemples : `slices.Contains`, `slices.SortFunc`, `maps.Keys`, `Filter`, `Chunk`.
2. **Structures de données génériques réutilisables** :
   - Exemples : `Stack[T]`, `Set[K]`, `RingBuffer[T]`, `LRUCache[K, V]`, arbres binaires, graphes.
3. **Éliminer une duplication exacte de code sur plusieurs types concrets** (notamment avec des types numériques ou des types nommés via `~T`) :
   - Exemple : `Clamp[T cmp.Ordered](v, lo, hi T) T`, `Sum[T Number](vals []T) T`.

### 2.3. Les trois cas où les interfaces restent le bon choix

1. **Appeler uniquement des méthodes sur un paramètre** :
   ```go
   // BON : simple, idiomatique, accepte tout io.Reader (y compris hétérogène)
   func ReadAll(r io.Reader) ([]byte, error)

   // INUTILEMENT GÉNÉRIQUE : aucun bénéfice de typage en sortie
   func ReadAllGeneric[R io.Reader](r R) ([]byte, error)
   ```
2. **Implémentations différentes selon le type concret** :
   - Exemple : `encoding/json.Marshaler`, `http.Handler`, `sql.Scanner`, dépôts de données (`PostgresUserStore` vs `InMemoryUserStore`). Si chaque type a besoin d'une logique propre, utilisez une interface.
3. **Collections hétérogènes** :
   - Exemple : enregistrer plusieurs tâches de nettoyage de types différents (`[]func() error` ou `[]io.Closer`).

### 2.4. Combiner génériques et interfaces (le cas légitime)

Il existe un cas précis où contraindre un paramètre de type par une interface basique apporte un réel bénéfice : **lorsque vous devez préserver le type concret dans la valeur de retour** ou **manipuler un slice de ce type concret** (`[]T`).

Exemple concret :
- Une fonction `func PrintAll(items []fmt.Stringer)` **ne peut pas** recevoir un `[]time.Duration` directement (car `[]time.Duration` n'est pas assignable à `[]fmt.Stringer` en Go).
- En revanche, `func PrintAll[T fmt.Stringer](items []T)` accepte directement `[]time.Duration` sans copie ni conversion de slice.

De même, `func MaxByString[T fmt.Stringer](a, b T) T` retourne directement un `time.Duration` (et non un `fmt.Stringer`).

---

## 3. Pratique / Code

Illustration côte à côte des bons et mauvais usages :

```go
package main

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// 1. INTERFACE : seul le comportement Read compte. Pas besoin de générique.
func CountBytes(r io.Reader) (int64, error) {
	return io.Copy(io.Discard, r)
}

// 2. GÉNÉRIQUE + CONTRAINTE D'INTERFACE : nécessaire ici car []time.Duration
// n'est pas assignable à []fmt.Stringer en Go.
func JoinStringers[T fmt.Stringer](items []T, sep string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = item.String()
	}
	return strings.Join(parts, sep)
}

// 3. GÉNÉRIQUE : préserve le type concret en sortie (retourne T, pas any).
func FirstOrDefault[T any](items []T, fallback T) T {
	if len(items) == 0 {
		return fallback
	}
	return items[0]
}

func main() {
	n, _ := CountBytes(strings.NewReader("bonjour go"))
	fmt.Println("bytes:", n)

	durations := []time.Duration{500 * time.Millisecond, 2 * time.Second}
	fmt.Println("durations:", JoinStringers(durations, ", "))

	first := FirstOrDefault(durations, time.Second)
	fmt.Println("first (type exact time.Duration):", first.Milliseconds(), "ms")
}
```

---

## 4. Pièges courants et compromis

- **Remplacer `func f(r io.Reader)` par `func f[R io.Reader](r R)`** : cela complique la signature, empêche d'utiliser `f` comme valeur de fonction non instanciée (`var fn func(io.Reader) = f` devient impossible sans instancier `R`), et ne garantit aucun gain de performance mesurable (parfois même une légère régression via le dictionnaire générique). Ne faites cela que si un benchmark prouve un gain concret d'évitement d'allocation (*escape analysis*) sur un chemin critique.
- **Abuser des génériques pour l'architecture applicative** : paramétrer un `Handler[Service, Store, Tx]` alors que de simples interfaces de dépendances suffisent rend le code difficile à lire et à faire évoluer.
- **Oublier la règle de simplicité** : si vous n'avez aujourd'hui qu'un seul type concret, écrivez une fonction concrète. Introduisez une interface quand vous avez besoin de découpler un comportement (ou de tester une frontière I/O), et des génériques quand vous constatez une vraie duplication d'algorithme ou de conteneur sur plusieurs types.

---

## 5. Vérification

1. Pourquoi `func FormatAll[T fmt.Stringer](items []T) []string` est-elle un usage légitime d'une contrainte d'interface, alors que `func FormatOne[T fmt.Stringer](item T) string` est généralement inutilement générique ?
2. Vous concevez un package de stockage qui doit supporter PostgreSQL en production et un dépôt en mémoire dans les tests unitaires. Choisissez-vous une interface ou un type générique ? Justifiez techniquement.
3. Vous concevez un cache LRU générique en mémoire capable d'associer n'importe quelle clé comparable à n'importe quelle valeur. Choisissez-vous une interface (`any`) ou un type générique (`Cache[K comparable, V any]`) ? Justifiez.

---

## 6. À retenir

- **Interfaces** = varier le **comportement** (implémentations différentes, collections hétérogènes, injection de dépendances, frontières I/O).
- **Génériques** = partager le **même algorithme ou la même structure de données** sur plusieurs types en conservant la sécurité de type statique et le type concret en sortie.
- Ne rendez jamais générique une fonction qui ne fait qu'appeler une méthode d'une interface sur un seul paramètre sans retourner `T` ni recevoir `[]T`.
- Écrivez du code concret d'abord ; n'introduisez des génériques que lorsqu'ils suppriment une duplication réelle ou éliminent des *type assertions* dangereuses.

### Références fiables

- Blog officiel Go — *When To Use Generics* (Ian Lance Taylor, 2022) : `go.dev/blog/when-generics`
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi) — Erreur #9 : *Being confused about when to use generics*
- *Effective Go* — Interfaces and types : `go.dev/doc/effective_go#interfaces`

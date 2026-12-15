# Synthèse — Chapitre 8 : Génériques et itérateurs modernes

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 8 — Génériques et itérateurs modernes (`8.1` à `8.6`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[8.1 — Pourquoi les génériques](./01_why_generics/course.md)** | Polymorphisme paramétrique statique (Go 1.18+) ; élimine la duplication et le *boxing* `any` ; packages standards `slices`, `maps`, `cmp`, `iter` ; compilation par *GCShape stenciling* avec dictionnaires ; limites volontaires (pas de paramètres de type sur les méthodes, pas de spécialisation, pas de constantes génériques `[N]T`). |
| **[8.2 — Fonctions génériques](./02_generic_functions/course.md)** | Syntaxe `func F[T any](x T) T` ; conventions de nommage (`T`, `E`, `S`, `K`, `V`) ; instanciation explicite vs inférence ; valeur zéro générique via `var zero T` ; opérations autorisées avec `any`. |
| **[8.3 — Contraintes, `comparable`, `~T` et unions](./03_type_constraints_and_unions/course.md)** | Interfaces comme ensembles de types (*type sets*) ; `comparable` (`==`, `!=`, clés de `map`) ; unions (`A \| B`) et intersections (lignes multiples) ; approximation de type sous-jacent `~T` pour accepter les types nommés ; `cmp.Ordered`, `cmp.Compare`, `cmp.Less` ; contrainte liée `S ~[]E`. |
| **[8.4 — Types génériques et inférence](./04_generic_types_and_inference/course.md)** | Structures paramétrées (`Stack[T]`, `Set[K]`, alias génériques Go 1.24+) ; méthodes reprenant le récepteur `Stack[T]` ; remise à zéro (`var zero T`) dans `Pop` pour éviter les fuites GC ; instanciation explicite obligatoire sur les variables, inférence via constructeurs `NewSet(...)` et contraintes. |
| **[8.5 — Itérateurs et `range` sur fonction](./05_iterators_and_range_over_func/course.md)** | `iter.Seq[V]` (`func(yield func(V) bool)`) et `iter.Seq2[K, V]` (Go 1.23+) ; vérification obligatoire `if !yield(...) { return }` ; composition paresseuse (`Filter`, `Map`, `Take`) sans allocations intermédiaires ; `slices.Collect`, `maps.Keys`, `strings.Lines` ; `iter.Pull` + `defer stop()`. |
| **[8.6 — Génériques vs interfaces](./06_generics_vs_interfaces/course.md)** | Interfaces pour varier le comportement, les collections hétérogènes et l'injection de dépendances ; génériques pour les algorithmes de collections, les conteneurs typés et la préservation du type concret en sortie (`[]T`, retour `T`). |

---

## Antisèche syntaxique rapide

```go
// 1. Fonction générique avec contrainte union + approximation de type sous-jacent
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](vals []T) T {
	var total T
	for _, v := range vals {
		total += v
	}
	return total
}

// 2. Préserver le type exact d'un slice nommé
func Unique[S ~[]E, E comparable](items S) S { /* ... */ return items }

// 3. Type générique et méthode (pas de contrainte répétée sur le récepteur)
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// 4. Itérateur fonctionnel (Go 1.23+)
func Range(start, end int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; i < end; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// 5. Conversion push -> pull
next, stop := iter.Pull(Range(0, 10))
defer stop()
v, ok := next()
```

---

## Checklist de validation avant de passer au Chapitre 9

- [ ] Je sais expliquer quand utiliser `any`, `comparable`, `cmp.Ordered` et `~T` dans une contrainte de type.
- [ ] Je sais pourquoi les méthodes ne peuvent pas avoir leurs propres paramètres de type et comment écrire une fonction libre à la place.
- [ ] Je sais écrire une structure générique (`Stack[T]`, `Set[K]`) sans fuite mémoire sur les slices lors du retrait d'éléments.
- [ ] Je sais écrire un itérateur `iter.Seq[V]` / `iter.Seq2[K, V]` qui respecte le protocole `yield` et convertir un flux avec `iter.Pull` + `defer stop()`.
- [ ] J'ai exécuté les tests des modules d'exercices [`8.3`](./03_type_constraints_and_unions/exercises/), [`8.4`](./04_generic_types_and_inference/exercises/) et [`8.5`](./05_iterators_and_range_over_func/exercises/) avec `gofmt`, `go vet` et `go test -v -race ./...`.

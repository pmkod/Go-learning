# Synthèse — Chapitre 4 : Fonctions, pointeurs et gestion mémoire de base

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base (`4.1` à `4.8`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[4.1 — Fonctions et retours multiples](./01_functions_and_multiple_returns/course.md)** | Syntaxe `func`, factorisation des types de paramètres, absence de surcharge et de paramètres par défaut ; retours multiples natifs (`(T, error)`, `(T, bool)`) ; identifiant blanc `_` (ne jamais masquer une erreur) ; chaînage `g(f())`. |
| **[4.2 — Valeurs de retour nommées](./02_named_return_values/course.md)** | Variables de retour pré-déclarées à leur valeur zéro ; tout ou rien dans une signature ; deux usages idiomatiques (clarté de signature pour types identiques + modification de `err` dans `defer`) ; éviter les *naked returns* et le *shadowing* (`:=`). |
| **[4.3 — Fonctions variadiques (`...T`)](./03_variadic_functions/course.md)** | Dernier paramètre uniquement, vu comme `[]T` dans le corps ; appel sans argument (`nil`), avec valeurs individuelles ou dépliage `slice...` (partage le même tableau sous-jacent) ; imposer >= 1 argument via `(first T, rest ...T)` ; relayer avec `args...`. |
| **[4.4 — Fonctions de première classe et closures](./04_first_class_functions_and_closures/course.md)** | Fonctions comme valeurs (`func(...) ...`), valeur zéro `nil`, comparables uniquement à `nil` ; capture **par référence** dans les closures ; motif *functional options* ; variable de boucle `for` par itération depuis Go 1.22+. |
| **[4.5 — Instruction `defer`](./05_defer_statement/course.md)** | Exécution garantie à la sortie de la fonction englobante (pas du bloc) ; ordre **LIFO** ; arguments évalués **immédiatement** à l'enregistrement ; capture d'erreur de `Close()` via retour nommé + `errors.Join` ; éviter `defer` directement en boucle ; contourné par `os.Exit`. |
| **[4.6 — Pointeurs (`&`, `*`, `new`) et `nil`](./06_pointers_and_nil/course.md)** | `*T`, opérateur d'adresse `&x`, déréférencement `*p`, allocation `new(T)` vs `&T{}` ; déréférencement automatique sur struct (`p.Field`) ; valeur zéro `nil` (vérifier avant accès) ; pas d'arithmétique de pointeurs ; retourner `&x` est sûr en Go. |
| **[4.7 — Passage par valeur vs pointeur](./07_value_vs_pointer_semantics/course.md)** | Tout est passé par valeur en Go (`*T` copie une adresse de 8 octets en 64 bits) ; `slice`, `map`, `chan`, `string`, `func` sont déjà des descripteurs légers ; choisir d'abord par sémantique (isolation vs mutation / `sync.Mutex` non copiable), puis mesurer. |
| **[4.8 — Pile (*stack*) vs tas (*heap*)](./08_stack_vs_heap/course.md)** | Pile dynamique par goroutine (quasi gratuite, hors GC) vs tas partagé (géré par le GC) ; **analyse d'échappement** du compilateur (partage vers le bas → pile, partage vers le haut / taille élevée / closure → tas) ; diagnostic via `go build -gcflags="-m"`. |

---

## Antisèche des commandes et idiomes clés

```go
// Retour nommé + defer + errors.Join pour ne jamais perdre une erreur de fermeture
func writeFile(r io.WriteCloser, data []byte) (err error) {
	defer func() {
		if cErr := r.Close(); cErr != nil {
			err = errors.Join(err, cErr)
		}
	}()
	_, err = r.Write(data)
	return err
}
```

```bash
# Inspecter l'analyse d'échappement (pile vs tas)
go build -gcflags="-m" .
go build -gcflags="-m -m" .

# Vérifier formatage, analyse statique et tests avec détecteur de races
test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./...
```

---

## Checklist de validation avant de passer au Chapitre 5

- [ ] Je sais écrire des fonctions à retours multiples idiomatiques `(T, error)` et éviter le masquage d'erreurs ou le *shadowing* sur les retours nommés.
- [ ] Je comprends la différence entre `f(slice...)` et `f(a, b, c)` dans une fonction variadique, et pourquoi muter le paramètre peut affecter l'appelant.
- [ ] J'ai exécuté les tests des modules d'exercices [`4.4`](./04_first_class_functions_and_closures/exercises/), [`4.5`](./05_defer_statement/exercises/) et [`4.8`](./08_stack_vs_heap/exercises/) avec `go test -v -race ./...`.
- [ ] Je sais expliquer quand `defer` évalue ses arguments, pourquoi il ne faut pas le placer tel quel dans une boucle, et comment inspecter les échappements mémoire avec `go build -gcflags="-m"`.

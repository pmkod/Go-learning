# Synthèse — Chapitre 6 : Méthodes, interfaces et système de types

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types (`6.1` à `6.9`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[6.1 — Méthodes et récepteurs](./01_methods_and_receivers/course.md)** | Syntaxe `func (r T) M(...)` ; récepteur sur tout type défini local (hors pointeur/interface) ; nommage court et cohérent (jamais `this`/`self`) ; *method values* (`v.M`) vs *method expressions* (`T.M`) ; appel légal sur pointeur `nil` si la méthode gère `r == nil`. |
| **[6.2 — *Value* vs *pointer receiver* et *method sets*](./02_value_vs_pointer_receivers/course.md)** | *Method set* de `T` (méthodes `T`) vs `*T` (méthodes `T` et `*T`) ; satisfaction d'interface basée strictement sur le *method set* ; adressage automatique uniquement sur expressions adressables (pas sur `m[k]`) ; critères de choix (mutation, `sync.Mutex`, taille, cohérence). |
| **[6.3 — Définitions et alias de types](./03_type_definitions_and_aliases/course.md)** | `type T U` crée un type distinct sans hériter des méthodes de `U` (sûreté métier, méthodes sur types primitifs/fonctions) ; `type T = U` crée un synonyme exact (refactorisation progressive, `byte`, `rune`, `any`, alias génériques Go 1.24+). |
| **[6.4 — Interfaces et satisfaction implicite](./04_interfaces_and_implicit_satisfaction/course.md)** | Vérification statique sans `implements` ; interfaces définies **côté consommateur** ; assertion de conformité à la compilation `var _ Interface = (*Type)(nil)` ; éviter les interfaces prématurées. |
| **[6.5 — Interfaces de la bibliothèque standard](./05_standard_library_interfaces/course.md)** | `fmt.Stringer` (`String() string`) ; `error` (`Error() string`) ; `io.Reader` (traiter `p[:n]` **avant** `err`/`io.EOF`) ; `io.Writer` (ne jamais muter `p`, erreur obligatoire si `n < len(p)`) ; `sort.Interface` vs `slices.SortFunc`. |
| **[6.6 — Petites interfaces et composition](./06_small_interfaces_and_composition/course.md)** | Interfaces de 1 à 3 méthodes ; composition par imbrication (`io.ReadWriter`, `io.ReadCloser`) ; règle « accepter des interfaces, retourner des structs » et ses exceptions légitimes (`error`, `context.Context`, `io.LimitReader`). |
| **[6.7 — `any`, *type assertions* et *type switches*](./07_empty_interface_assertions_switches/course.md)** | `type any = interface{}` ; forme sûre `v, ok := x.(T)` ; assertion interface → interface (ex. `io.StringWriter`) ; `switch v := x.(type)` (cas multi-types garde le type d'interface) ; `[]T` non assignable à `[]any`. |
| **[6.8 — Internals d'interface et piège *typed `nil`*](./08_interface_internals_and_typed_nil/course.md)** | Structure 2 mots (16 octets en 64 bits) : `eface(_type, data)` et `iface(tab *itab, data)` ; interface `nil` ssi type dynamique **et** valeur dynamique sont `nil` ; ne jamais retourner `var err *MyError = nil` comme `error` ; `panic` sur `==` de types dynamiques non comparables. |
| **[6.9 — Composition vs héritage](./09_composition_vs_inheritance/course.md)** | Pas de classes ni de dispatch virtuel sur *struct embedding* ; réutilisation par composition, polymorphisme par interfaces ; champs nommés privés par défaut (surtout pour `sync.Mutex`) ; injection d'interfaces et décorateurs. |

---

## Antisèche technique

```go
// 1. Vérification statique de satisfaction d'interface (zéro allocation)
var _ io.Writer = (*MyWriter)(nil)

// 2. Distinction type défini vs alias
type UserID int64      // nouveau type distinct (conversion explicite requise)
type AliasID = int64   // exactement le même type qu'int64

// 3. Type assertion sûre (comma ok) et détection de capacité optionnelle
if sw, ok := w.(io.StringWriter); ok {
    _, err = sw.WriteString(s)
}

// 4. Éviter le piège du typed nil lors du retour d'une erreur
func Validate(s string) error {
    if s == "" {
        return &ValidationError{Field: "s"}
    }
    return nil // toujours retourner nil littéral (jamais un *ValidationError nil)
}
```

---

## Checklist de validation avant de passer au Chapitre 7

- [ ] Je sais expliquer la différence entre le *method set* de `T` et celui de `*T`, et pourquoi `m[k].Mutate()` ne compile pas.
- [ ] Je sais quand utiliser `type T U` plutôt que `type T = U`.
- [ ] Je conçois de petites interfaces côté consommateur et je vérifie leur satisfaction avec `var _ I = (*T)(nil)`.
- [ ] J'ai exécuté et compris les 3 modules d'exercices : [`6.2`](./02_value_vs_pointer_receivers/exercises/), [`6.5`](./05_standard_library_interfaces/exercises/) et [`6.8`](./08_interface_internals_and_typed_nil/exercises/) avec `gofmt`, `go vet` et `go test -v -race ./...`.
- [ ] Je sais expliquer en termes de `(tab, data)` pourquoi une interface contenant un pointeur `nil` n'est pas égale à `nil`.

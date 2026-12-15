# Synthèse — Chapitre 3 : Syntaxe, types fondamentaux et contrôle de flux

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (`3.1` à `3.13`)

---

## Points essentiels du chapitre

### 3A — Premiers pas en Go

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[3.1 — Structure d'un programme](./01_program_structure/course.md)** | Ordre `package` → `import` → déclarations ; `package main` + `func main()` pour un exécutable ; imports inutilisés = erreur de compilation ; visibilité par casse (Majuscule = exporté, minuscule = interne au package) ; accolades `{` sur la même ligne (point-virgule automatique) ; patron `main()` → `run() error`. |
| **[3.2 — Variables, portée et valeurs zéro](./02_variables_scope_zero_values/course.md)** | `var` (partout) vs `:=` (dans une fonction, au moins une nouvelle variable) ; variable locale inutilisée = erreur de compilation ; valeurs zéro garanties (`0`, `false`, `""`, `nil`) ; portée lexicale par bloc ; piège du *variable shadowing*. |
| **[3.3 — Constantes et `iota`](./03_constants_and_iota/course.md)** | Constantes scalaires évaluées à la compilation ; constantes non typées (précision arbitraire et adaptation au type cible) ; générateur séquentiel `iota` (énumérations avec valeur zéro sentinelle `Unknown`, masques de bits `1 << iota`). |
| **[3.4 — Types fondamentaux et conversions](./04_basic_types_and_conversions/course.md)** | `int`/`uint` (largeur plateforme), `int8..64`, `uint8..64`, `float32/64`, `bool`, alias exacts `byte` (`uint8`) et `rune` (`int32`) ; aucune conversion implicite (`T(v)` obligatoire) ; débordements silencieux ; `strconv.Itoa(n)` au lieu de `string(n)` ; entiers (centimes) plutôt que `float64` pour la monnaie. |
| **[3.5 — Chaînes, UTF-8, `byte` et `rune`](./05_strings_utf8_bytes_runes/course.md)** | `string` = séquence immuable d'octets (en-tête 16 octets) ; `len(s)` et `s[i]` opèrent en **octets** ; `for range s` et `unicode/utf8` opèrent en **runes** ; `strings.Builder` pour concaténer en $O(n)$ ; `strings.Clone` contre la rétention mémoire. |
| **[3.6 — Opérateurs](./06_operators/course.md)** | Arithmétique (`%` prend le signe du dividende), `++`/`--` uniquement en instructions postfixées ; bit à bit (`&`, `\|`, `^`, `&^` *AND NOT*, `<<`, `>>`) ; 5 niveaux de précédence binaire ; court-circuit logique (`&&`, `\|\|`) ; `slices.Equal`/`maps.Equal` pour comparer slices et maps. |
| **[3.7 — Entrées/sorties avec `fmt`](./07_basic_io_with_fmt/course.md)** | Familles `Print*` (`stdout`), `Sprint*` (`string`), `Fprint*` (`io.Writer` dont `os.Stderr`) ; verbes clés (`%v`, `%+v`, `%#v`, `%T`, `%d`, `%f`, `%s`, `%q`, `%t`, `%x`, `%p`) ; `go vet` vérifie les formats ; `bufio.Scanner` préféré à `fmt.Scan` en production. |
| **[3.8 — Lire les erreurs](./08_reading_compiler_and_runtime_errors/course.md)** | Distinguer erreur de compilation (`fichier:ligne:colonne`), erreur métier (`error` retournée) et panique runtime (`panic` + *stack trace*) ; corriger les erreurs de compilation de haut en bas ; lire une *stack trace* du haut vers le bas. |

### 3B — Contrôler le déroulement d'un programme

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[3.9 — Conditionnelles `if` / `else`](./09_conditionals_if_else/course.md)** | Condition strictement `bool`, pas de parenthèses, accolades obligatoires, pas d'opérateur ternaire `?:` ; instruction courte `if init; cond` à portée confinée ; retours précoces (*guard clauses*) sans `else` pour garder le chemin nominal à gauche. |
| **[3.10 — Instruction `switch`](./10_switch_statement/course.md)** | Pas de `fallthrough` implicite ; cas multiples (`case "GET", "HEAD":`) ; `switch` sans expression (`switch { ... }`) à la place des longues chaînes `if / else if` ; `fallthrough` explicite rare et sans réévaluation de condition ; `break` dans un `switch` ne quitte pas un `for` englobant. |
| **[3.11 — Boucle `for`](./11_for_loops/course.md)** | Unique mot-clé de boucle : forme classique (`for init; cond; post`), forme `while` (`for cond`), boucle infinie (`for { ... }`) ; affectation parallèle dans `init`/`post` ; éviter `uint` pour les boucles décroissantes ; variable de boucle par itération depuis Go 1.22. |
| **[3.12 — Boucle `for range`](./12_for_range_loops/course.md)** | Parcours unifié des slices/tableaux, `string` (runes + offset octet), `map` (ordre aléatoire → trier les clés), channels, entiers `for i := range n` (Go 1.22+) et itérateurs (Go 1.23+) ; la valeur `v` est une **copie** → passer par l'indice `s[i]` pour modifier en place. |
| **[3.13 — Contrôle de boucles et labels](./13_loop_control_and_labels/course.md)** | `continue` passe à l'itération suivante du `for` le plus interne (en exécutant `post`) ; `break` quitte le `for`/`switch`/`select` le plus interne ; étiquettes (`loop:`) pour `break loop` / `continue loop` sur une boucle englobante ; alternative idiomatique : extraire une fonction avec `return`. |

---

## Antisèche syntaxique rapide

```go
// Déclarations et constantes
var total int                 // valeur zéro explicite (0)
count := 10                   // déclaration courte (dans une fonction)
const (
	FlagRead uint8 = 1 << iota // 1
	FlagWrite                  // 2
)

// Conditionnelle avec instruction courte et guard clause
if n, err := strconv.Atoi(raw); err != nil {
	return err
} else {
	_ = n
}

// Switch sans expression (remplace if / else if / else)
switch {
case code >= 500:
	return "server error"
case code >= 400:
	return "client error"
default:
	return "ok"
}

// Boucles for et for range (Go 1.22+)
for i := range 5 { /* 0, 1, 2, 3, 4 */ }
for i := range items { items[i] *= 2 } // modification en place
```

---

## Exercices pratiques du chapitre

- [`05_strings_utf8_bytes_runes/exercises/`](./05_strings_utf8_bytes_runes/exercises/) — Découpage UTF-8 sûr, inversion par runes, comptage octets vs runes et `strings.Builder`.
- [`10_switch_statement/exercises/`](./10_switch_statement/exercises/) — Classification HTTP par `switch` sans expression et méthodes idempotentes par cas multiples.
- [`12_for_range_loops/exercises/`](./12_for_range_loops/exercises/) — Mutation en place par indice, tri déterministe de clés de map et `for range` sur entiers (Go 1.22+).

Pour exécuter tous les tests d'un exercice :

```bash
go vet ./... && go test -v -race ./...
```

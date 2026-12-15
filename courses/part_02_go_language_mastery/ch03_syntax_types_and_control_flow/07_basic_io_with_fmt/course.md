# 3.7. Entrées/sorties de base avec `fmt` (`Print`, `Println`, `Printf`, verbes de formatage)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

Le package standard **`fmt`** implémente le formatage de texte en sortie (équivalent moderne et sûr de `printf` en C) ainsi que la lecture formatée en entrée. Il est présent dans presque tous les programmes Go pour afficher des résultats sur `stdout`/`stderr`, construire des chaînes formatées ou enrichir des messages d'erreur.

Connaître les familles de fonctions (`Print*`, `Sprint*`, `Fprint*`) et les verbes de formatage essentiels évite les sorties illisibles, les erreurs de types et les problèmes de sécurité sur les chaînes de format.

---

## 2. Explication structurée

### 2.1. Les trois familles de fonctions de sortie

Le package `fmt` suit une convention de nommage parfaitement régulière :

| Préfixe | Destination | Fonctions | Retour |
| :--- | :--- | :--- | :--- |
| *(aucun)* | Sortie standard (`os.Stdout`) | `Print`, `Println`, `Printf` | `(n int, err error)` |
| **`S`** (*String*) | Retourne une `string` | `Sprint`, `Sprintln`, `Sprintf` | `string` |
| **`F`** (*File / io.Writer*) | Écrit dans n'importe quel `io.Writer` (`os.Stderr`, fichier, `bytes.Buffer`, `http.ResponseWriter`) | `Fprint`, `Fprintln`, `Fprintf` | `(n int, err error)` |

Différences entre les suffixes :
- **`Print`** : formate les arguments sans retour à la ligne final ; ajoute un espace entre deux opérandes uniquement si aucun des deux n'est une `string`.
- **`Println`** : ajoute **toujours** un espace entre les arguments et un retour à la ligne `\n` à la fin.
- **`Printf`** : formate selon une chaîne de format contenant des **verbes** (`%d`, `%s`, `%v`, etc.) ; n'ajoute **pas** de `\n` automatiquement.

Mention spéciale : **`fmt.Errorf("contexte: %w", err)`** construit une valeur `error` en enveloppant (*wrapping*) l'erreur d'origine pour qu'elle reste inspectable par `errors.Is` et `errors.As`.

### 2.2. Verbes de formatage essentiels

| Verbe | Usage | Exemple de sortie |
| :--- | :--- | :--- |
| `%v` | Format par défaut de n'importe quelle valeur | `{Alice 30}` |
| `%+v` | Pour une struct, affiche aussi les noms de champs | `{Name:Alice Age:30}` |
| `%#v` | Représentation en syntaxe Go (idéal pour le débogage) | `main.User{Name:"Alice", Age:30}` |
| `%T` | Type Go exact de la valeur | `main.User`, `int64` |
| `%t` | Booléen | `true` / `false` |
| `%d` | Entier en base 10 | `42` |
| `%b`, `%o`, `%x`, `%X` | Entier en binaire, octal, hexadécimal (min/maj) | `101010`, `52`, `2a`, `2A` |
| `%f`, `%.2f` | Flottant en notation décimale (avec précision) | `3.141593`, `3.14` |
| `%e`, `%g` | Flottant scientifique / notation compacte automatique | `3.14e+00`, `3.14` |
| `%s` | Chaîne de caractères ou `[]byte` | `bonjour` |
| `%q` | Chaîne entre guillemets avec caractères spéciaux échappés (ou rune entre `'...'`) | `"ligne1\nligne2"` |
| `%p` | Adresse mémoire en hexadécimal (pointeur, slice, map, chan) | `0xc0000140a0` |
| `%%` | Caractère `%` littéral | `%` |

**Largeur, alignement et remplissage** :
- `%6d` : aligné à droite sur 6 caractères.
- `%-6s` : aligné à gauche sur 6 caractères.
- `%04d` : complété par des zéros à gauche (`0042`).
- Indexation explicite d'argument (`%[1]v`, `%[1]T`) : permet de réutiliser le même argument sans le passer deux fois (`fmt.Printf("%[1]v (%[1]T)\n", x)`).

### 2.3. Lire l'entrée standard (`fmt.Scan*` vs `bufio.Scanner`)

`fmt` propose `fmt.Scan`, `fmt.Scanln` et `fmt.Scanf` pour lire des valeurs séparées par des espaces sur `os.Stdin`. Toutefois, en ingénierie Go, **`bufio.Scanner`** (ou `bufio.Reader`) est largement préféré pour lire l'entrée utilisateur ou des flux ligne par ligne : il gère proprement les espaces dans une ligne, les fins de fichier (`EOF`) et les erreurs I/O.

---

## 3. Pratique / Code

```go
package main

import (
	"fmt"
	"os"
)

type Server struct {
	Host string
	Port int
}

func main() {
	srv := Server{Host: "127.0.0.1", Port: 8080}

	// Comparaison des verbes %v, %+v, %#v et %T.
	fmt.Printf("%%v  : %v\n", srv)
	fmt.Printf("%%+v : %+v\n", srv)
	fmt.Printf("%%#v : %#v\n", srv)
	fmt.Printf("%%T  : %T\n", srv)

	// Alignement en colonnes et réutilisation d'argument %[1].
	latencyMs := 12.3456
	fmt.Printf("%-10s | %05d | %6.2f ms | type=%[3]T\n", "api-v1", 42, latencyMs)

	// %q rend visibles les espaces, tabulations et retours à la ligne.
	raw := "hello\tworld\n"
	fmt.Printf("raw avec %%q : %q\n", raw)

	// Écrire un diagnostic sur stderr plutôt que stdout.
	fmt.Fprintf(os.Stderr, "info: serveur cible %s:%d\n", srv.Host, srv.Port)
}
```

---

## 4. Pièges courants et compromis

- **Passer une variable utilisateur comme premier argument de `fmt.Printf(userInput)`** : si `userInput` contient `%s` ou `%d`, `fmt.Printf` l'interprétera comme un verbe manquant et affichera `%!s(MISSING)`. Écrivez toujours `fmt.Print(userInput)` ou `fmt.Printf("%s", userInput)`.
- **Mauvais verbe pour le type de l'argument** : `fmt.Printf("%d\n", "texte")` compile mais affiche `%!d(string=texte)` à l'exécution. **`go vet ./...` détecte automatiquement ces incohérences** à l'analyse statique.
- **Écrire les logs/erreurs sur `stdout` au lieu de `stderr`** : pour un outil CLI qui peut être enchaîné dans un pipe Unix (`monoutil | jq`), réservez `os.Stdout` aux données de sortie et utilisez `fmt.Fprintf(os.Stderr, ...)` (ou le package `log/slog`) pour les diagnostics et erreurs.
- **Coût de `fmt` dans les boucles chaudes** : `fmt.Sprintf` utilise la réflexion à l'exécution et alloue sur le tas. Pour convertir un simple entier en chaîne dans du code sensible à la performance, `strconv.Itoa` est nettement plus rapide et sans réflexion.

---

## 5. Vérification

1. Quelle est la différence entre `fmt.Printf`, `fmt.Sprintf` et `fmt.Fprintf` ?
2. Pourquoi préfère-t-on `%q` à `%s` lors du débogage d'une chaîne qui pourrait contenir des espaces en fin de ligne ou des caractères invisibles ?
3. Quel outil de la chaîne Go détecte automatiquement une erreur comme `fmt.Printf("%d", "abc")` avant même l'exécution ?
4. **Mini-exercice** : affichez un tableau aligné de 3 produits (nom aligné à gauche sur 12 caractères, quantité sur 3 chiffres complétés par des zéros, prix en flottant à 2 décimales) en utilisant un seul appel `fmt.Printf` par ligne.

---

## 6. À retenir

- `Print*` écrit sur `os.Stdout`, `Sprint*` retourne une `string`, `Fprint*` écrit dans un `io.Writer` (dont `os.Stderr`).
- Retenez les verbes clés : `%v`, `%+v`, `%#v`, `%T`, `%d`, `%f`, `%s`, `%q`, `%t`, `%x`, `%p`.
- Ne passez jamais une chaîne dynamique non maîtrisée comme premier paramètre de `Printf`.
- Exécutez `go vet ./...` pour attraper les erreurs de verbes et de nombre d'arguments.
- Pour la lecture d'entrée en production, préférez `bufio.Scanner` à `fmt.Scan`.

---

### Références fiables

- Documentation officielle du package `fmt` — `pkg.go.dev/fmt`
- *Effective Go — Printing* — `go.dev/doc/effective_go#printing`
- Documentation de `go vet` (analyseur `printf`) — `pkg.go.dev/cmd/vet`

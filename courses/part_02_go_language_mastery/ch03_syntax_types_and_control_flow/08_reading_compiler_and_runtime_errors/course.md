# 3.8. Lire et comprendre les erreurs de compilation et d'exécution en Go

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.8` (`sources/table_of_contents.md`)

---

## 1. Intuition

Savoir lire rapidement les diagnostics du compilateur et les traces de pile (*stack traces*) du runtime est l'une des compétences qui accélèrent le plus la progression en Go.

Les messages d'erreur de Go sont concis et structurés : chaque ligne indique exactement le fichier, le numéro de ligne, la colonne et la cause technique. Distinguer immédiatement une **erreur de compilation** (avant tout lancement), une **erreur retournée (`error`)** (flux métier normal) et une **panique (`panic`)** (défaut grave à l'exécution) permet de diagnostiquer un bug en quelques secondes.

---

## 2. Explication structurée

### 2.1. Les trois catégories d'erreurs en Go

| Catégorie | Moment | Comportement | Exemple |
| :--- | :--- | :--- | :--- |
| **Erreur de compilation** | À la compilation (`go build` / `go test`) | Aucun binaire n'est produit | Variable inutilisée, incompatibilité de type, syntaxe invalide |
| **Erreur retournée (`error`)** | À l'exécution | Valeur retournée normalement par une fonction, gérée par `if err != nil` | Fichier introuvable, JSON malformé, timeout réseau |
| **Panique (`panic`)** | À l'exécution | Interrompt la goroutine, déroule les `defer`, puis arrête le programme avec une *stack trace* (sauf `recover`) | Indice de slice hors bornes, déréférencement de pointeur `nil`, division entière par `0` |

### 2.2. Anatomie d'une erreur de compilation

Format standard produit par le compilateur `gc` :

```text
./main.go:14:9: cannot use count (variable of type int32) as int value in argument to process
```

Lecture de gauche à droite :
- `./main.go` : chemin du fichier source.
- `14` : numéro de ligne.
- `9` : numéro de colonne.
- message précis : valeur impliquée (`count`), type réel (`int32`), type attendu (`int`) et contexte (`argument to process`).

**Erreurs de compilation les plus fréquentes au début** :

| Message du compilateur | Cause réelle | Correction |
| :--- | :--- | :--- |
| `imported and not used: "fmt"` | Package importé sans être référencé | Supprimer l'import (ou lancer `goimports`) |
| `x declared and not used` | Variable locale jamais lue | L'utiliser, la supprimer ou assigner à `_` |
| `undefined: Foo` | Symbole inexistant, faute de casse (`foo` vs `Foo`), ou non exporté d'un autre package | Vérifier l'orthographe, la casse et l'import |
| `cannot use x (type A) as type B` | Pas de conversion implicite en Go | Convertir explicitement `B(x)` ou corriger le type |
| `no new variables on left side of :=` | Toutes les variables à gauche de `:=` existent déjà dans ce bloc | Remplacer `:=` par `=` |
| `syntax error: unexpected semicolon or newline before {` | Accolade `{` placée à la ligne suivante | Remonter `{` sur la ligne de la déclaration |
| `missing return` | Un chemin d'exécution d'une fonction typée ne se termine pas par `return` | Ajouter le `return` manquant |

### 2.3. Anatomie d'une *stack trace* de `panic`

Exemple réel de trace lors d'un accès hors bornes :

```text
panic: runtime error: index out of range [5] with length 3

goroutine 1 [running]:
main.getItem(...)
	/path/to/main.go:18
main.main()
	/path/to/main.go:11 +0x38
exit status 2
```

Comment la lire efficacement :
1. **Ligne 1 (`panic: ...`)** : nature exacte de l'erreur (ici accès à l'indice `5` d'un slice de longueur `3`).
2. **`goroutine 1 [running]:`** : identifiant et état de la goroutine qui a paniqué (`1` est la goroutine principale).
3. **Pile d'appels de haut en bas** : la fonction la plus haute (`main.getItem` ligne 18) est l'endroit **exact** où la panique s'est produite ; les lignes suivantes montrent les appelants successifs (`main.main` ligne 11).
4. **`exit status 2`** : code de sortie du processus indiquant une fin anormale par panique.

**Paniques runtime classiques à reconnaître** :
- `runtime error: index out of range [i] with length n` : accès `s[i]` invalide.
- `runtime error: invalid memory address or nil pointer dereference` : déréférencement `*p` ou accès champ `p.Field` sur un pointeur `nil`.
- `assignment to entry in nil map` : écriture `m[k] = v` dans une map non initialisée (`var m map[string]int` sans `make`).
- `runtime error: integer divide by zero` : division entière ou modulo par `0`.
- `fatal error: all goroutines are asleep - deadlock!` : toutes les goroutines sont bloquées (ex. attente sur un channel jamais alimenté).

---

## 3. Pratique / Code

Ce programme illustre la différence entre une erreur contrôlée (retournée proprement via `error`) et une situation qui provoquerait une panique sans vérification préalable :

```go
package main

import (
	"errors"
	"fmt"
)

// ErrOutOfRange est une erreur sentinelle pour un indice invalide.
var ErrOutOfRange = errors.New("indice hors bornes")

// safeAt protège l'accès au slice et retourne une erreur au lieu de paniquer.
func safeAt(items []string, idx int) (string, error) {
	if idx < 0 || idx >= len(items) {
		return "", fmt.Errorf("%w: idx=%d, len=%d", ErrOutOfRange, idx, len(items))
	}
	return items[idx], nil
}

func main() {
	langs := []string{"Go", "Rust", "C"}

	if val, err := safeAt(langs, 5); err != nil {
		fmt.Println("Erreur gérée proprement :", err)
	} else {
		fmt.Println("Valeur :", val)
	}
}
```

---

## 4. Pièges courants et compromis

- **Ne lire que la dernière ligne d'une longue erreur de compilation** : en Go, une erreur de syntaxe tôt dans le fichier provoque souvent des erreurs en cascade plus bas. Corrigez **toujours la première erreur** en haut de la sortie, puis recompilez.
- **Confondre `panic` et `error`** : en Go, `panic` ne remplace **pas** les exceptions de Java/Python. Une entrée utilisateur invalide, un fichier absent ou une erreur réseau doivent retourner une `error`, jamais déclencher `panic`. Réservez `panic` aux violations d'invariants internes impossibles à récupérer.
- **Ignorer les avertissements de `go vet`** : certaines erreurs (ex. mauvais verbe `fmt.Printf`, copie d'un `sync.Mutex`, code mort) passent la compilation mais sont immédiatement détectées par `go vet ./...`.
- **Ne pas reproduire le bug dans un test** : face à une panique en exécution, commencez par écrire un test minimal qui la reproduit avant de corriger.

---

## 5. Vérification

1. Dans la sortie `./app.go:42:15: undefined: parseConfig`, que signifient `42` et `15` ?
2. Dans une *stack trace* de panique, la ligne où le crash a réellement eu lieu se trouve-t-elle en haut ou en bas de la liste d'appels de la goroutine ?
3. Quelle panique runtime obtient-on si l'on écrit `var m map[string]int; m["a"] = 1` ?
4. **Mini-exercice** : provoquez volontairement deux erreurs de compilation (`imported and not used` et `no new variables on left side of :=`) dans un fichier temporaire, observez les messages exacts de `go build`, puis corrigez-les.

---

## 6. À retenir

- Go distingue nettement : **erreur de compilation** (binaire non généré), **erreur retournée `error`** (cas attendu géré par le code) et **`panic`** (bug/invariant rompu à l'exécution).
- Corrigez toujours les erreurs de compilation **de haut en bas** (la première cause souvent les suivantes).
- Lisez une *stack trace* en commençant par la ligne `panic:` puis le sommet de la pile de la goroutine fautive.
- Complétez le compilateur par `go vet ./...` pour repérer les bugs logiques qui compilent sans erreur.

---

### Références fiables

- *Effective Go — Errors & Panic* — `go.dev/doc/effective_go#errors`
- *The Go Blog — Error handling and Go* — `go.dev/blog/error-handling-and-go`
- *The Go Blog — Defer, Panic, and Recover* — `go.dev/blog/defer-panic-and-recover`

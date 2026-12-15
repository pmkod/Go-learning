# 3.1. Structure d'un programme Go (`package main`, `import`, `func main`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Tout fichier source Go suit une organisation stricte imposée par le compilateur : à quel package il appartient, quels autres packages il utilise, puis ses déclarations (types, constantes, variables, fonctions).

Cette rigidité volontaire permet au compilateur Go d'analyser les dépendances très rapidement, d'interdire les imports circulaires et les imports inutilisés, et de rendre la lecture de n'importe quel fichier source prévisible d'un projet à l'autre.

---

## 2. Explication structurée

### 2.1. Ordre obligatoire dans un fichier `.go`

Un fichier source Go comporte toujours trois zones dans cet ordre exact :

1. **La clause `package`** (première ligne non commentaire du fichier).
2. **Les déclarations `import`** (optionnelles si le fichier n'utilise aucun package externe ou standard).
3. **Les déclarations de niveau package** (`const`, `var`, `type`, `func`).

Tout autre ordre est rejeté à la compilation.

### 2.2. `package main` et `func main()` : le point d'entrée d'un exécutable

En Go, il existe deux catégories de packages :
- **Package de bibliothèque** : nommé d'après son rôle (ex. `package pricing`, `package http`). Il ne produit pas de binaire exécutable lorsqu'on lance `go build` ; il est compilé pour être importé par d'autres packages.
- **Package exécutable** : doit impérativement s'appeler **`package main`** et définir une fonction **`func main()`** sans paramètre et sans valeur de retour.

Au démarrage du binaire :
1. Le runtime Go initialise l'ordonnanceur, le ramasse-miettes (*garbage collector*) et les arguments de ligne de commande.
2. Les packages importés sont initialisés dans l'ordre de leurs dépendances (variables de niveau package puis fonctions `init()` éventuelles).
3. Le package `main` est initialisé (variables de niveau package, puis `init()` éventuelles).
4. La fonction `main()` est appelée sur la goroutine principale.
5. Lorsque `main()` retourne, le programme se termine immédiatement avec le code de sortie `0` (même si d'autres goroutines sont encore actives). Pour retourner un code non nul, on utilise `os.Exit(code)`.

### 2.3. Règles d'`import`

Les imports s'écrivent de préférence en bloc factorisé :

```go
import (
	"fmt"
	"os"

	"example.com/monprojet/internal/config"
)
```

Règles imposées par le compilateur :
- **Import inutilisé = erreur de compilation** : tout package importé doit être référencé au moins une fois dans le fichier.
- **Portée fichier** : un `import` ne vaut que pour le fichier `.go` qui le déclare, pas pour les autres fichiers du même package.
- **Groupement conventionnel** (`gofmt` / `goimports`) : bibliothèque standard en premier, ligne vide, puis packages du module courant et dépendances tierces.
- **Variantes d'import** :
  - **Alias** : `import myfmt "fmt"` (utile en cas de collision de noms entre deux packages).
  - **Import blanc (*blank import*)** : `import _ "image/png"` — exécute uniquement les effets de bord des fonctions `init()` du package sans utiliser ses symboles (enregistrement de drivers SQL, décodeurs d'images, `net/http/pprof`).
  - **Import point (*dot import*)** : `import . "fmt"` — injecte les symboles exportés dans l'espace courant. **Déconseillé** en code de production car il masque l'origine des identifiants.

### 2.4. Visibilité : exporté vs non exporté

Go ne possède pas de mots-clés `public` ou `private`. La visibilité d'un identifiant (fonction, type, constante, variable, champ de struct) au niveau package est déterminée uniquement par la **casse de sa première lettre** :
- **Majuscule** (ex. `fmt.Println`, `Config`) : **exporté**, accessible depuis d'autres packages.
- **Minuscule** (ex. `parseLine`, `defaultTimeout`) : **non exporté**, accessible uniquement dans le même package (tous les fichiers `.go` du même répertoire).

### 2.5. Point-virgule automatique et accolades

Go utilise le point-virgule `;` comme terminateur d'instruction dans sa grammaire, mais l'analyseur lexical (*lexer*) l'insère automatiquement à la fin des lignes qui se terminent par certains jetons (identifiant, littéral, `return`, `break`, `continue`, `)`, `]`, `}`, `++`, `--`).

Conséquence directe sur le style d'accolades :

```go
// VALIDE : '{' sur la même ligne
func main() {
	fmt.Println("OK")
}

// INVALIDE : erreur de syntaxe car le lexer insère ';' après main()
func main()
{
	fmt.Println("Erreur")
}
```

### 2.6. La fonction `init()`

Un fichier peut contenir une ou plusieurs fonctions `func init()` (sans paramètre ni retour), exécutées automatiquement avant `main()`. Une fonction `init()` ne peut jamais être appelée explicitement par du code.

---

## 3. Pratique / Code

Voici un programme minimal, idiomatique et directement exécutable :

```go
package main

import (
	"fmt"
	"os"
)

// appName est non exporté (minuscule) : visible uniquement dans le package main.
const appName = "go-intro"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", appName, err)
		os.Exit(1)
	}
}

// run isole la logique applicative pour faciliter les tests et la propagation d'erreurs.
func run() error {
	fmt.Printf("Démarrage de %s (PID=%d)\n", appName, os.Getpid())
	return nil
}
```

Remarquez le patron idiomatique `main()` → `run() error` : comme `main()` ne retourne rien et que `os.Exit` court-circuite les appels `defer`, déléguer la logique à une fonction `run() error` permet de tester l'application facilement et de garantir l'exécution propre des `defer` avant de quitter.

---

## 4. Pièges courants et compromis

- **Accolade ouvrante `{` à la ligne suivante** : provoque une erreur de compilation (`unexpected semicolon or newline before {`). Laissez toujours `gofmt` formater vos fichiers.
- **Abuser de `func init()`** : les fonctions `init()` créent un état global implicite, compliquent les tests unitaires et rendent l'ordre d'exécution difficile à suivre. Préférez une initialisation explicite dans `main()` ou via un constructeur (`NewService(...)`).
- **Mettre plusieurs `package` différents dans un même répertoire** : interdit par Go (à la seule exception des tests boîte noire `package foo_test` aux côtés de `package foo`).
- **Appeler `os.Exit` ou `log.Fatal` au milieu de fonctions internes** : empêche les `defer` de s'exécuter et rend le code intestable. Réservez `os.Exit` exclusivement à `main()`.

---

## 5. Vérification

1. Que se passe-t-il si un fichier Go importe `"strings"` sans jamais utiliser ce package ?
2. Pourquoi l'accolade ouvrante d'une fonction en Go doit-elle obligatoirement se trouver sur la même ligne que la signature ?
3. Comment rend-on une fonction accessible uniquement aux autres fichiers du même package, et non aux packages extérieurs ?
4. **Mini-exercice** : créez un fichier `main.go` qui affiche les arguments passés en ligne de commande (`os.Args`) via une fonction `run(args []string) error`, et retourne le code de sortie `1` sur `stderr` si aucun argument n'est fourni.

---

## 6. À retenir

- Tout fichier Go suit l'ordre strict : `package` → `import` → déclarations.
- Un exécutable requiert `package main` et `func main()` (sans paramètre ni retour).
- Les imports inutilisés sont des **erreurs de compilation**, pas de simples avertissements.
- La visibilité est contrôlée par la casse de la première lettre : majuscule = exporté, minuscule = interne au package.
- Le patron `main()` appelant `run() error` est une bonne pratique standard pour garder le code testable et propre.

---

### Références fiables

- *The Go Programming Language Specification — Program initialization and execution* — `go.dev/ref/spec#Program_initialization_and_execution`
- *The Go Programming Language Specification — Semicolons* — `go.dev/ref/spec#Semicolons`
- *Effective Go — Formatting & Names* — `go.dev/doc/effective_go`
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 1 et Chapitre 2

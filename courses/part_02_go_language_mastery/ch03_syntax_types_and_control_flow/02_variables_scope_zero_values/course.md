# 3.2. Variables (`var`, déclaration courte `:=`), portée et valeurs zéro (*zero values*)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Une variable associe un nom (identifiant) à un emplacement mémoire typé contenant une valeur. En Go, toute variable possède un **type statique** connu à la compilation et est **toujours initialisée** : il n'existe pas de mémoire non initialisée contenant des octets résiduels.

Comprendre les formes de déclaration (`var` vs `:=`), les règles de portée lexicale et le mécanisme des valeurs zéro permet d'écrire du code concis sans introduire de masquage involontaire (*variable shadowing*).

---

## 2. Explication structurée

### 2.1. Formes de déclaration

Go propose deux mécanismes de déclaration de variables :

| Syntaxe | Utilisation | Autorisée au niveau package ? |
| :--- | :--- | :--- |
| `var x int` | Déclaration avec type explicite, initialisée à sa valeur zéro (`0`) | Oui |
| `var x int = 42` | Type explicite + valeur initiale | Oui |
| `var x = 42` | Type inféré par le compilateur (`int`) | Oui |
| `var ( a int; b string )` | Bloc de déclarations groupées | Oui |
| `x := 42` | Déclaration courte avec inférence de type | **Non** (uniquement dans une fonction) |

Règles clés de la déclaration courte `:=` :
- Elle déclare **et** initialise au moins une nouvelle variable dans le bloc courant.
- Elle peut réaffecter une variable déjà déclarée **dans le même bloc** à condition qu'au moins une autre variable à gauche soit nouvelle :

```go
n, err := fmt.Println("premier appel")
m, err := fmt.Println("second appel") // valide : m est nouvelle, err est réaffectée
```

- **Variable locale inutilisée = erreur de compilation** : toute variable déclarée dans une fonction doit être lue au moins une fois. Pour ignorer explicitement une valeur (ex. un retour de fonction), utilisez l'identifiant blanc `_`.

### 2.2. Valeurs zéro (*zero values*)

Lorsqu'une variable est déclarée sans valeur explicite (`var x T`), le compilateur garantit son initialisation à la **valeur zéro** de son type (tous les bits de sa représentation mémoire mis à `0`) :

| Catégorie de type | Valeur zéro |
| :--- | :--- |
| Numériques (`int`, `uint`, `float64`, `byte`, `rune`, `complex128`) | `0` (ou `0.0`, `0+0i`) |
| Booléen (`bool`) | `false` |
| Chaîne (`string`) | `""` (chaîne vide, longueur 0) |
| Pointeurs, slices, maps, channels, fonctions, interfaces | `nil` |
| Tableaux (`[N]T`) et structs (`struct{...}`) | Chaque élément / champ initialisé à sa propre valeur zéro |

**Principe idiomatique Go** : *« Make the zero value useful »* (*Effective Go*). De nombreux types de la bibliothèque standard fonctionnent directement à leur valeur zéro sans constructeur, par exemple `var buf bytes.Buffer` ou `var mu sync.Mutex`.

### 2.3. Portée lexicale (*lexical scoping*) et blocs

Go utilise une **portée lexicale** fondée sur des blocs emboîtés :

1. **Bloc universel** : identifiants prédéclarés (`int`, `string`, `true`, `false`, `nil`, `len`, `append`, `error`...).
2. **Bloc de package** : déclarations de niveau package, visibles dans tous les fichiers `.go` du même package.
3. **Bloc de fichier** : noms de packages importés, visibles uniquement dans le fichier courant.
4. **Bloc de fonction** : paramètres, valeurs de retour nommées et variables déclarées dans le corps de la fonction.
5. **Blocs explicites et implicites** : `{ ... }`, ainsi que les blocs implicites de `if`, `for`, `switch` et `select`.

Une variable déclarée dans un bloc interne n'est plus accessible après l'accolade fermante `}`.

### 2.4. Masquage de variable (*variable shadowing*)

Si vous déclarez avec `:=` ou `var` une variable portant le même nom qu'une variable d'un bloc englobant, vous créez une **nouvelle variable distincte** qui masque l'externe jusqu'à la fin du bloc interne :

```go
x := 10
if true {
	x := 20 // NOUVELLE variable locale au bloc if : ne modifie PAS le x externe !
	fmt.Println("interne:", x) // 20
}
fmt.Println("externe:", x) // 10
```

Le même piège survient fréquemment avec `err` lors d'une déclaration courte à l'intérieur d'un bloc `if` ou `for`.

---

## 3. Pratique / Code

```go
package main

import "fmt"

// Variable de niveau package : 'var' est obligatoire (':=' est interdit ici).
var defaultPort = 8080

func main() {
	// Déclaration avec valeur zéro explicite (intention claire : "commence à zéro").
	var count int
	var enabled bool
	var host string

	// Déclaration courte idiomatique lorsqu'une valeur initiale existe.
	port := defaultPort
	ratio := 0.75 // inféré en float64

	// Affectation multiple (échange sans variable temporaire).
	a, b := 1, 2
	a, b = b, a

	fmt.Printf("zéro: count=%d enabled=%t host=%q\n", count, enabled, host)
	fmt.Printf("config: port=%d ratio=%.2f\n", port, ratio)
	fmt.Printf("après échange: a=%d b=%d\n", a, b)

	// Portée de bloc : la variable 'msg' n'existe que dans ce bloc.
	{
		msg := "portée limitée"
		fmt.Println(msg)
	}
	// fmt.Println(msg) // erreur de compilation : undefined: msg
}
```

### Quand choisir `var` plutôt que `:=` dans une fonction ?

- Utilisez **`var x T`** lorsque vous voulez explicitement la **valeur zéro** (ex. `var total int`, `var items []string`).
- Utilisez **`var x T = val`** lorsque le type souhaité diffère du type par défaut inféré (ex. `var id uint64 = 1`, car `id := 1` inférerait `int`).
- Utilisez **`:=`** dans tous les autres cas courants d'initialisation dans une fonction.

---

## 4. Pièges courants et compromis

- **Masquage involontaire (*shadowing*) avec `:=`** : particulièrement sournois avec `var err error` ou une variable de configuration initialisée dans un `if`. Activez l'analyseur `shadow` dans `gopls` ou exécutez `go vet -vettool=$(which shadow) ./...` si vous souhaitez le détecter automatiquement.
- **Confondre `=` (affectation) et `:=` (déclaration courte)** : `:=` dans un sous-bloc crée une nouvelle variable au lieu de mettre à jour la variable externe.
- **Masquer les identifiants prédéclarés** : en Go, `len`, `cap`, `true`, `string`, `error` ne sont pas des mots-clés réservés mais des identifiants du bloc universel. Écrire `len := 5` compile mais rend la fonction intégrée `len()` inutilisable dans la portée courante. Ne masquez jamais les identifiants prédéclarés.
- **Variables globales mutables de niveau package** : bien que syntaxiquement autorisées (`var globalState ...`), elles créent un couplage fort, compliquent les tests parallèles et favorisent les *data races*. Limitez les variables de niveau package aux configurations immuables ou préférez les passer en paramètres.

---

## 5. Vérification

1. Pourquoi `x := 10` ne compile-t-il pas au niveau du package (en dehors de toute fonction) ?
2. Quelles sont les valeurs zéro des types `int`, `float64`, `bool`, `string` et `[]int` ?
3. Dans le code suivant, quelle valeur est affichée à la fin et pourquoi ?
   ```go
   n := 5
   if n > 0 {
       n := n + 1
       _ = n
   }
   fmt.Println(n)
   ```
4. **Mini-exercice** : déclarez trois variables de types `int64`, `string` et `bool` avec leurs valeurs zéro via un bloc `var (...)`, affichez-les avec `fmt.Printf`, puis écrivez un échange de deux variables entières sur une seule ligne.

---

## 6. À retenir

- `var` fonctionne partout (package et fonction) ; `:=` fonctionne uniquement dans les fonctions et requiert au moins une nouvelle variable dans le bloc courant.
- Toute variable non initialisée explicitement reçoit automatiquement la **valeur zéro** de son type.
- Go impose l'utilisation de toutes les variables locales déclarées (erreur de compilation sinon).
- La portée est strictement lexicale (par bloc) ; faites attention au masquage (*shadowing*) lors de l'usage de `:=` dans un bloc imbriqué.

---

### Références fiables

- *The Go Programming Language Specification — Declarations and scope* — `go.dev/ref/spec#Declarations_and_scope`
- *The Go Programming Language Specification — The zero value* — `go.dev/ref/spec#The_zero_value`
- *Effective Go — Allocation with `new`* (principe de la valeur zéro utile) — `go.dev/doc/effective_go`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 2 (Erreur #1 : *Unintended variable shadowing*)

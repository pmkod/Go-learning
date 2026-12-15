# 3.13. Contrôle de boucles (`break`, `continue`, étiquettes/labels)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3B — Contrôler le déroulement d'un programme)
- **Point du sommaire** : `3.13` (`sources/table_of_contents.md`)

---

## 1. Intuition

Dans une boucle, il est fréquent de vouloir sauter le reste de l'itération courante (`continue`) ou interrompre complètement la boucle dès qu'une condition est atteinte (`break`).

En présence de **boucles imbriquées** ou d'un **`switch`/`select` à l'intérieur d'une boucle**, un simple `break` ou `continue` n'agit que sur la structure la plus interne. Go fournit alors des **étiquettes (*labels*)** qui permettent de cibler précisément la boucle englobante, sans recourir à des drapeaux booléens artificiels.

---

## 2. Explication structurée

### 2.1. `continue` et `break` simples

- **`continue`** : interrompt l'itération en cours et passe directement à l'itération suivante de la boucle `for` la plus interne. Dans un `for init; cond; post`, la clause `post` **est bien exécutée** avant la réévaluation de `cond`.
- **`break`** : termine immédiatement l'exécution de l'instruction **`for`**, **`switch`** ou **`select`** la plus interne qui le contient.

### 2.2. Étiquettes (*labels*) avec `break` et `continue`

Une étiquette est un identifiant suivi de deux-points (`NomLabel:`), placé juste avant l'instruction `for`, `switch` ou `select` ciblée :

```go
outer:
for row := range grid {
	for col := range grid[row] {
		if grid[row][col] < 0 {
			break outer // sort immédiatement des DEUX boucles
		}
		if grid[row][col] == 0 {
			continue outer // passe immédiatement à la ligne suivante (row+1)
		}
	}
}
```

Règles imposées par le compilateur :
- **Étiquette inutilisée = erreur de compilation** (comme pour les variables locales).
- `break Label` doit cibler un `for`, `switch` ou `select` englobant.
- `continue Label` doit cibler un `for` englobant (pas un `switch` ni un `select`).
- L'espace de noms des étiquettes est séparé de celui des variables et local à la fonction.

### 2.3. Cas critique : `break` dans un `switch` (ou `select`) à l'intérieur d'un `for`

C'est l'un des usages les plus importants des étiquettes en Go :

```go
loop:
for _, cmd := range commands {
	switch cmd {
	case "noop":
		continue // agit sur le 'for' (continue ne s'applique pas à switch)
	case "quit":
		break loop // sans 'loop', break ne quitterait QUE le switch !
	default:
		fmt.Println("exécution:", cmd)
	}
}
```

Sans l'étiquette `loop`, `break` dans `case "quit":` sortirait uniquement du `switch` et la boucle `for` continuerait sur les commandes suivantes. Le même piège existe exactement de la même manière avec `select` (Chapitre 10 sur la concurrence).

### 2.4. Alternative idiomatique : extraire une fonction avec `return`

Lorsque des boucles imbriquées recherchent une valeur ou vérifient une condition, **extraire une fonction dédiée** et utiliser `return` est souvent encore plus clair et plus testable qu'une étiquette `break outer`.

---

## 3. Pratique / Code

```go
package main

import "fmt"

// findFirstNegative illustre l'usage d'une étiquette pour quitter deux boucles imbriquées.
func findFirstNegative(matrix [][]int) (row, col int, found bool) {
search:
	for r, line := range matrix {
		for c, val := range line {
			if val < 0 {
				row, col, found = r, c, true
				break search
			}
		}
	}
	return row, col, found
}

// processCommands illustre le break étiqueté pour sortir d'un for depuis un switch.
func processCommands(cmds []string) []string {
	var executed []string

loop:
	for _, cmd := range cmds {
		switch cmd {
		case "", "skip":
			continue // passe à la commande suivante du for
		case "stop":
			break loop // sort de la boucle for, pas seulement du switch
		default:
			executed = append(executed, cmd)
		}
	}
	return executed
}

func main() {
	m := [][]int{
		{1, 2, 3},
		{4, -7, 6},
		{7, 8, -1},
	}
	r, c, ok := findFirstNegative(m)
	fmt.Printf("premier négatif: row=%d col=%d found=%t\n", r, c, ok)

	cmds := []string{"init", "skip", "run", "stop", "cleanup"}
	fmt.Println("commandes exécutées:", processCommands(cmds))
}
```

---

## 4. Pièges courants et compromis

- **`break` sans étiquette dans un `switch` ou `select` à l'intérieur d'un `for`** : sort uniquement du `switch`/`select`, jamais du `for`. Utilisez systématiquement une étiquette `loop:` (ou `return` dans une fonction) dès que vous voulez arrêter la boucle depuis un `case`.
- **Utiliser `goto` à la place de `break`/`continue` étiquetés** : bien que `goto` existe dans la spécification Go (rarement utilisé, parfois dans du code généré), `break Label` et `continue Label` expriment beaucoup plus clairement l'intention structurée de contrôle de boucle.
- **Abuser des étiquettes dans des fonctions longues** : si vous avez besoin de plusieurs étiquettes imbriquées, c'est généralement un signal qu'il faut découper la logique en sous-fonctions plus courtes avec `return`.
- **Croire que `continue` saute la clause `post` d'un `for i := 0; i < n; i++`** : faux, `i++` est bien exécuté. En revanche, dans un `for cond` (forme `while`), un `continue` avant l'incrémentation manuelle de la variable de boucle crée une boucle infinie.

---

## 5. Vérification

1. Dans une boucle `for` contenant un `switch`, quelle différence y a-t-il entre `continue` et `break` (sans étiquette) dans un `case` ?
2. Que se passe-t-il à la compilation si une étiquette `outer:` est déclarée devant une boucle mais jamais référencée ?
3. Pourquoi `findFirstNegative` ci-dessus aurait-elle aussi pu s'écrire sans étiquette en utilisant directement `return r, c, true` ? Quel est le compromis entre les deux approches ?
4. **Mini-exercice** : écrivez une fonction `sumRowsUntilZero(grid [][]int) []int` qui calcule la somme de chaque ligne d'une matrice, mais ignore toute ligne contenant un nombre négatif (en utilisant `continue` étiqueté pour passer directement à la ligne suivante).

---

## 6. À retenir

- `continue` passe à l'itération suivante du `for` le plus interne (en exécutant la clause `post`).
- `break` quitte le `for`, `switch` ou `select` le plus interne.
- Les étiquettes (`loop:`) permettent à `break loop` et `continue loop` de cibler précisément une boucle englobante, notamment depuis un `switch` ou un `select` imbriqué.
- Lorsque c'est possible, extraire une petite fonction et utiliser `return` reste l'alternative la plus lisible aux boucles imbriquées avec étiquettes.

---

### Références fiables

- *The Go Programming Language Specification — Break statements, Continue statements & Labeled statements* — `go.dev/ref/spec#Break_statements`, `go.dev/ref/spec#Continue_statements`
- *Effective Go — Switch & For* — `go.dev/doc/effective_go`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 4 (Erreur #35 : *Breaking out of a loop*)

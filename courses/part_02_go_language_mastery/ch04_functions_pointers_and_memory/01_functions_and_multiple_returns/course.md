# 4.1. Déclaration et appel de fonctions, paramètres et retours multiples

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Une fonction est une unité de code nommée qui encapsule un traitement, reçoit zéro ou plusieurs valeurs d'entrée (paramètres) et renvoie zéro ou plusieurs valeurs de sortie (résultats).

Contrairement à de nombreux langages (C, Java, Python sans tuple) qui ne permettent de retourner qu'une seule valeur, Go intègre les **retours multiples** directement dans sa syntaxe et sa convention d'appel. C'est ce mécanisme qui fonde le modèle idiomatique de gestion d'erreurs en Go : une fonction retourne simultanément son résultat calculé et une valeur d'erreur (`(T, error)`), sans recourir à des exceptions ni à des codes d'erreur globaux.

---

## 2. Explication structurée

### 2.1. Syntaxe de déclaration

Une déclaration de fonction suit la grammaire définie par la spécification Go :

```go
func nomDeLaFonction(param1 Type1, param2 Type2) (Retour1, Retour2) {
    // corps de la fonction
    return val1, val2
}
```

Règles syntaxiques fondamentales :
- **Parenthèses de retour** : si la fonction retourne zéro valeur, la liste de retour est omise. Si elle retourne une seule valeur **non nommée**, les parenthèses sont omises (`func square(x int) int`). Si elle retourne plusieurs valeurs (ou une valeur nommée), les parenthèses sont obligatoires (`func divMod(a, b int) (int, int)`).
- **Factorisation des types consécutifs** : lorsque plusieurs paramètres consécutifs partagent le même type, le type peut n'être indiqué qu'une seule fois à la fin du groupe : `func add(a, b int) int` équivaut à `func add(a int, b int) int`.
- **Accolade ouvrante** : en raison de l'insertion automatique de points-virgules (*automatic semicolon insertion*) par le lexer Go, l'accolade `{` doit impérativement figurer sur la même ligne que la signature.
- **Absence de surcharge et de valeurs par défaut** : Go ne supporte ni la surcharge de fonctions (*function overloading*, deux fonctions de même nom avec des signatures différentes dans le même package) ni les paramètres avec valeurs par défaut. Chaque fonction d'un même package possède un nom unique.

### 2.2. Signature et type d'une fonction

La **signature** d'une fonction est déterminée par la liste ordonnée des types de ses paramètres et de ses valeurs de retour (les noms des paramètres ne font pas partie du type). Deux fonctions ayant les mêmes types de paramètres et les mêmes types de retour ont le même type :

```go
func add(a, b int) int { return a + b }
func sub(x, y int) int { return x - y }
// add et sub ont toutes deux le type : func(int, int) int
```

### 2.3. Retours multiples et identifiant blanc (`_`)

Les retours multiples sont omniprésents dans la bibliothèque standard Go :
- **`(T, error)`** : opération pouvant échouer (ex. `strconv.Atoi(s string) (int, error)`).
- **`(T, bool)`** : recherche ou assertion pouvant ne rien trouver (ex. idiome *comma ok* ou `strings.Cut(s, sep string) (before, after string, found bool)`).
- **`(T1, T2)`** : calcul produisant naturellement plusieurs résultats (ex. quotient et reste).

Lors de l'appel, toutes les valeurs retournées doivent être assignées (sauf si l'ensemble des retours est ignoré en n'affectant rien du tout). Pour ignorer explicitement l'une des valeurs retournées, on utilise l'**identifiant blanc** `_` (*blank identifier*) :

```go
quotient, _ := divMod(17, 5) // le reste est explicitement ignoré
```

### 2.4. Paramètres non utilisés et passage par valeur

- Contrairement aux variables locales, un **paramètre** non utilisé dans le corps d'une fonction ne provoque pas d'erreur de compilation (il est néanmoins signalé par certains analyseurs comme `unusedparams` de `gopls`). Pour documenter volontairement qu'un paramètre n'est pas utilisé (par exemple pour satisfaire une signature imposée), on le nomme `_` : `func handler(_ int, msg string)`.
- En Go, **tous les arguments sont passés par valeur** : lors de l'appel, chaque expression argument est évaluée de gauche à droite, et une copie de la valeur résultante est placée dans le cadre d'appel de la fonction appelée. (Nous approfondirons les implications mémoire au point `4.7`.)

### 2.5. Chaînage direct d'un retour multiple

Si une fonction `f` retourne exactement les types attendus par les paramètres d'une fonction `g`, Go autorise l'appel direct `g(f())` sans variables intermédiaires :

```go
func pair() (int, int) { return 10, 3 }
func sum(a, b int) int { return a + b }

total := sum(pair()) // valide : pair() fournit (int, int) à sum(int, int)
```

---

## 3. Pratique / Code

```go
package main

import (
	"errors"
	"fmt"
)

// ErrDivisionByZero est retournée lorsque le diviseur est nul.
var ErrDivisionByZero = errors.New("division par zéro")

// divMod calcule le quotient et le reste de la division euclidienne a / b.
// Elle illustre la factorisation de paramètres et le retour multiple (int, int, error).
func divMod(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, ErrDivisionByZero
	}
	return a / b, a % b, nil
}

// formatDivision met en forme le résultat si aucune erreur n'est survenue.
func formatDivision(q, r int, err error) string {
	if err != nil {
		return fmt.Sprintf("erreur : %v", err)
	}
	return fmt.Sprintf("quotient=%d, reste=%d", q, r)
}

func main() {
	// Appel standard avec déstructuration des retours multiples
	q, r, err := divMod(17, 5)
	if err != nil {
		fmt.Println("échec :", err)
		return
	}
	fmt.Printf("17 / 5 -> quotient=%d, reste=%d\n", q, r)

	// Ignorer le reste avec l'identifiant blanc '_'
	qOnly, _, err := divMod(20, 4)
	if err == nil {
		fmt.Printf("20 / 4 -> quotient=%d\n", qOnly)
	}

	// Chaînage direct d'un retour multiple vers une fonction compatible
	fmt.Println(formatDivision(divMod(10, 0)))
}
```

Sortie attendue :

```text
17 / 5 -> quotient=3, reste=2
20 / 4 -> quotient=5
erreur : division par zéro
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Ignorer une erreur avec `_`** : écrire `val, _ := strconv.Atoi(input)` compile sans avertissement mais masque silencieusement un échec de parsing. Ne jamais ignorer une `error` avec `_` sans justification explicite (ex. `fmt.Println` dans un outil CLI minimal, et encore).
2. **Confondre factorisation de paramètres et types distincts** : dans `func f(a, b int, c string)`, `a` et `b` sont tous deux de type `int`. En revanche, `func f(a int, b)` est invalide : le dernier paramètre d'un groupe doit toujours porter le type.
3. **Oublier la vérification d'erreur avant d'utiliser la valeur retournée** : par convention Go, lorsque `err != nil`, les autres valeurs retournées sont généralement leur valeur zéro et ne doivent pas être exploitées (sauf cas documenté comme `io.Reader.Read`).
4. **Retourner trop de valeurs non typées** : une signature comme `func parse(s string) (string, string, int, bool, error)` devient vite illisible et source d'inversion d'arguments côté appelant.

### Compromis d'ingénierie

- **Retours multiples vs `struct` de retour** : jusqu'à 2 valeurs (+ éventuellement `error`), les retours multiples sont idiomatiques et concis. Au-delà de 3 valeurs retournées, regroupez les données dans une `struct` nommée : le code appelant gagne en lisibilité et l'évolution future (ajout d'un champ) ne casse pas les signatures existantes.
- **Absence de surcharge et de paramètres par défaut** : cela peut sembler verbeux au départ, mais garantit qu'un nom de fonction désigne toujours exactement une implémentation, simplifiant la lecture de code, la recherche (`grep`/LSP) et la résolution de types à la compilation. Pour les configurations optionnelles, Go privilégie soit une `struct` de configuration (`Config`), soit le motif *functional options* (vu avec les fonctions de première classe au point `4.4`).

---

## 5. Vérification

1. **Question 1** : Quelle est la différence de type entre `func f(a int, b int) (int, error)` et `func g(x, y int) (int, error)` ? Sont-elles de même type en Go ?
2. **Question 2** : Pourquoi le code suivant ne compile-t-il pas ?
   ```go
   func stats(a, b int) int, int {
       return a + b, a - b
   }
   ```
3. **Mini-exercice** : Écrivez une fonction `parsePort(s string) (int, error)` qui convertit une chaîne en entier avec `strconv.Atoi` et vérifie que le port est compris entre `1` et `65535`. Si la conversion échoue ou si la valeur est hors plage, retournez `0` et une erreur explicite (`fmt.Errorf`). Testez-la dans `main` avec `"8080"`, `"0"`, `"70000"` et `"abc"`.

---

## 6. À retenir

- Une fonction Go est déclarée avec `func nom(params) retours { ... }` et ne supporte ni surcharge ni paramètres par défaut.
- Les retours multiples sont un mécanisme natif du langage, notamment pour les idiomes `(T, error)` et `(T, bool)`.
- L'identifiant blanc `_` permet d'ignorer explicitement une valeur retournée ou un paramètre inutilisé, mais ne doit pas servir à masquer des erreurs.
- Tous les arguments sont évalués de gauche à droite et transmis par valeur.
- Au-delà de 2–3 valeurs retournées (hors `error`), préférez une `struct` pour préserver la lisibilité et la maintenabilité.

### Références fiables

- *The Go Programming Language Specification* — [Function declarations](https://go.dev/ref/spec#Function_declarations) et [Calls](https://go.dev/ref/spec#Calls)
- *Effective Go* — [Multiple return values](https://go.dev/doc/effective_go#multiple-returns)
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 5 (*Functions*, §5.1–5.2)

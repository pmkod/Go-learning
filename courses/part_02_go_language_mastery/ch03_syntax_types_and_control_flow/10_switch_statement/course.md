# 3.10. Instruction `switch` (expression, sans expression, cas multiples, absence de `fallthrough` implicite)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3B — Contrôler le déroulement d'un programme)
- **Point du sommaire** : `3.10` (`sources/table_of_contents.md`)

---

## 1. Intuition

En Go, `switch` est bien plus qu'un aiguillage sur des entiers constants : il fonctionne sur n'importe quel type comparable (`string`, entiers, structs), accepte plusieurs valeurs par `case`, évalue des expressions arbitraires et peut même s'écrire **sans expression** pour remplacer proprement une chaîne de `if / else if / else`.

Surtout, Go corrige le défaut historique du C : **chaque `case` s'arrête automatiquement à sa fin** (pas de *fallthrough* implicite), ce qui élimine une source majeure de bugs dus à un `break` oublié.

---

## 2. Explication structurée

### 2.1. `switch` avec expression (et instruction courte optionnelle)

```go
switch day := time.Now().Weekday(); day {
case time.Saturday, time.Sunday:
	fmt.Println("week-end")
case time.Friday:
	fmt.Println("vendredi")
default:
	fmt.Println("jour ouvré")
}
```

Propriétés clés :
- **Cas multiples séparés par des virgules** : `case "GET", "HEAD":` remplace l'empilement de `case` vides du C.
- **Évaluation de haut en bas** : les expressions des `case` sont évaluées dans l'ordre jusqu'à la première correspondance. Les `case` suivants ne sont pas évalués.
- **Absence de `fallthrough` implicite** : dès qu'un `case` correspond et s'exécute, le `switch` se termine sans avoir besoin de `break`.
- **`default` optionnel** : peut être placé n'importe où (par convention en dernier) et s'exécute si aucun `case` ne correspond.
- **Instruction courte optionnelle** : comme pour `if`, `switch x := f(); x { ... }` limite la portée de `x` au bloc `switch`.

### 2.2. `switch` sans expression (*tagless switch*)

Omettre l'expression après `switch` équivaut à écrire `switch true` : chaque `case` contient alors une **condition booléenne arbitraire**.

```go
switch {
case status >= 500:
	return "erreur serveur"
case status >= 400:
	return "erreur client"
case status >= 300:
	return "redirection"
case status >= 200:
	return "succès"
default:
	return "statut inconnu"
}
```

C'est la forme idiomatique en Go pour remplacer une longue suite de `if / else if / else`.

### 2.3. Le mot-clé `fallthrough` explicite (à utiliser avec parcimonie)

Si vous voulez réellement poursuivre l'exécution dans le corps du `case` immédiatement suivant, vous devez écrire explicitement **`fallthrough`** comme dernière instruction du `case`.

**Attention critique** : `fallthrough` transfère le contrôle **inconditionnellement** dans le corps du `case` suivant **sans évaluer la condition** de ce `case` suivant. Il est interdit dans le dernier `case` (ou `default`) ainsi que dans un *type switch*.

Dans 99 % des cas, un **cas multiple** (`case a, b:`) est préférable et bien plus sûr que `fallthrough`.

### 2.4. Aperçu du *type switch* (approfondi au Chapitre 6)

Go possède aussi une variante dédiée aux interfaces pour tester le type dynamique d'une valeur :

```go
switch v := x.(type) {
case int:
	fmt.Println("entier:", v)
case string:
	fmt.Println("chaîne:", v)
default:
	fmt.Printf("autre type: %T\n", v)
}
```

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) (`classifier.go`, `classifier_test.go`, `go.mod`).

Extrait illustrant `switch` avec expression (cas multiples) et `switch` sans expression :

```go
package main

import "fmt"

func httpCategory(code int) string {
	switch {
	case code >= 200 && code <= 299:
		return "2xx Success"
	case code >= 300 && code <= 399:
		return "3xx Redirection"
	case code >= 400 && code <= 499:
		return "4xx Client Error"
	case code >= 500 && code <= 599:
		return "5xx Server Error"
	default:
		return "Unknown"
	}
}

func isIdempotentMethod(method string) bool {
	switch method {
	case "GET", "HEAD", "PUT", "DELETE", "OPTIONS":
		return true
	default:
		return false
	}
}

func main() {
	fmt.Println(httpCategory(201), httpCategory(404), httpCategory(503))
	fmt.Println("GET idempotent:", isIdempotentMethod("GET"))
	fmt.Println("POST idempotent:", isIdempotentMethod("POST"))
}
```

Exécution des tests du module d'exercice :

```bash
cd courses/part_02_go_language_mastery/ch03_syntax_types_and_control_flow/10_switch_statement/exercises
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **`break` à l'intérieur d'un `switch` imbriqué dans une boucle `for`** : piège très classique en Go ! Un simple `break` dans un `case` de `switch` sort **du `switch`**, **pas de la boucle `for` englobante**. Pour sortir de la boucle `for`, il faut poser une étiquette (*label*, section `3.13`).
- **Utiliser `fallthrough` à la place de cas multiples** : `fallthrough` ne teste pas la condition du `case` suivant et rend l'ordre des cas fragile lors de la maintenance. Utilisez `case a, b:` plutôt que `fallthrough`.
- **Oublier un cas dans un `switch` sur une énumération** : le compilateur Go ne vérifie pas l'exhaustivité d'un `switch` sur des constantes `iota`. Ajoutez toujours un `default` qui retourne une erreur ou gère explicitement les valeurs inattendues (des linters comme `exhaustive` peuvent également aider).
- **Cas dupliqués constants** : si deux `case` contiennent la même constante (ex. deux `case 1:`), le compilateur rejette le code. Si les expressions sont des variables, le premier `case` qui correspond gagne.

---

## 5. Vérification

1. En Go, que se passe-t-il si on écrit :
   ```go
   switch x {
   case 1:
   case 2:
       fmt.Println("un ou deux")
   }
   ```
   lorsque `x == 1` ? Comment faut-il l'écrire en Go idiomatique ?
2. Quelle est la différence entre `switch x { ... }` et `switch { ... }` ?
3. Si un `switch` se trouve dans une boucle `for`, que fait une instruction `break` exécutée dans un `case` ?
4. **Mini-exercice** : lancez `go test -v -race ./...` dans [`exercises/`](./exercises/), puis ajoutez un cas pour la méthode `"TRACE"` dans `IsIdempotentMethod` et le test correspondant dans `classifier_test.go`.

---

## 6. À retenir

- En Go, les `case` d'un `switch` **ne tombent pas** dans le cas suivant (*no implicit fallthrough*) ; pas besoin de `break` en fin de `case`.
- Regroupez plusieurs valeurs dans un même cas avec des virgules : `case "GET", "HEAD":`.
- Le `switch` sans expression (`switch { ... }`) remplace proprement les longues chaînes `if / else if / else`.
- Un `break` dans un `switch` sort du `switch`, pas d'une boucle `for` englobante.

---

### Références fiables

- *The Go Programming Language Specification — Switch statements* — `go.dev/ref/spec#Switch_statements`
- *Effective Go — Switch* — `go.dev/doc/effective_go#switch`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 4 (Erreur #35 : *Using `break` inside a `switch` or `select` in a loop*)

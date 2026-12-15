# 3.11. Boucle `for` : forme classique, forme `while`, boucle infinie

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3B — Contrôler le déroulement d'un programme)
- **Point du sommaire** : `3.11` (`sources/table_of_contents.md`)

---

## 1. Intuition

Go ne possède qu'**un seul mot-clé de boucle : `for`**. Il n'existe ni `while` ni `do ... while`. Un seul mot-clé unifie toutes les formes d'itération (compteur classique, condition de continuation, boucle infinie, et parcours `for range` vu en `3.12`), ce qui simplifie la grammaire du langage sans réduire son expressivité.

---

## 2. Explication structurée

### 2.1. Les trois formes de `for` (hors `for range`)

| Forme | Syntaxe | Équivalent conceptuel | Cas d'usage typique |
| :--- | :--- | :--- | :--- |
| **Classique (3 clauses)** | `for init; cond; post { ... }` | `for` du C / Java | Compteur, pas personnalisé (`i += 2`), parcours par indice ou à rebours |
| **Condition seule** | `for cond { ... }` | `while (cond)` | Tant qu'un état est vrai, lecture avec `scanner.Scan()`, retries |
| **Infinie** | `for { ... }` | `while (true)` | Boucle d'événements, serveur réseau (`Accept()`), worker consommant un channel |

### 2.2. Détail de la forme à 3 clauses (`for init; cond; post`)

```go
for i := 0; i < 10; i++ {
	fmt.Println(i)
}
```

- **`init`** : exécuté **une seule fois** avant la première itération. Les variables déclarées avec `:=` ici ont une portée limitée à la boucle `for`.
- **`cond`** : expression booléenne évaluée **avant chaque itération**. Si elle vaut `false`, la boucle s'arrête.
- **`post`** : exécuté **à la fin de chaque itération** (y compris lorsqu'un `continue` est exécuté).

Chacune des trois clauses peut être omise. Go n'autorise pas l'opérateur virgule du C dans `init` ou `post`, mais autorise l'**affectation parallèle** :

```go
for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
	s[i], s[j] = s[j], s[i]
}
```

### 2.3. Forme `while` (`for cond`)

Lorsque `init` et `post` sont omis, on supprime les points-virgules :

```go
n := 1
for n < 100 {
	n *= 2
}
```

C'est la forme standard avec les itérateurs de la bibliothèque standard, par exemple `for scanner.Scan() { ... }`.

### 2.4. Boucle infinie (`for { ... }`) et équivalent `do ... while`

Une boucle sans condition tourne indéfiniment jusqu'à rencontrer un `break`, un `return` ou un `panic` :

```go
for {
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	go handle(conn)
}
```

Pour reproduire un **`do ... while`** (exécuter le corps au moins une fois, puis tester la condition en fin d'itération), l'idiome Go utilise `for { ... }` avec une condition d'arrêt en fin de corps :

```go
for {
	ok := attempt()
	if ok {
		break
	}
}
```

### 2.5. Portée des variables de boucle depuis Go 1.22

**Changement majeur de sémantique introduit en Go 1.22** (actif pour tout module avec `go 1.22` ou supérieur dans `go.mod`, dont Go 1.25) :

Dans une boucle `for i := 0; i < 3; i++`, la variable `i` est désormais **allouée par itération** (une instance distincte par tour de boucle), et non plus partagée sur une seule adresse mémoire entre toutes les itérations. Cela élimine le piège historique des closures et goroutines lancées dans une boucle qui capturaient toutes la dernière valeur de `i`.

---

## 3. Pratique / Code

```go
package main

import "fmt"

func main() {
	// 1. Forme classique avec deux indices (affectation parallèle).
	nums := []int{1, 2, 3, 4, 5}
	for i, j := 0, len(nums)-1; i < j; i, j = i+1, j-1 {
		nums[i], nums[j] = nums[j], nums[i]
	}
	fmt.Println("inversé:", nums)

	// 2. Forme 'while' : plus petite puissance de 2 >= 1000.
	power := 1
	for power < 1000 {
		power *= 2
	}
	fmt.Println("puissance de 2 >= 1000:", power)

	// 3. Boucle infinie avec sortie explicite (équivalent do-while).
	attempts := 0
	for {
		attempts++
		if attempts == 3 {
			fmt.Printf("succès à la tentative %d\n", attempts)
			break
		}
	}
}
```

---

## 4. Pièges courants et compromis

- **Boucle infinie involontaire avec entier non signé à rebours** :
  ```go
  // BUG : i est uint, donc i >= 0 est TOUJOURS vrai !
  // Après i == 0, i-- produit math.MaxUint (wrap-around).
  for i := uint(5); i >= 0; i-- { ... }
  ```
  Utilisez toujours un entier signé `int` pour les boucles décroissantes (`for i := len(s) - 1; i >= 0; i--`).
- **Modifier la borne ou l'indice dans le corps sans attention** : si vous modifiez `i` à l'intérieur d'un `for i := 0; i < n; i++`, n'oubliez pas que `i++` s'exécute quand même en fin d'itération.
- **Oublier la condition de sortie dans une boucle `for { ... }`** : dans un service réel, associez toujours une boucle de fond à une condition d'arrêt propre (fermeture d'un channel ou `ctx.Done()`).
- **Écrire `for i := 0; i < len(s); i++` quand `for range` suffit** : préférez `for range` (section `3.12`) pour les parcours séquentiels standards, plus concis et moins sujets aux erreurs d'indice (`<=` au lieu de `<`).

---

## 5. Vérification

1. Pourquoi la boucle `for i := uint(3); i >= 0; i--` ne se termine-t-elle jamais ?
2. Comment écrit-on en Go idiomatique l'équivalent d'une boucle `do { ... } while (cond)` ?
3. Comment incrémenter deux variables (`i` et `j`) dans la clause `post` d'un `for` en Go ?
4. **Mini-exercice** : écrivez une fonction `sumDigits(n int) int` utilisant une boucle `for` en forme `while` pour calculer la somme des chiffres décimaux d'un entier positif (ex. `1234` → `10`).

---

## 6. À retenir

- `for` est l'**unique** mot-clé de boucle en Go et couvre 3 formes : `for init; cond; post`, `for cond` (équivalent `while`) et `for` (boucle infinie).
- Pas de parenthèses autour des clauses, accolades `{}` obligatoires.
- L'affectation parallèle (`i, j = i+1, j-1`) permet de gérer plusieurs compteurs dans `init` et `post`.
- N'utilisez jamais un `uint` pour une boucle décroissante avec `i >= 0`.
- Depuis Go 1.22, les variables déclarées dans une boucle `for` ont une instance par itération.

---

### Références fiables

- *The Go Programming Language Specification — For statements* — `go.dev/ref/spec#For_statements`
- *Effective Go — For* — `go.dev/doc/effective_go#for`
- *The Go Blog — Fixing For Loops in Go 1.22* — `go.dev/blog/loopvar-preview`

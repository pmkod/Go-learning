# 4.2. Valeurs de retour nommées : utilité et pièges

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'une fonction retourne plusieurs valeurs du même type — par exemple deux `float64` ou deux `int` — la signature `func coordinates(addr string) (float64, float64)` ne dit rien sur l'ordre des valeurs retournées. De plus, dans certains cas (notamment avec `defer`, vu au point `4.5`), une fonction doit pouvoir inspecter ou modifier la valeur d'erreur retournée juste avant de rendre la main à l'appelant.

Go permet de **nommer les paramètres de retour** directement dans la signature. Ces noms se comportent alors comme des variables locales pré-déclarées et initialisées à leur valeur zéro dès l'entrée dans la fonction.

---

## 2. Explication structurée

### 2.1. Syntaxe et sémantique

```go
func splitDuration(totalSeconds int) (minutes, seconds int) {
    minutes = totalSeconds / 60
    seconds = totalSeconds % 60
    return minutes, seconds
}
```

Règles issues de la spécification Go :
- **Parenthèses obligatoires** : même s'il n'y a qu'une seule valeur de retour nommée, les parenthèses sont requises : `func count() (n int)` (et non `func count() n int`).
- **Tout ou rien** : dans une même signature, soit **toutes** les valeurs de retour sont nommées, soit **aucune** ne l'est. On ne peut pas écrire `(result int, error)`.
- **Initialisation à la valeur zéro** : à l'entrée de la fonction, les variables de retour nommées existent déjà dans la portée du corps de la fonction avec leur valeur zéro (`0`, `""`, `false`, `nil`, etc.).
- **Portée** : les paramètres d'entrée et les valeurs de retour nommées partagent la même portée lexicale que le bloc externe de la fonction ; leurs noms ne peuvent donc pas entrer en collision entre eux.

### 2.2. Retour nu (*naked return* / *bare return*)

Lorsque les valeurs de retour sont nommées, une instruction `return` sans expression renvoie automatiquement les valeurs courantes de ces variables :

```go
func minMax(a, b int) (min, max int) {
    if a <= b {
        min, max = a, b
        return // retourne (min, max)
    }
    min, max = b, a
    return // retourne (min, max)
}
```

Un `return` explicite reste toujours autorisé (et souvent préférable) même lorsque les retours sont nommés : `return min, max`.

### 2.3. Les deux usages légitimes en Go idiomatique

| Cas d'usage | Justification technique | Exemple |
| :--- | :--- | :--- |
| **Documentation dans la signature** | Clarifie l'ordre de plusieurs retours de même type dans `go doc` et l'auto-complétion `gopls` | `func bounds() (min, max int)` ou `func Cut(s, sep string) (before, after string, found bool)` |
| **Modification du retour dans un `defer`** | Une fonction différée (`defer`) s'exécute après l'évaluation du `return` mais avant le retour effectif à l'appelant ; nommer `(err error)` permet à `defer` d'inspecter ou d'enrichir l'erreur retournée | Fermeture de fichier / transaction SQL avec capture de l'erreur de `Close()` |

---

## 3. Pratique / Code

```go
package main

import (
	"errors"
	"fmt"
)

// divideAndRemainder documente explicitement le rôle de chaque int retourné.
// Même avec des retours nommés, un return explicite reste clair et sans ambiguïté.
func divideAndRemainder(a, b int) (quotient, remainder int, err error) {
	if b == 0 {
		return 0, 0, errors.New("diviseur nul")
	}
	return a / b, a % b, nil
}

// withContext illustre l'usage idiomatique d'un retour nommé (err error)
// combiné avec defer pour enrichir toute erreur retournée par la fonction.
func withContext(op string, fail bool) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%s: %w", op, err)
		}
	}()

	if fail {
		return errors.New("connexion refusée")
	}
	return nil
}

func main() {
	q, r, err := divideAndRemainder(23, 4)
	fmt.Printf("q=%d r=%d err=%v\n", q, r, err)

	fmt.Println("ok  :", withContext("sync", false))
	fmt.Println("err :", withContext("sync", true))
}
```

Sortie attendue :

```text
q=5 r=3 err=<nil>
ok  : <nil>
err : sync: connexion refusée
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Masquage de variable (*shadowing*) avec `:=`** : c'est le piège le plus fréquent avec les retours nommés. Si une variable de retour `err` est redéclarée dans un bloc interne (`if`, `for`), le compilateur **interdit** un *naked return* lorsque la variable de retour est masquée dans ce bloc (`err is shadowed during return`). Pire : si vous quittez le bloc interne et faites un *naked return* ensuite, la variable de retour `err` du bloc externe vaut toujours `nil` !

   ```go
   // BUG SUBTIL :
   func load() (data string, err error) {
       if true {
           data, err := fetch() // redéclare deux nouvelles variables locales au bloc if !
           _ = data
           _ = err
       }
       return // retourne ("", nil) car les variables de retour n'ont jamais été modifiées !
   }
   ```

2. **Lisibilité dégradée des *naked returns* dans les fonctions longues** : dans une fonction de 30+ lignes avec plusieurs branches, un `return` nu oblige le lecteur à remonter jusqu'à la signature et à tracer toutes les affectations intermédiaires pour savoir ce qui est renvoyé.
3. **Effet de bord involontaire sur la valeur zéro** : un retour nommé modifié en cours de calcul puis quitté sur une branche d'erreur via `return` nu renvoie un état partiellement calculé au lieu de la valeur zéro attendue.

   ```go
   func parse() (n int, err error) {
       n = 42
       err = errors.New("invalide")
       return // retourne (42, err) alors qu'on attendait (0, err)
   }
   ```

### Compromis d'ingénierie

- **Nommer les retours pour la clarté de l'API, mais conserver des `return` explicites** : c'est la recommandation dominante en production (*100 Go Mistakes*, #43 ; *Effective Go*). Nommez les retours quand le type seul est ambigu (`(lat, lng float64)`) ou quand un `defer` doit modifier `err`, et écrivez `return lat, lng` explicitement dans le corps (sauf fonctions triviales de quelques lignes).
- **Activer l'analyse `shadow` dans `go vet` / `gopls`** : `go vet -vettool=$(which shadow) ./...` ou l'analyseur `shadow` de `gopls` détecte automatiquement le masquage de variables.

---

## 5. Vérification

1. **Question 1** : La signature `func read(p []byte) (n int, error)` est-elle valide en Go ? Pourquoi ?
2. **Question 2** : Dans le code ci-dessous, que retourne `compute()` ? Expliquez précisément pourquoi.
   ```go
   func compute() (res int) {
       res = 10
       if true {
           res := 20
           _ = res
       }
       return
   }
   ```
3. **Mini-exercice** : Écrivez une fonction `safeDivide(a, b int) (quotient int, err error)` qui utilise un `defer` pour ajouter le contexte `"safeDivide: "` à toute erreur non-`nil` retournée, tout en utilisant des instructions `return` explicites. Vérifiez le comportement pour `b == 0` et `b != 0`.

---

## 6. À retenir

- Les valeurs de retour nommées sont des variables locales pré-déclarées à leur valeur zéro dès l'entrée de la fonction.
- Dans une signature, on nomme soit **toutes** les valeurs de retour, soit **aucune**, et les parenthèses sont obligatoires.
- Deux usages idiomatiques majeurs : lever l'ambiguïté de plusieurs retours de même type dans la signature, et permettre à un `defer` d'inspecter ou modifier une erreur retournée.
- Évitez les *naked returns* hors fonctions très courtes : ils nuisent à la lisibilité et exposent au piège du *shadowing* (`:=` dans un bloc interne).

### Références fiables

- *The Go Programming Language Specification* — [Return statements](https://go.dev/ref/spec#Return_statements)
- *Effective Go* — [Named result parameters](https://go.dev/doc/effective_go#named-results)
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Mistake #43 (*Never using named result parameters*) et #44 (*Unintended side effects with named result parameters*)

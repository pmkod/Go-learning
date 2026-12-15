# 7.1. Philosophie de la gestion d'erreurs en Go : les erreurs sont des valeurs

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Dans de nombreux langages (Java, Python, C#, JavaScript), les erreurs sont signalées par des **exceptions** : un mécanisme de contrôle de flux parallèle qui interrompt brutalement l'exécution d'une fonction et remonte la pile d'appels jusqu'au premier bloc `catch` / `except` compatible. Ce modèle masque souvent quels appels peuvent échouer et par quel chemin l'exécution sort d'une fonction.

Go adopte le parti pris inverse : **une erreur est une valeur ordinaire**, retournée explicitement par la fonction via les retours multiples, au même titre que le résultat principal. Elle est manipulée avec les structures de contrôle standard (`if`, `switch`, retours de fonctions, champs de `struct`).

---

## 2. Explication structurée

### 2.1. Retours multiples et convention de signature

En Go, une fonction susceptible d'échouer retourne une valeur de type `error` en **dernier paramètre de retour** :

```go
func Open(name string) (*os.File, error)
func Atoi(s string) (int, error)
func Read(p []byte) (n int, err error)
```

Le contrat idiomatique entre l'appelé et l'appelant repose sur trois règles :
1. Si l'opération réussit, `err == nil` et les autres valeurs de retour sont valides.
2. Si l'opération échoue, `err != nil` et les autres valeurs de retour sont généralement à leur **valeur zéro** (sauf documentation explicite contraire, comme `io.Reader.Read` qui peut retourner `n > 0` octets lus **et** `err == io.EOF` simultanément).
3. L'appelant vérifie `err != nil` **avant** d'utiliser la valeur retournée.

### 2.2. Contrôle de flux explicite vs exceptions

| Critère | Erreurs comme valeurs (Go) | Exceptions (`try`/`catch`) |
| :--- | :--- | :--- |
| **Visibilité dans la signature** | Explicite : la présence de `error` dans les types de retour indique que l'appel peut échouer | Implicite (sauf exceptions vérifiées en Java), les points de sortie sont cachés |
| **Chemin d'exécution** | Linéaire et lisible ligne par ligne (`if err != nil { return ... }`) | Sauts non locaux dans la pile d'appels |
| **Traitement** | Forcé à proximité immédiate de l'appel (ou ignoré explicitement via `_`) | Peut être capturé plusieurs couches plus haut, ou oublié |
| **Coût à l'exécution** | Coût d'un retour de valeur et d'une comparaison de pointeur/interface | Coût potentiellement élevé lors du déroulement de pile (*stack unwinding*) |
| **Verbosité** | Répétition visible des blocs `if err != nil` | Code nominal plus compact, mais gestion fine parfois regroupée dans un `try` trop large |

### 2.3. Conséquence directe : « Errors are values »

L'article de référence de Rob Pike (*Errors are values*, blog officiel Go, 2015) souligne une idée fondamentale : puisque les erreurs sont des valeurs, **on peut les programmer**, pas seulement répéter mécaniquement `if err != nil`.

Concrètement, une valeur d'erreur peut être :
- stockée dans un champ de `struct` pour court-circuiter une séquence d'opérations et ne vérifier l'erreur qu'une seule fois à la fin (pattern utilisé par `bufio.Scanner` avec `scanner.Err()`) ;
- passée en argument à une fonction ou envoyée sur un channel ;
- transformée, enrichie de contexte ou agrégée avec d'autres erreurs ;
- inspectée programmatiquement pour adapter la décision métier (retry, fallback, code HTTP).

### 2.4. Le chemin nominal aligné à gauche (*happy path*)

En Go idiomatique, on traite l'erreur en premier avec un retour anticipé (*early return*), ce qui évite d'imbriquer le code nominal dans des blocs `else` :

```go
// Idiomatique : retour anticipé, chemin nominal non indenté
data, err := os.ReadFile(path)
if err != nil {
    return fmt.Errorf("read config %q: %w", path, err)
}
// suite du traitement nominal...
```

---

## 3. Pratique / Code

### 3.1. Retour anticipé classique vs état d'erreur encapsulé

Lorsque plusieurs opérations successives suivent exactement la même logique d'arrêt sur première erreur (par exemple, écrire une séquence de lignes dans un flux), stocker la première erreur dans une `struct` supprime la répétition tout en gardant un contrôle strict :

```go
package main

import (
	"bytes"
	"fmt"
	"io"
)

// errWriter encapsule un io.Writer et mémorise la première erreur survenue.
// Les appels suivants à writeString deviennent des no-ops tant que err != nil.
type errWriter struct {
	w   io.Writer
	err error
}

func (ew *errWriter) writeString(s string) {
	if ew.err != nil {
		return
	}
	_, ew.err = io.WriteString(ew.w, s)
}

func formatReport(w io.Writer, title string, lines []string) error {
	ew := &errWriter{w: w}
	ew.writeString("=== " + title + " ===\n")
	for _, line := range lines {
		ew.writeString("- " + line + "\n")
	}
	return ew.err
}

func main() {
	var buf bytes.Buffer
	if err := formatReport(&buf, "Bilan", []string{"CPU: OK", "RAM: OK"}); err != nil {
		fmt.Println("erreur :", err)
		return
	}
	fmt.Print(buf.String())
}
```

### 3.2. Exemple de la bibliothèque standard : `bufio.Scanner`

`bufio.Scanner` applique exactement ce principe : la boucle `for scanner.Scan()` s'arrête soit en fin de flux (`io.EOF`), soit à la première erreur de lecture. L'appelant vérifie l'erreur **une seule fois** après la boucle :

```go
scanner := bufio.NewScanner(r)
for scanner.Scan() {
    process(scanner.Text())
}
if err := scanner.Err(); err != nil {
    return fmt.Errorf("scan input: %w", err)
}
```

---

## 4. Pièges courants et compromis

- **Ignorer silencieusement une erreur avec `_` (ou ne pas capturer le retour)** : masquer l'erreur de `f.Close()` sur un fichier ouvert en écriture peut faire passer inaperçu un échec de *flush* disque (quota dépassé, erreur I/O). Si une erreur est volontairement ignorée (ex. `fmt.Fprintln` sur une sortie de diagnostic), documentez pourquoi.
- **Vérifier `err` trop tard** : déréférencer `*os.File` ou utiliser le résultat avant `if err != nil` provoque un *nil pointer dereference* (`panic`) ou un traitement sur une valeur zéro incohérente.
- **Confondre erreur attendue et `panic`** : un fichier absent, un JSON invalide ou un timeout réseau sont des **erreurs normales** qui doivent être retournées via `error`, jamais signalées par `panic` (voir point `7.6`).
- **Compromis du pattern `errWriter`** : il est pertinent uniquement pour une série d'opérations homogènes où aucune étape intermédiaire ne dépend d'une valeur calculée par la précédente. Pour un flux métier hétérogène, les `if err != nil` explicites restent plus clairs et plus faciles à déboguer.

---

## 5. Vérification

1. Pourquoi Go n'utilise-t-il pas un mécanisme d'exceptions (`try`/`catch`) pour les erreurs courantes ? Citez au moins deux conséquences concrètes sur la lisibilité et l'exécution du code.
2. Dans `n, err := r.Read(buf)`, pourquoi faut-il lire la documentation de `io.Reader` au lieu de supposer que `err != nil` implique toujours `n == 0` ?
3. **Mini-exercice** : réécrivez le code suivant pour éliminer les blocs `else` inutiles et respecter le style idiomatique *happy path* :

```go
func loadUserAge(raw string) (int, error) {
	age, err := strconv.Atoi(raw)
	if err == nil {
		if age >= 0 {
			return age, nil
		} else {
			return 0, errors.New("age must be non-negative")
		}
	} else {
		return 0, err
	}
}
```

---

## 6. À retenir

- En Go, les erreurs sont des **valeurs ordinaires** retournées en dernière position par les fonctions susceptibles d'échouer.
- Le contrôle de flux d'erreur est **explicite** : chaque point d'échec potentiel est visible dans la signature et au point d'appel.
- Privilégiez le retour anticipé (`if err != nil { return ... }`) pour garder le chemin nominal non indenté.
- Parce que les erreurs sont des valeurs, on peut factoriser leur gestion (ex. état d'erreur mémorisé dans une `struct`, comme `bufio.Scanner`) lorsque la répétition nuit à la lisibilité.

---

### Références fiables

- Rob Pike, *Errors are values* — `go.dev/blog/errors-are-values`
- *Error handling and Go* — `go.dev/blog/error-handling-and-go`
- *Effective Go — Errors* — `go.dev/doc/effective_go#errors`
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, Chapitre 5.4 (« Errors »)

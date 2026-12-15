# 7.3. Enrichir et chaîner les erreurs (*error wrapping* avec `%w` et `errors.Join`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'une erreur bas niveau (ex. `open /etc/app.yaml: no such file or directory`) remonte plusieurs couches d'appels (`loadConfig` → `initServer` → `main`), retourner l'erreur brute sans ajout prive l'opérateur du contexte métier (quelle opération était en cours, pour quel identifiant). Inversement, la remplacer par un nouveau texte avec `fmt.Errorf("...: %v", err)` détruit l'erreur d'origine et empêche les couches supérieures de tester sa cause réelle (ex. vérifier `os.ErrNotExist`).

L'**enveloppement d'erreur** (*error wrapping*) résout ces deux exigences simultanément : ajouter du contexte textuel **tout en conservant une référence typée** vers la ou les erreurs sous-jacentes.

---

## 2. Explication structurée

### 2.1. Envelopper avec `fmt.Errorf` et le verbe `%w`

Introduit en Go 1.13, le verbe `%w` dans `fmt.Errorf` formate l'erreur comme `%v` **et** stocke l'erreur d'origine dans un type interne qui implémente `Unwrap` :

```go
data, err := os.ReadFile(path)
if err != nil {
	return nil, fmt.Errorf("load config %q: %w", path, err)
}
```

- L'appel à `err.Error()` produit : `load config "/etc/app.yaml": open /etc/app.yaml: no such file or directory`.
- La référence vers l'erreur retournée par `os.ReadFile` est conservée et parcourable par `errors.Is` et `errors.As`.

### 2.2. Les deux formes de `Unwrap` (chaîne simple et arbre d'erreurs)

Le package `errors` reconnaît deux méthodes `Unwrap` :

1. **Enveloppement simple (`Unwrap() error`)** : une erreur enveloppe une unique erreur cause, formant une chaîne linéaire :
   ```text
   errApp ("init server: ...")
     └─ Unwrap() -> errConfig ("load config: ...")
                      └─ Unwrap() -> *os.PathError ("open ...: no such file or directory")
                                       └─ Unwrap() -> syscall.Errno (ENOENT)
   ```
   La fonction `errors.Unwrap(err)` appelle `Unwrap() error` **une seule fois** (elle retourne `nil` si `err` n'implémente pas `Unwrap() error`, y compris si `err` implémente `Unwrap() []error`).

2. **Enveloppement multiple (`Unwrap() []error`, depuis Go 1.20)** : une erreur agrège plusieurs erreurs causes, formant un **arbre** d'erreurs. Deux moyens standards produisent une erreur implémentant `Unwrap() []error` :
   - **`fmt.Errorf` avec plusieurs `%w`** :
     ```go
     return fmt.Errorf("sync failed: primary=%w, fallback=%w", errPrimary, errFallback)
     ```
   - **`errors.Join(errs ...error) error`** : combine un nombre arbitraire d'erreurs, ignore les éléments `nil`, et retourne `nil` si tous les arguments sont `nil`. Les messages sont concaténés séparés par un saut de ligne `\n`.

### 2.3. `%w` vs `%v` : un choix d'API, pas un automatisme

Utiliser `%w` expose l'erreur sous-jacente dans le contrat de votre fonction : les appelants peuvent désormais dépendre de sa nature via `errors.Is` ou `errors.As`.

| Verbe | Préserve la chaîne `Unwrap` ? | Usage recommandé |
| :--- | :--- | :--- |
| **`%w`** | Oui | Lorsque l'appelant peut légitimement inspecter la cause (ex. `os.ErrNotExist`, `context.Canceled`, erreur domaine) |
| **`%v`** | Non | À une frontière d'abstraction où vous voulez **masquer** un détail d'implémentation (ex. ne pas exposer une erreur interne d'un driver SQL à une couche externe) |

### 2.4. Implémenter `Unwrap()` sur un type d'erreur personnalisé

Si vous créez un type d'erreur structuré qui encapsule une erreur cause, ajoutez-lui la méthode `Unwrap() error` pour qu'il s'intègre nativement avec `errors.Is` et `errors.As` :

```go
type ConfigError struct {
	Path string
	Err  error
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config %q: %v", e.Path, e.Err)
}

func (e *ConfigError) Unwrap() error {
	return e.Err
}
```

---

## 3. Pratique / Code

### 3.1. Enveloppement en chaîne et agrégation avec `errors.Join`

Un cas d'usage classique de `errors.Join` est la fermeture d'une ressource en `defer` (ex. `f.Close()`) ou la validation de plusieurs champs indépendants d'une requête sans s'arrêter à la première erreur :

```go
package main

import (
	"errors"
	"fmt"
	"os"
)

var (
	ErrEmptyName  = errors.New("name is empty")
	ErrInvalidAge = errors.New("age must be between 0 and 150")
)

func validateUser(name string, age int) error {
	var errs []error
	if name == "" {
		errs = append(errs, ErrEmptyName)
	}
	if age < 0 || age > 150 {
		errs = append(errs, ErrInvalidAge)
	}
	// Retourne nil si errs est vide.
	return errors.Join(errs...)
}

func writeFileSafe(path string, data []byte) (retErr error) {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %q: %w", path, err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			// Preserve l'erreur d'écriture ET l'erreur de fermeture.
			retErr = errors.Join(retErr, fmt.Errorf("close %q: %w", path, cerr))
		}
	}()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}

func main() {
	if err := validateUser("", -5); err != nil {
		fmt.Println("erreurs de validation :")
		fmt.Println(err)
		fmt.Println("contient ErrEmptyName  :", errors.Is(err, ErrEmptyName))
		fmt.Println("contient ErrInvalidAge :", errors.Is(err, ErrInvalidAge))
	}
}
```

---

## 4. Pièges courants et compromis

- **Appeler `errors.Unwrap` dans une boucle au lieu d'utiliser `errors.Is` / `errors.As`** : `errors.Unwrap` ne gère que `Unwrap() error` et retourne `nil` sur les erreurs issues de `errors.Join` ou de `fmt.Errorf` multi-`%w` (qui implémentent `Unwrap() []error`). De plus, `errors.Unwrap` ne tient pas compte des méthodes personnalisées `Is(error) bool` et `As(any) bool`.
- **Envelopper avec `%w` à chaque couche en répétant le même contexte** : produit des messages redondants (`failed to get user: failed to query user: failed to exec query: ...`). Chaque couche doit apporter un fait nouveau (nom de l'opération, identifiant, paramètre) et rien d'autre.
- **Passer `nil` à `%w`** : `fmt.Errorf("op: %w", nil)` crée une erreur **non-nil** dont le texte contient `%!w(<nil>)` (détecté par `go vet`). Vérifiez toujours `err != nil` avant d'envelopper.
- **Exposer involontairement des détails internes avec `%w`** : dans une bibliothèque publique, envelopper une erreur provenant d'une dépendance tierce avec `%w` peut transformer cette dépendance en partie intégrante de votre contrat public. Si vous changez de dépendance plus tard, vous risquez de casser les appelants qui faisaient `errors.Is`/`errors.As` dessus.

---

## 5. Vérification

1. Quelle est la différence entre `fmt.Errorf("read: %v", err)` et `fmt.Errorf("read: %w", err)` du point de vue d'un appelant qui utilise `errors.Is` ?
2. Que retourne `errors.Join(nil, nil)` ? Que retourne `errors.Unwrap(errors.Join(err1, err2))` ?
3. **Mini-exercice** : écrivez une fonction `closeAll(closers ...io.Closer) error` qui tente de fermer **tous** les `io.Closer` (même si l'un d'eux échoue) et retourne une erreur agrégée via `errors.Join` contenant toutes les erreurs de fermeture rencontrées (ou `nil` si tout a réussi).

---

## 6. À retenir

- `%w` dans `fmt.Errorf` ajoute du contexte tout en conservant la référence vers l'erreur d'origine pour `errors.Is` et `errors.As`.
- Depuis Go 1.20, Go supporte les **arbres d'erreurs** via `Unwrap() []error`, produits par `errors.Join` ou par `fmt.Errorf` avec plusieurs `%w`.
- Choisir `%w` ou `%v` est une décision d'architecture : `%w` expose la cause dans l'API, `%v` l'isole.
- `errors.Join` ignore les `nil` et retourne `nil` si aucune erreur non-`nil` n'est présente, ce qui le rend particulièrement utile pour les validations multi-champs et le nettoyage en `defer`.

---

### Références fiables

- *Working with Errors in Go 1.13* — `go.dev/blog/go1.13-errors`
- Package standard `errors` (`Join`, `Unwrap`) — `pkg.go.dev/errors`
- Package standard `fmt` (`Errorf`) — `pkg.go.dev/fmt#Errorf`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 7 (« Error Management »)

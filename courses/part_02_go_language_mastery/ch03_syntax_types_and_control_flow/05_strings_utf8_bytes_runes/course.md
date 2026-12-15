# 3.5. Chaînes de caractères (`string`), UTF-8, octets (`byte`) et points de code (`rune`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 3 — Syntaxe, types fondamentaux et contrôle de flux (3A — Premiers pas en Go)
- **Point du sommaire** : `3.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

En Go, une `string` n'est pas un tableau de caractères de taille fixe : c'est une **séquence immuable d'octets arbitraires**, qui par convention (et pour tous les littéraux du code source Go) contient du texte encodé en **UTF-8**.

Cette distinction explique pourquoi `len("é")` vaut `2` et non `1` : en UTF-8, le caractère `'é'` (point de code Unicode `U+00E9`) occupe 2 octets (`0xC3 0xA9`), alors qu'un caractère ASCII comme `'A'` (`U+0041`) n'en occupe qu'un seul (`0x41`). Maîtriser la différence entre **octet (`byte`)**, **point de code Unicode (`rune`)** et **chaîne (`string`)** est indispensable pour manipuler du texte international sans corrompre les caractères.

---

## 2. Explication structurée

### 2.1. Représentation mémoire d'une `string`

Sur une architecture 64 bits, une valeur de type `string` est un en-tête de **16 octets** composé de deux champs (cf. `reflect.StringHeader` / `unsafe.StringData`) :
- un pointeur vers le premier octet d'un tableau d'octets immuable ;
- une longueur entière (`int`) exprimée en **octets**.

Conséquences directes :
- Copier une `string` (passage à une fonction, affectation) copie uniquement cet en-tête de 16 octets en temps constant $O(1)$, jamais les octets du texte.
- Une `string` est **immuable** : `s[0] = 'X'` est une erreur de compilation. Toute modification produit une nouvelle chaîne (ou passe par un `[]byte`, un `[]rune` ou un `strings.Builder`).
- Le découpage (*slicing*) `s[i:j]` découpe par **indices d'octets** et partage le même tableau d'octets sous-jacent sans copier les données (attention à la rétention mémoire si on garde une petite sous-chaîne d'un très gros texte — Go 1.18+ fournit `strings.Clone`).

### 2.2. Littéraux de chaînes : interprétés vs bruts (*raw*)

- **Chaîne interprétée (`"..."`)** : interprète les séquences d'échappement (`\n`, `\t`, `\"`, `\\`, `\xNN`, `\uNNNN`, `\UNNNNNNNN`). Ne peut pas s'étendre sur plusieurs lignes.
- **Chaîne brute (`` `...` ``)** : aucun échappement n'est interprété et elle peut s'étendre sur plusieurs lignes (utile pour les expressions régulières, requêtes SQL, JSON de test ou chemins Windows).

### 2.3. `byte` vs `rune` vs `string`

| Concept | Type Go | Définition | Exemple sur `"café 🚀"` |
| :--- | :--- | :--- | :--- |
| **Octet brut** | `byte` (`uint8`) | Unité de stockage de 8 bits ; retourné par `s[i]` et compté par `len(s)` | `len("café 🚀")` = **10 octets** (`c`=1, `a`=1, `f`=1, `é`=2, ` `=1, `🚀`=4) |
| **Point de code Unicode** | `rune` (`int32`) | Identifiant numérique Unicode (de `U+0000` à `U+10FFFF`) ; littéral entre apostrophes `'é'` | `utf8.RuneCountInString("café 🚀")` = **6 runes** |
| **Chaîne** | `string` | Séquence immuable d'octets (encodée en UTF-8 pour les littéraux) | `"café 🚀"` |

### 2.4. Itération et conversions

1. **Boucle par indice `for i := 0; i < len(s); i++`** : parcourt **octet par octet** (`s[i]` est de type `byte`).
2. **Boucle `for i, r := range s`** : décode **UTF-8 rune par rune**. `r` est de type `rune`, et `i` est l'**indice d'octet** du début de cette rune (donc `i` peut sauter de `0` à `1`, puis `3`, puis `7`). Si des octets sont invalides en UTF-8, `range` produit `utf8.RuneError` (`U+FFFD`, `''`) et avance d'un octet.
3. **Conversions** :
   - `[]byte(s)` : alloue un slice d'octets mutable contenant une copie des octets de `s`.
   - `[]rune(s)` : décode l'UTF-8 de `s` et alloue un slice de points de code `[]rune`.
   - `string(b)` / `string(r)` : construit une nouvelle `string` à partir d'un `[]byte` ou d'un `[]rune` (avec copie mémoire).

### 2.5. Construction efficace de chaînes : `strings.Builder`

Comme `string` est immuable, concaténer dans une boucle avec `s += part` alloue et recopie l'intégralité de la chaîne accumulée à chaque itération, soit une complexité quadratique $O(n^2)$ en temps et en mémoire.

Pour concaténer plusieurs morceaux dynamiquement, utilisez **`strings.Builder`** (qui écrit dans un tampon `[]byte` interne amorti en $O(n)$) ou **`strings.Join`** si vous avez déjà un `[]string`.

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) (`utf8util.go`, `utf8util_test.go`, `go.mod`).

Voici un extrait illustrant les opérations essentielles sur UTF-8, octets et runes :

```go
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "café 🚀"

	fmt.Printf("len(s) en octets      = %d\n", len(s))
	fmt.Printf("RuneCountInString(s)  = %d\n", utf8.RuneCountInString(s))

	// Parcours UTF-8 correct : i = offset en octets, r = point de code Unicode.
	for i, r := range s {
		fmt.Printf("offset=%d rune=%q codepoint=%U largeur=%d\n", i, r, r, utf8.RuneLen(r))
	}

	// Construction efficace avec strings.Builder.
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r != ' ' {
			b.WriteRune(r)
		}
	}
	fmt.Println("sans espace:", b.String())
}
```

Exécution des tests du module d'exercice :

```bash
cd courses/part_02_go_language_mastery/ch03_syntax_types_and_control_flow/05_strings_utf8_bytes_runes/exercises
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Découper une chaîne UTF-8 par indice d'octet (`s[:n]`)** : si `n` tombe au milieu d'un caractère multi-octets (ex. `"été"[:1]`), vous obtenez un octet UTF-8 tronqué et invalide (`"\xc3"`). Pour tronquer à $N$ caractères Unicode, itérez avec `for range` ou convertissez en `[]rune`.
- **Confondre `len(s)` et nombre de caractères** : `len(s)` compte toujours des **octets** en $O(1)$. `utf8.RuneCountInString(s)` compte des **runes** en $O(n)$.
- **Rétention mémoire sur une sous-chaîne** : garder `sub := hugeString[:10]` empêche le ramasse-miettes de libérer le tableau d'octets de `hugeString`. Utilisez `strings.Clone(hugeString[:10])` pour détacher la copie.
- **Concaténation avec `+=` dans une boucle** : coût $O(n^2)$ en allocations. Préférez `strings.Builder` (avec `b.Grow(...)` si la taille finale est estimable).
- **Runes ≠ graphèmes visuels** : certains emojis composés (ex. drapeaux ou séquences avec *Zero Width Joiner*) ou lettres avec diacritiques combinants comportent plusieurs `rune` pour un seul caractère affiché. Pour le découpage typographique visuel, il faut un segmenteur de graphèmes (UAX #29).

---

## 5. Vérification

1. Pourquoi `len("Go")` vaut `2` tandis que `len("Gö")` vaut `3` ?
2. Dans `for i, r := range "éa"`, quelles valeurs successives prend `i` ?
3. Pourquoi `s[:5]` peut-il produire de l'UTF-8 invalide alors que `s` était valide ?
4. **Mini-exercice** : inspectez et exécutez les tests dans [`exercises/utf8util_test.go`](./exercises/utf8util_test.go), puis ajoutez un cas de test dans `TestReverseRunes` avec une chaîne contenant des caractères asiatiques et des emojis.

---

## 6. À retenir

- Une `string` Go est une séquence **immuable d'octets**, représentée par un en-tête `(pointeur, longueur en octets)`.
- `s[i]` et `len(s)` travaillent en **octets (`byte`)** ; `for range s` et `unicode/utf8` travaillent en **points de code Unicode (`rune`)**.
- Ne découpez jamais arbitrairement une chaîne UTF-8 par `s[:n]` sans vérifier les frontières de runes.
- Utilisez `strings.Builder` pour les concaténations en boucle et `strings.Clone` pour éviter la rétention mémoire sur de grandes chaînes.

---

### Références fiables

- *The Go Blog — Strings, bytes, runes and characters in Go* (Rob Pike) — `go.dev/blog/strings`
- *The Go Programming Language Specification — String types* — `go.dev/ref/spec#String_types`
- Documentation standard : `pkg.go.dev/unicode/utf8`, `pkg.go.dev/strings`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Chapitre 5 (Erreurs #36 à #41 sur les chaînes)

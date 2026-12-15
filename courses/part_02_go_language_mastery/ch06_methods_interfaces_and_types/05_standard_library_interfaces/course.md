# 6.5. Interfaces essentielles de la bibliothèque standard (`fmt.Stringer`, `error`, `io.Reader`, `io.Writer`, `sort.Interface`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

La puissance de la bibliothèque standard Go repose sur un petit nombre d'interfaces universelles (souvent composées d'une seule méthode). Dès que l'un de vos types implémente l'une de ces interfaces, il devient immédiatement compatible avec des dizaines de fonctions et packages standards (`fmt`, `io`, `bufio`, `encoding/json`, `compress/gzip`, `net/http`, `sort`, `container/heap`) sans écrire de code d'adaptation.

---

## 2. Explication structurée

### 2.1. `fmt.Stringer`

```go
type Stringer interface {
    String() string
}
```

Tout type implémentant `String() string` contrôle son affichage textuel lorsqu'il est passé aux fonctions de formatage du package `fmt` (`fmt.Print`, `fmt.Println`, `fmt.Sprintf("%s", v)`, `%v`).

- **Règle pratique** : déclarez généralement `String()` avec un **récepteur valeur** `func (t T) String() string` (sauf si `T` ne doit pas être copié), afin que `T` **et** `*T` satisfassent tous deux `fmt.Stringer`.

### 2.2. `error`

```go
type error interface {
    Error() string
}
```

`error` est une interface **pré-déclarée** dans le langage (accessible sans aucun import). Tout type implémentant `Error() string` est une valeur d'erreur valide. (Le traitement complet des erreurs, wrapping et `errors.Is`/`errors.As` est détaillé au Chapitre 7.)

### 2.3. `io.Reader`

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}
```

`io.Reader` représente n'importe quelle source de flux d'octets : fichier (`*os.File`), connexion TCP (`net.Conn`), corps de requête HTTP (`http.Request.Body`), tampon mémoire (`*bytes.Buffer`, `*strings.Reader`), décompresseur (`*gzip.Reader`).

**Contrat exact de `io.Reader` (à connaître impérativement)** :
1. `Read` lit **au plus `len(p)` octets** dans `p` et retourne le nombre d'octets lus `n` (`0 <= n <= len(p)`) ainsi qu'une éventuelle erreur `err`.
2. Un `Reader` peut retourner **`n > 0` ET `err == io.EOF` (ou une autre erreur) dans le même appel**.
3. Par conséquent, **l'appelant doit toujours traiter les `n` octets reçus (`p[:n]`) AVANT d'examiner `err`**.
4. Une implémentation ne doit pas retenir de référence vers la slice `p` après le retour de `Read`.

### 2.4. `io.Writer`

```go
type Writer interface {
    Write(p []byte) (n int, err error)
}
```

`io.Writer` représente n'importe quelle destination d'octets : `os.Stdout`, `*os.File`, `http.ResponseWriter`, `*bytes.Buffer`, `hash.Hash`, `io.Discard`.

**Contrat exact de `io.Writer`** :
1. `Write` écrit `len(p)` octets depuis `p` vers le flux sous-jacent et retourne le nombre d'octets écrits `n` (`0 <= n <= len(p)`).
2. **`Write` doit retourner une erreur non-`nil` si `n < len(p)`** (une écriture partielle sans erreur viole le contrat).
3. **`Write` ne doit jamais modifier le contenu de la slice `p`**, même temporairement, et ne doit pas la conserver après retour.

L'interopérabilité entre `io.Reader` et `io.Writer` permet de chaîner des flux en mémoire constante via `io.Copy(dst, src)`, `io.TeeReader`, `io.MultiWriter`, `bufio.Scanner`, `json.NewDecoder`, etc.

### 2.5. `sort.Interface` (et son alternative moderne `slices.SortFunc`)

```go
type Interface interface {
    Len() int
    Less(i, j int) bool
    Swap(i, j int)
}
```

Tout type (généralement un type défini sur une slice) qui implémente ces trois méthodes peut être trié en place par `sort.Sort`, `sort.Stable`, inversé par `sort.Reverse`, ou utilisé par `container/heap` (en ajoutant `Push`/`Pop`).

**Note Go moderne (Go 1.21+)** : pour trier une simple slice sans réutiliser un ordre prédéfini ou `container/heap`, la bibliothèque standard propose `slices.Sort` et `slices.SortFunc`, qui sont plus concis, typés statiquement grâce aux génériques et généralement plus rapides que `sort.Sort` car ils évitent le dispatch dynamique par interface sur chaque comparaison. `sort.Interface` reste néanmoins essentiel pour lire du code existant, implémenter des structures compatibles avec `container/heap`, ou encapsuler des ordres réutilisables.

### 2.6. Tableau récapitulatif

| Interface | Package | Méthode(s) | Exemples d'utilisateurs standards |
| :--- | :--- | :--- | :--- |
| `fmt.Stringer` | `fmt` | `String() string` | `fmt.Print*`, `fmt.Sprint*` |
| `error` | pré-déclaré | `Error() string` | Tout le langage et `errors`, `fmt.Errorf` |
| `io.Reader` | `io` | `Read(p []byte) (int, error)` | `io.ReadAll`, `io.Copy`, `bufio.Scanner`, `json.NewDecoder` |
| `io.Writer` | `io` | `Write(p []byte) (int, error)` | `fmt.Fprintln`, `io.Copy`, `io.MultiWriter`, `json.NewEncoder` |
| `sort.Interface` | `sort` | `Len() int`, `Less(i, j int) bool`, `Swap(i, j int)` | `sort.Sort`, `sort.Stable`, `sort.Reverse`, `sort.IsSorted` |

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) (`stream.go` et `stream_test.go`). Il implémente :
- un type `ByteSize` satisfaisant `fmt.Stringer` ;
- un décorateur `CountingWriter` satisfaisant `io.Writer` ;
- un lecteur `UpperReader` satisfaisant `io.Reader` (en respectant strictement le traitement de `p[:n]` avant `err`) ;
- un type `ByPriority` satisfaisant `sort.Interface`.

Extrait représentatif de `UpperReader` et `CountingWriter` :

```go
package stdinterfaces

import (
	"bytes"
	"io"
)

// UpperReader encapsule un io.Reader et convertit les octets ASCII minuscules en majuscules.
type UpperReader struct {
	src io.Reader
}

func NewUpperReader(src io.Reader) *UpperReader {
	return &UpperReader{src: src}
}

func (u *UpperReader) Read(p []byte) (int, error) {
	n, err := u.src.Read(p)
	// Respect du contrat io.Reader : traiter p[:n] AVANT de vérifier err
	// (un Reader peut retourner n > 0 et err == io.EOF simultanément).
	for i := range n {
		if p[i] >= 'a' && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err
}

// CountingWriter compte le nombre total d'octets écrits vers un io.Writer cible.
type CountingWriter struct {
	dst   io.Writer
	total int64
}

func NewCountingWriter(dst io.Writer) *CountingWriter {
	return &CountingWriter{dst: dst}
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	// Respect du contrat io.Writer : ne jamais modifier p.
	n, err := c.dst.Write(p)
	c.total += int64(n)
	return n, err
}

func (c *CountingWriter) BytesWritten() int64 {
	return c.total
}

// Vérifications à la compilation
var (
	_ io.Reader = (*UpperReader)(nil)
	_ io.Writer = (*CountingWriter)(nil)
	_           = bytes.Buffer{}
)
```

Pour exécuter les tests de l'exercice :

```bash
cd exercises
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

### Piège 1 : récursion infinie dans `String()`

Appeler `fmt.Sprintf("%v", v)` ou `fmt.Sprintf("%s", v)` à l'intérieur de `func (v MyType) String() string` rappelle `String()` indéfiniment jusqu'au débordement de pile (*stack overflow*).

```go
type ID int

func (id ID) String() string {
    // BUG : récursion infinie car %v appelle id.String()
    // return fmt.Sprintf("ID-%v", id)

    // CORRECT : convertir vers le type sous-jacent ou utiliser strconv
    return fmt.Sprintf("ID-%d", int(id))
}
```

### Piège 2 : ignorer les `n` octets lorsque `err == io.EOF` dans `Read`

```go
// BUG : si Read retourne (12, io.EOF), les 12 derniers octets sont perdus !
n, err := r.Read(buf)
if err != nil {
    return err
}
process(buf[:n])

// CORRECT : traiter les données reçues avant de tester err
n, err := r.Read(buf)
if n > 0 {
    process(buf[:n])
}
if err == io.EOF {
    break
}
if err != nil {
    return err
}
```

### Piège 3 : modifier la slice `p` dans `Write(p []byte)`

Si votre `io.Writer` modifie `p` en place (par exemple pour chiffrer ou normaliser les octets), il corrompt le tampon de l'appelant qui peut réutiliser `p` ensuite. Si vous devez transformer les octets avant écriture, travaillez sur une copie ou un tampon interne.

---

## 5. Vérification

1. Pourquoi un appelant de `io.Reader.Read(p)` doit-il toujours traiter `p[:n]` avant de vérifier si `err == io.EOF` ?
2. Quelles sont les deux obligations strictes qu'une implémentation de `io.Writer.Write(p)` doit respecter vis-à-vis de `n` et de `p` ?
3. **Mini-exercice** : exécutez les tests de [`exercises/`](./exercises/), puis ajoutez un test vérifiant que `UpperReader` fonctionne correctement avec un `io.Reader` qui retourne `n > 0` et `io.EOF` lors du même appel (et vérifiez ce qui se passe si l'on inverse l'ordre de la vérification de `err`).

---

## 6. À retenir

- Implémenter les interfaces de la bibliothèque standard rend vos types immédiatement compatibles avec tout l'écosystème Go.
- `fmt.Stringer` (`String() string`) contrôle le formatage dans `fmt` — attention à ne pas rappeler `%v`/`%s` sur le récepteur lui-même.
- `io.Reader` peut retourner `n > 0` et `io.EOF` ensemble : traitez toujours `p[:n]` avant `err`.
- `io.Writer` ne doit jamais muter `p` et doit retourner une erreur non-`nil` si `n < len(p)`.
- `sort.Interface` (`Len`, `Less`, `Swap`) reste standard pour les tris polymorphes et `container/heap`, tandis que `slices.SortFunc` (Go 1.21+) est préférable pour les tris ponctuels de slices.

---

### Références fiables

- Documentation officielle `io.Reader` et `io.Writer` — `pkg.go.dev/io`
- Documentation officielle `fmt.Stringer` — `pkg.go.dev/fmt#Stringer`
- Documentation officielle `sort.Interface` — `pkg.go.dev/sort#Interface`
- Documentation officielle `slices.SortFunc` — `pkg.go.dev/slices#SortFunc`
- Alan A. A. Donovan & Brian W. Kernighan, *The Go Programming Language*, chapitre 7 (*Interfaces*).

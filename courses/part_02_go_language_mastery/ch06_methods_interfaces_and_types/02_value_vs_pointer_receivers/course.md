# 6.2. *Value receiver* vs *pointer receiver* : règles de choix et ensembles de méthodes (*method sets*)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'on déclare une méthode sur un type `T`, il faut choisir entre un récepteur par valeur `func (t T) M()` et un récepteur par pointeur `func (t *T) M()`. Ce choix n'est pas uniquement une question de performance ou de mutation : il détermine directement **quelles interfaces le type `T` et le type `*T` satisfont**.

Pour raisonner sans erreur, il faut distinguer deux mécanismes différents du compilateur Go :
1. L'**ensemble de méthodes (*method set*)** d'un type, qui régit strictement la satisfaction d'interfaces.
2. Le **déréférencement / adressage automatique**, qui est une commodité syntaxique lors d'un appel direct `x.M()` sur une variable adressable.

---

## 2. Explication structurée

### 2.1. Ensemble de méthodes (*method set*) selon la spécification Go

La spécification du langage définit précisément l'ensemble des méthodes associées à tout type défini `T` (qui n'est ni un pointeur ni une interface) :

| Type | Méthodes appartenant à son *method set* |
| :--- | :--- |
| **`T`** (type valeur) | Uniquement les méthodes déclarées avec un récepteur **`T`** |
| **`*T`** (type pointeur) | Toutes les méthodes déclarées avec un récepteur **`*T`** **et** toutes celles déclarées avec un récepteur **`T`** |

**Conséquence directe pour les interfaces** :
Si une interface `I` exige une méthode `M()` et que `M()` est déclarée avec un récepteur pointeur `func (t *T) M()` :
- `*T` satisfait `I` ;
- `T` **ne satisfait pas** `I`.

Pourquoi cette asymétrie existe-t-elle ?
Parce qu'une valeur concrète stockée dans une interface n'est **pas adressable** en Go. Si le compilateur autorisait `var i I = T{}` et appelait une méthode à récepteur pointeur `M()`, toute modification effectuée par `M()` porterait sur une copie temporaire immédiatement détruite, ce qui serait un bug silencieux. Go interdit donc cette situation dès la compilation.

### 2.2. Appels directs : adressage et déréférencement automatiques

Sur une variable **adressable** `v` de type `T`, le compilateur réécrit automatiquement un appel à une méthode pointeur `v.Set(1)` en `(&v).Set(1)`.
Inversement, sur un pointeur `p` de type `*T`, le compilateur réécrit automatiquement un appel à une méthode valeur `p.Get()` en `(*p).Get()`.

Attention : l'adressage automatique ne fonctionne **que si l'expression est adressable** :

| Expression | Adressable ? | Appel d'une méthode `(*T).Mutate()` autorisé ? |
| :--- | :--- | :--- |
| `v := T{}` puis `v.Mutate()` | Oui | Oui (réécrit en `(&v).Mutate()`) |
| `s := []T{{}}` puis `s[0].Mutate()` | Oui | Oui (un élément de slice est adressable) |
| `T{}.Mutate()` | Non | **Erreur de compilation** |
| `getT().Mutate()` (retour de fonction) | Non | **Erreur de compilation** |
| `m["k"].Mutate()` (élément de `map[string]T`) | Non | **Erreur de compilation** (les entrées de map peuvent être déplacées en mémoire lors d'un agrandissement) |

### 2.3. Règles d'ingénierie pour choisir entre valeur et pointeur

Les recommandations officielles (*Effective Go*, *Go Code Review Comments*) et l'expérience terrain se résument en cinq critères ordonnés :

1. **Mutation obligatoire → Pointeur (`*T`)**
   Si la méthode doit modifier un champ du récepteur, le récepteur pointeur est indispensable. Un récepteur valeur ne modifierait qu'une copie locale.
2. **Synchronisation ou champ non copiable → Pointeur (`*T`)**
   Si la struct contient un `sync.Mutex`, `sync.RWMutex`, `sync.WaitGroup`, `sync.Once` ou un type `sync/atomic`, le récepteur **doit** être un pointeur. Copier un `sync.Mutex` copie son état interne et casse la synchronisation (détecté par `go vet`).
3. **Taille mémoire de la struct → Pointeur (`*T`) si volumineuse**
   Passer par valeur copie tous les octets de la struct sur la pile à chaque appel. Pour une struct contenant de nombreux champs ou un grand tableau fixe (`[1024]byte`), le pointeur évite la copie (un pointeur ne coûte que 8 octets sur architecture 64 bits).
4. **Petites valeurs immuables ou types de référence → Valeur (`T`)**
   - Types de base (`int`, `string`, `float64`), petites structs immuables (ex. `time.Time`, `image.Point`).
   - Types qui sont déjà des en-têtes contenant un pointeur interne : **maps**, **channels**, **fonctions** (`func`). Passer une map par pointeur (`*map[K]V`) est presque toujours inutile, sauf si la méthode doit réassigner la variable map elle-même (par exemple remplacer une map `nil`).
   - **Slices** : valeur si la méthode ne modifie pas la longueur/capacité de l'en-tête ; pointeur (`*[]T`) si la méthode fait `append` ou reslice le récepteur (ex. `Push`/`Pop` sur une pile).
5. **Cohérence sur un même type**
   Si certaines méthodes d'un type doivent utiliser un récepteur pointeur, utilisez par défaut un récepteur pointeur pour **toutes** les méthodes de ce type afin que l'ensemble de méthodes reste prévisible et que les appelants manipulent systématiquement `*T`.

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) (`account.go` et `account_test.go`).

Extrait illustrant la différence entre *method set* de `T` et `*T`, la copie sur récepteur valeur, et le cas des maps :

```go
package methodsets

import "sync"

type BalanceReader interface {
	Balance() int64
}

type Depositor interface {
	Deposit(amount int64)
}

// Account contient un sync.Mutex : il ne doit jamais être copié.
// Toutes ses méthodes utilisent donc un récepteur pointeur (*Account).
type Account struct {
	mu      sync.Mutex
	balance int64
}

func (a *Account) Deposit(amount int64) {
	if amount <= 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Point est une petite valeur immuable : récepteur valeur idiomatique.
type Point struct {
	X, Y int
}

// Translate retourne un nouveau Point sans muter le récepteur.
func (p Point) Translate(dx, dy int) Point {
	return Point{X: p.X + dx, Y: p.Y + dy}
}

// Vérifications à la compilation :
// *Account satisfait Depositor et BalanceReader.
var (
	_ Depositor     = (*Account)(nil)
	_ BalanceReader = (*Account)(nil)
)
// var _ Depositor = Account{} // Erreur de compilation : Account ne satisfait pas Depositor
```

Pour exécuter les tests de l'exercice :

```bash
cd exercises
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

### Piège 1 : mélanger récepteurs valeur et pointeur sur un type avec `sync.Mutex`

Si `Account` possède `func (a Account) Balance() int64` (valeur) et `func (a *Account) Deposit(n int64)` (pointeur), appeler `acc.Balance()` copie la struct entière — **y compris le `sync.Mutex`** — ce qui provoque un avertissement `go vet` (`passes lock by value`) et des data races en concurrence.

### Piège 2 : modifier un récepteur valeur en pensant muter l'original

```go
type Stats struct{ Count int }
func (s Stats) Inc() { s.Count++ } // BUG : incrémente la copie locale

st := Stats{}
st.Inc()
// st.Count vaut toujours 0 !
```

### Piège 3 : modifier une slice via un récepteur valeur avec `append`

Une slice est un en-tête de 3 mots `(ptr, len, cap)`. Si `func (s Stack) Push(v int)` fait `s = append(s, v)`, le nouvel en-tête (nouvelle longueur, voire nouveau tableau sous-jacent) n'est mis à jour que dans la copie locale `s`. L'appelant ne verra pas l'élément ajouté. Il faut un récepteur pointeur : `func (s *Stack) Push(v int) { *s = append(*s, v) }`.

### Compromis mémoire : pointeur et *escape analysis*

Un récepteur pointeur évite la copie de la struct, mais si le compilateur ne peut pas prouver que le pointeur reste dans la pile courante (notamment lors d'un passage à travers une interface), la valeur s'échappe sur le tas (*heap*), ce qui augmente la pression sur le garbage collector. Pour de très petites structs (2 à 3 entiers/flottants, comme `Point` ou `time.Time`), le récepteur valeur évite souvent une allocation tas tout en restant très rapide à copier. Mesurez avec `go build -gcflags='-m'` et les benchmarks avant d'optimiser.

---

## 5. Vérification

1. Un type `Buffer` a une méthode `func (b *Buffer) Write(p []byte) (int, error)`. Pourquoi `var b Buffer; b.Write(data)` compile-t-il alors que `var w io.Writer = b` échoue à la compilation ?
2. Pourquoi `m := map[string]Account{}; m["a"].Deposit(10)` ne compile-t-il pas, alors que `s := []Account{{}}; s[0].Deposit(10)` compile ?
3. **Mini-exercice** : complétez et exécutez les tests dans [`exercises/`](./exercises/), puis essayez d'ajouter un test qui crée `var _ Depositor = Account{}` pour observer le message d'erreur exact du compilateur Go.

---

## 6. À retenir

- Le *method set* de `T` ne contient que les méthodes à récepteur `T` ; celui de `*T` contient les méthodes à récepteur `T` et `*T`.
- La satisfaction d'interface dépend strictement du *method set* ; l'adressage automatique ne s'applique qu'aux appels directs sur des expressions adressables.
- Utilisez un récepteur pointeur si la méthode mute l'état, si la struct contient un verrou (`sync.Mutex`), si elle est volumineuse, ou par cohérence avec d'autres méthodes pointeurs du même type.
- Utilisez un récepteur valeur pour les petites structs immuables, les types primitifs définis, les maps, les channels et les fonctions.

---

### Références fiables

- *The Go Programming Language Specification — Method sets* — `go.dev/ref/spec#Method_sets`
- *The Go Programming Language Specification — Calls* — `go.dev/ref/spec#Calls`
- *Effective Go — Pointers vs. Values* — `go.dev/doc/effective_go#pointers_vs_values`
- *Go Code Review Comments — Receiver Type* — `go.dev/wiki/CodeReviewComments#receiver-type`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, erreur #42 (*Not knowing which type of receiver to use*).

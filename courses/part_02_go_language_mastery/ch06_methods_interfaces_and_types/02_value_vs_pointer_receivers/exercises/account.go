package methodsets

import "sync"

// BalanceReader expose uniquement la lecture du solde.
type BalanceReader interface {
	Balance() int64
}

// Depositor expose uniquement le dépôt.
type Depositor interface {
	Deposit(amount int64)
}

// Account contient un sync.Mutex : il ne doit jamais être copié.
// Toutes ses méthodes utilisent un récepteur pointeur (*Account).
type Account struct {
	mu      sync.Mutex
	balance int64
}

// Deposit ajoute amount au solde s'il est strictement positif.
func (a *Account) Deposit(amount int64) {
	if amount <= 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

// Balance retourne le solde courant de manière sûre en concurrence.
func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Point est une petite struct immuable : récepteur valeur idiomatique.
type Point struct {
	X, Y int
}

// Translate retourne un nouveau Point sans modifier le récepteur.
func (p Point) Translate(dx, dy int) Point {
	return Point{X: p.X + dx, Y: p.Y + dy}
}

// Stack est un type défini sur une slice d'entiers.
// Push et Pop modifient l'en-tête de la slice (len/cap) : récepteur pointeur requis.
type Stack []int

func (s *Stack) Push(v int) {
	*s = append(*s, v)
}

func (s *Stack) Pop() (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}
	last := (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return last, true
}

// Vérifications statiques des ensembles de méthodes (method sets).
var (
	_ Depositor     = (*Account)(nil)
	_ BalanceReader = (*Account)(nil)
)

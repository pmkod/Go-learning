package closures

import "strings"

// NewCounter retourne une closure qui incrémente et renvoie un entier
// à partir de start à chaque appel. Chaque appel à NewCounter possède
// son propre état isolé sur le tas.
func NewCounter(start int) func() int {
	n := start
	return func() int {
		n++
		return n
	}
}

// FilterInt retourne une nouvelle slice contenant uniquement les éléments
// pour lesquels keep retourne true. Si keep est nil, retourne une copie de nums.
func FilterInt(nums []int, keep func(int) bool) []int {
	if keep == nil {
		cp := make([]int, len(nums))
		copy(cp, nums)
		return cp
	}
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		if keep(n) {
			out = append(out, n)
		}
	}
	return out
}

// Transformer est un type de fonction transformant une chaîne en une autre.
type Transformer func(string) string

// Compose chaîne plusieurs Transformer dans l'ordre fourni (de gauche à droite).
func Compose(fns ...Transformer) Transformer {
	return func(s string) string {
		res := s
		for _, fn := range fns {
			if fn != nil {
				res = fn(res)
			}
		}
		return res
	}
}

// Prefix retourne un Transformer ajoutant un préfixe fixe à toute chaîne.
func Prefix(p string) Transformer {
	return func(s string) string {
		return p + s
	}
}

// TrimAndLower supprime les espaces aux extrémités et convertit en minuscules.
func TrimAndLower(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ClientConfig illustre le motif Functional Options basé sur des closures.
type ClientConfig struct {
	BaseURL        string
	TimeoutSeconds int
	MaxRetries     int
}

// Option configure un ClientConfig.
type Option func(*ClientConfig)

// WithTimeout définit le délai d'expiration en secondes s'il est positif.
func WithTimeout(seconds int) Option {
	return func(c *ClientConfig) {
		if seconds > 0 {
			c.TimeoutSeconds = seconds
		}
	}
}

// WithMaxRetries définit le nombre maximal de tentatives s'il est >= 0.
func WithMaxRetries(n int) Option {
	return func(c *ClientConfig) {
		if n >= 0 {
			c.MaxRetries = n
		}
	}
}

// NewClientConfig construit une configuration avec des valeurs par défaut sûres,
// puis applique chaque option non-nil dans l'ordre.
func NewClientConfig(baseURL string, opts ...Option) ClientConfig {
	cfg := ClientConfig{
		BaseURL:        baseURL,
		TimeoutSeconds: 30,
		MaxRetries:     3,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

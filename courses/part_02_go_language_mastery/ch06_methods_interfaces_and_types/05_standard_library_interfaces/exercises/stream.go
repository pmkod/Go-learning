package stdinterfaces

import (
	"fmt"
	"io"
	"sort"
)

// ByteSize illustre fmt.Stringer avec un récepteur valeur (T et *T satisfont fmt.Stringer).
type ByteSize uint64

const (
	KiB ByteSize = 1 << 10
	MiB ByteSize = 1 << 20
)

func (b ByteSize) String() string {
	switch {
	case b >= MiB:
		return fmt.Sprintf("%.2f MiB", float64(b)/float64(MiB))
	case b >= KiB:
		return fmt.Sprintf("%.2f KiB", float64(b)/float64(KiB))
	default:
		// Conversion vers uint64 pour éviter toute récursion infinie sur String().
		return fmt.Sprintf("%d B", uint64(b))
	}
}

// UpperReader encapsule un io.Reader et convertit les lettres ASCII minuscules en majuscules.
type UpperReader struct {
	src io.Reader
}

func NewUpperReader(src io.Reader) *UpperReader {
	return &UpperReader{src: src}
}

func (u *UpperReader) Read(p []byte) (int, error) {
	n, err := u.src.Read(p)
	// Contrat io.Reader : toujours traiter les n octets lus avant de retourner err,
	// car src.Read peut retourner n > 0 et err == io.EOF dans le même appel.
	for i := range n {
		if p[i] >= 'a' && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err
}

// CountingWriter encapsule un io.Writer et comptabilise le nombre total d'octets écrits.
type CountingWriter struct {
	dst   io.Writer
	total int64
}

func NewCountingWriter(dst io.Writer) *CountingWriter {
	return &CountingWriter{dst: dst}
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	// Contrat io.Writer : ne jamais modifier le contenu de p.
	n, err := c.dst.Write(p)
	c.total += int64(n)
	return n, err
}

func (c *CountingWriter) BytesWritten() int64 {
	return c.total
}

// Task et ByPriority illustrent sort.Interface.
type Task struct {
	Title    string
	Priority int // plus petit = plus prioritaire
}

type ByPriority []Task

func (b ByPriority) Len() int { return len(b) }
func (b ByPriority) Less(i, j int) bool {
	if b[i].Priority != b[j].Priority {
		return b[i].Priority < b[j].Priority
	}
	return b[i].Title < b[j].Title
}
func (b ByPriority) Swap(i, j int) { b[i], b[j] = b[j], b[i] }

// Vérifications statiques de satisfaction d'interfaces standard.
var (
	_ fmt.Stringer   = ByteSize(0)
	_ fmt.Stringer   = (*ByteSize)(nil)
	_ io.Reader      = (*UpperReader)(nil)
	_ io.Writer      = (*CountingWriter)(nil)
	_ sort.Interface = ByPriority(nil)
)

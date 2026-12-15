package stdinterfaces

import (
	"bytes"
	"io"
	"sort"
	"strings"
	"testing"
)

func TestByteSizeStringer(t *testing.T) {
	tests := []struct {
		name string
		size ByteSize
		want string
	}{
		{name: "octets", size: 512, want: "512 B"},
		{name: "kib", size: 2 * KiB, want: "2.00 KiB"},
		{name: "mib", size: 3 * MiB, want: "3.00 MiB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.size.String(); got != tc.want {
				t.Fatalf("String() = %q, attendu %q", got, tc.want)
			}
		})
	}
}

// eofWithDataReader retourne les données ET io.EOF dans le même appel Read,
// conformément au contrat de io.Reader.
type eofWithDataReader struct {
	data []byte
	done bool
}

func (r *eofWithDataReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.done = true
	return n, io.EOF
}

func TestUpperReaderAndCountingWriter(t *testing.T) {
	src := NewUpperReader(strings.NewReader("go 1.25 interfaces"))
	var out bytes.Buffer
	cw := NewCountingWriter(&out)

	written, err := io.Copy(cw, src)
	if err != nil {
		t.Fatalf("io.Copy a échoué : %v", err)
	}
	const want = "GO 1.25 INTERFACES"
	if out.String() != want {
		t.Fatalf("sortie = %q, attendu %q", out.String(), want)
	}
	if written != int64(len(want)) || cw.BytesWritten() != int64(len(want)) {
		t.Fatalf("octets écrits = (%d, %d), attendu %d", written, cw.BytesWritten(), len(want))
	}
}

func TestUpperReaderHandlesDataWithEOF(t *testing.T) {
	src := NewUpperReader(&eofWithDataReader{data: []byte("abc")})
	got, err := io.ReadAll(src)
	if err != nil {
		t.Fatalf("io.ReadAll a échoué : %v", err)
	}
	if string(got) != "ABC" {
		t.Fatalf("got = %q, attendu %q", string(got), "ABC")
	}
}

func TestByPrioritySortInterface(t *testing.T) {
	tasks := []Task{
		{Title: "doc", Priority: 2},
		{Title: "hotfix", Priority: 1},
		{Title: "audit", Priority: 2},
	}

	sort.Sort(ByPriority(tasks))

	want := []string{"hotfix", "audit", "doc"}
	for i, w := range want {
		if tasks[i].Title != w {
			t.Fatalf("tasks[%d].Title = %q, attendu %q (ordre complet: %+v)", i, tasks[i].Title, w, tasks)
		}
	}
}

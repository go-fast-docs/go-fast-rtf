package gofastrtf

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// failingAt reads data up to failAt and fails there with err.
type failingAt struct {
	data   string
	failAt int64
	err    error
}

func (f *failingAt) ReadAt(p []byte, off int64) (int, error) {
	if off >= f.failAt {
		return 0, f.err
	}
	n := copy(p, f.data[off:f.failAt])
	if n < len(p) {
		return n, f.err
	}
	return n, nil
}

// TestReadError checks that a read that fails is an error wherever in
// the file it fails, wrapped as a failure at the first byte is, with
// ErrMalformed: what was read before it is not given as the document. It
// was given, with input.repaired alone, as if the file ended there. A
// document that encapsulates HTML is read twice, and fails the same.
func TestReadError(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{\rtf1\ansi `)
	for i := range 3000 {
		fmt.Fprintf(&sb, "{\\b line %d}\\par\n", i)
	}
	sb.WriteString("}")
	plain := sb.String()
	html := `{\rtf1\ansi\fromhtml1 {\*\htmltag19 <html>}` + strings.Repeat(`{\*\htmltag64 <p>}\htmlrtf {\htmlrtf0 text\htmlrtf\par}\htmlrtf0 `, 3000) + `}`
	disk := errors.New("disk error")
	for _, c := range []struct {
		name, src string
	}{{"plain", plain}, {"encapsulated HTML", html}} {
		size := int64(len(c.src))
		for _, at := range []int64{0, 1, 100, size / 2, size - 1} {
			doc, err := Extract(context.Background(), &failingAt{c.src, at, disk}, size, nil)
			if doc != nil || !errors.Is(err, gofastcore.ErrMalformed) || !strings.Contains(fmt.Sprint(err), "disk error") {
				t.Errorf("%s, a read failing at byte %d of %d: document %v, error %v; want no document and the read's error wrapping ErrMalformed", c.name, at, size, doc != nil, err)
			}
		}
		// The same bytes, the file ending there: read as far as it goes.
		half := c.src[:size/2]
		doc, err := Extract(context.Background(), strings.NewReader(half), int64(len(half)), nil)
		if err != nil {
			t.Fatalf("%s, cut short: %v", c.name, err)
		}
		if w, ok := warningOf(doc.Warnings, gofastcore.WarnInputRepaired); !ok || !strings.HasPrefix(w, "the file ends inside ") {
			t.Errorf("%s, cut short: %q", c.name, w)
		}
	}
}

// TestUnterminatedMessage checks the number of the groups a file ends
// inside, in the singular and in the plural.
func TestUnterminatedMessage(t *testing.T) {
	for src, want := range map[string]string{
		`{\rtf1\ansi \pard Cut short`:           "the file ends inside 1 group; it was read as far as it goes",
		`{\rtf1\ansi \pard Cut short {\b here`:  "the file ends inside 2 groups; it was read as far as it goes",
		`{\rtf1\ansi \pard Cut {\b short {\i h`: "the file ends inside 3 groups; it was read as far as it goes",
	} {
		doc := extract(t, src, nil)
		if w, _ := warningOf(doc.Warnings, gofastcore.WarnInputRepaired); w != want {
			t.Errorf("%s: %q, want %q", src, w, want)
		}
	}
}

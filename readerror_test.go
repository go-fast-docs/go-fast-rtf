// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core"
)

// failsAt reads r until offset at, and fails there and after: with err,
// or, where ctx is given, with the error of ctx, once stop has been
// called and ctx is done.
type failsAt struct {
	r    io.ReaderAt
	at   int64
	err  error
	ctx  context.Context
	stop func()
}

var errDisk = errors.New("the disk is gone")

func (f failsAt) ReadAt(p []byte, off int64) (int, error) {
	if off+int64(len(p)) <= f.at {
		return f.r.ReadAt(p, off)
	}
	n := 0
	if off < f.at {
		n, _ = f.r.ReadAt(p[:f.at-off], off)
	}
	if f.ctx != nil {
		f.stop()
		<-f.ctx.Done()
		return n, f.ctx.Err()
	}
	return n, f.err
}

// checkReadError checks what Extract returns where reading src, said to
// be of the given size, fails at offset at: no document, and an error in
// which errors.Is finds gofastcore.ErrMalformed and the reader's own, and
// whose message begins with prefix and has the reader's. Where the read
// fails because the context is done, the error is the context's, and not
// ErrMalformed.
func checkReadError(t *testing.T, name, src string, at, size int64, prefix string) {
	t.Helper()
	for _, cause := range []error{errDisk, io.ErrUnexpectedEOF} {
		doc, err := Extract(t.Context(), failsAt{r: strings.NewReader(src), at: at, err: cause}, size, nil)
		if doc != nil || !errors.Is(err, gofastcore.ErrMalformed) || !errors.Is(err, cause) ||
			!strings.HasPrefix(err.Error(), prefix) || !strings.Contains(err.Error(), cause.Error()) {
			t.Errorf("%s, a read that fails at %d of %d with %q: document %v, error %v", name, at, size, cause, doc != nil, err)
		}
	}
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		ctx, stop := context.WithCancel(t.Context())
		f := failsAt{r: strings.NewReader(src), at: at, ctx: ctx, stop: stop}
		if cause == context.DeadlineExceeded {
			f.ctx, stop = context.WithTimeout(t.Context(), time.Millisecond)
			f.stop = func() {}
		}
		doc, err := Extract(f.ctx, f, size, nil)
		stop()
		if doc != nil || !errors.Is(err, cause) || errors.Is(err, gofastcore.ErrMalformed) {
			t.Errorf("%s, a read that fails at %d of %d, the context done: document %v, error %v; want %v", name, at, size, doc != nil, err, cause)
		}
	}
}

// checkFileReadError checks the same of a file that opens and cannot be
// read: a directory.
func checkFileReadError(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if info, err := os.Stat(dir); err != nil || info.Size() < 512 || runtime.GOOS == "windows" {
		t.Log("a directory has no size to read here")
		return
	}
	doc, err := ExtractFile(t.Context(), dir, nil)
	var cause *fs.PathError
	if doc != nil || !errors.Is(err, gofastcore.ErrMalformed) || !errors.As(err, &cause) {
		t.Errorf("a directory: document %v, error %v", doc != nil, err)
	}
}

// TestReadError checks that a read that fails is an error wherever in
// the file it fails, gofastcore.ErrMalformed and the reader's error as a
// failure at the first byte is: what was read before it is not given as
// the document. It was given, with input.repaired alone, as if the file
// ended there. A document that encapsulates HTML is read twice, and fails
// the same.
func TestReadError(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{\rtf1\ansi `)
	for i := range 3000 {
		fmt.Fprintf(&sb, "{\\b line %d}\\par\n", i)
	}
	sb.WriteString("}")
	plain := sb.String()
	html := `{\rtf1\ansi\fromhtml1 {\*\htmltag19 <html>}` + strings.Repeat(`{\*\htmltag64 <p>}\htmlrtf {\htmlrtf0 text\htmlrtf\par}\htmlrtf0 `, 3000) + `}`
	for _, c := range []struct {
		name, src string
	}{{"plain", plain}, {"encapsulated HTML", html}} {
		size := int64(len(c.src))
		for _, at := range []int64{0, 1, 100, size / 2, size - 1} {
			checkReadError(t, c.name, c.src, at, size, "gofastrtf: ")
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
	checkFileReadError(t)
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

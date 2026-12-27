// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package htmlrtf

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

// failAfter gives the first n bytes of s, then fails with err.
type failAfter struct {
	s   string
	n   int
	err error
}

func (f *failAfter) Read(p []byte) (int, error) {
	if f.n <= 0 {
		return 0, f.err
	}
	n := copy(p, f.s[:min(f.n, len(f.s))])
	f.s, f.n = f.s[n:], f.n-n
	return n, nil
}

// TestReadError checks that a read that fails after the first byte is
// returned, as one that fails at the first byte is; the end of the input
// is not an error.
func TestReadError(t *testing.T) {
	src := `{\rtf1\fromhtml1 ` + strings.Repeat(`{\*\htmltag0 <b>}`, 50) + `}`
	disk := errors.New("disk error")
	for _, n := range []int{0, 1, len(src) / 2, len(src) - 1} {
		if _, err := Extract(context.Background(), &failAfter{src, n, disk}, nil, 1<<20, 10); !errors.Is(err, disk) {
			t.Errorf("a read failing after %d bytes: error %v", n, err)
		}
	}
	if res, err := Extract(context.Background(), &failAfter{src, len(src) / 2, io.EOF}, nil, 1<<20, 10); err != nil || !res.Found {
		t.Errorf("input ending early: %+v, %v", res.Found, err)
	}
}

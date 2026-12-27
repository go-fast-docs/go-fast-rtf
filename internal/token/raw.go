// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package token

import (
	"context"
	"io"
	"unicode/utf8"
)

// Raw answers, for the readers of one document, whether the bytes above
// 0x7F that its text holds as they are, not as \'hh, are UTF-8. RTF has
// such bytes in the code page of the text, but there are programs that
// write UTF-8 there, whatever code page the document names, if any.
type Raw struct {
	// Open gives the document from its first byte.
	Open func() io.Reader
	// Used is set by a reader for which the answer was yes.
	Used bool
	done bool
	utf8 bool
	err  error
}

// UTF8 says whether text in code page cp that is not escaped is UTF-8
// all the same: whether every such byte in the whole document is part of
// a character of UTF-8. Text in a double-byte code page is not looked at,
// as its pairs can be UTF-8 by chance. The document is read for it once,
// at the first call; the readers call it at the first such byte, so that
// a document without one is not read again. A read that fails is kept for
// Err, and the answer is no.
func (r *Raw) UTF8(ctx context.Context, cp int) bool {
	switch cp {
	case 932, 936, 949, 950, 1361, 65001:
		return false
	}
	if r == nil {
		return false
	}
	if !r.done {
		r.done = true
		r.utf8, r.err = rawUTF8(ctx, r.Open())
	}
	return r.utf8
}

// Err is the error of the read UTF8 made, if it failed.
func (r *Raw) Err() error {
	if r == nil {
		return nil
	}
	return r.err
}

// rawUTF8 reads the document up to its last closing brace. A character
// may go on in the next token of text, after a line end of the source or
// where a long run is cut; one that the end of the file cuts is no reason
// against UTF-8.
func rawUTF8(ctx context.Context, src io.Reader) (bool, error) {
	lex := New(src)
	defer lex.Release()
	var t Token
	var part []byte // the first bytes of a character, from the token before
	seen := false
	for n, depth := 1, 0; ; n++ {
		if n&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		lex.Next(&t)
		if t.Kind == EOF {
			return seen && lex.Err() == nil, lex.Err()
		}
		if t.Kind != Text {
			if len(part) > 0 {
				return false, nil
			}
			switch t.Kind {
			case Open:
				depth++
			case Close:
				if depth--; depth <= 0 {
					return seen, nil
				}
			}
			continue
		}
		data := t.Data
		if len(part) > 0 {
			data = append(part, data...)
			part = nil
		}
		if utf8.Valid(data) {
			seen = seen || !ascii(data)
			continue
		}
		// All but a character begun at the end has to be UTF-8.
		i := len(data) - 1
		for i > 0 && len(data)-i < utf8.UTFMax && !utf8.RuneStart(data[i]) {
			i--
		}
		if utf8.FullRune(data[i:]) || !utf8.Valid(data[:i]) {
			return false, nil
		}
		seen = seen || !ascii(data[:i])
		part = append([]byte(nil), data[i:]...)
	}
}

func ascii(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// SkipRest drops the rest of a character of UTF-8 whose first bytes were
// skipped at the end of skipped, from the text after it: \ucN counts the
// bytes that stand for a \uN, and a program that writes UTF-8 may count
// characters.
func SkipRest(skipped, text []byte) []byte {
	if len(skipped) == 0 || skipped[len(skipped)-1] < utf8.RuneSelf {
		return text
	}
	for len(text) > 0 && !utf8.RuneStart(text[0]) {
		text = text[1:]
	}
	return text
}

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// look is an EMF drawing that draws the word "label": the picture that
// stands for an embedded document.
const look = "AQAAAGQAAAAAAAAAAAAAAGMAAABPAAAAAAAAAAAAAADsCQAA8AcAACBFTUYAAAEA0AAAAAMAAAAQAAAAAAAAAAAAAAAAAAAA6AMAAOgDAAD+AAAA/gAAAAAAAAAAAAAAAAAAAFQAAABYAAAAAAAAAAAAAABkAAAAUAAAAAEAAAAAAIA/AACAPwIAAAAAAAAABQAAAEwAAAAAAAAAAAAAAAAAAAD//////////wAAAABsAGEAYgBlAGwAAAAOAAAAFAAAAAAAAAAAAAAAFAAAAA=="

// TestPreviewText: the text drawn in the picture of an embedded document is
// not given where the document is read and written, and is given where
// -children=false leaves the document out.
func TestPreviewText(t *testing.T) {
	picture, err := base64.StdEncoding.DecodeString(look)
	if err != nil {
		t.Fatal(err)
	}
	inner, class := `{\rtf1\ansi\pard inside\par}`, "Package\x00"
	u32 := func(b []byte, v int) []byte { return binary.LittleEndian.AppendUint32(b, uint32(v)) }
	packed := append([]byte{2, 0}, "inner.rtf\x00C:\\inner.rtf\x00\x00\x00\x03\x00"...)
	packed = append(u32(packed, 12), "C:\\inner.rtf"...)
	packed = append(u32(packed, len(inner)), inner...)
	object := append(u32(u32(u32(nil, 0x0501), 2), len(class)), class...)
	object = append(u32(u32(u32(object, 0), 0), len(packed)), packed...)
	outer := []byte(`{\rtf1\ansi\pard Outer {\object\objemb{\*\objclass Package}{\*\objdata ` + hex.EncodeToString(object) +
		`}{\result {\pict\emfblip ` + hex.EncodeToString(picture) + `}}}\par}`)

	path := filepath.Join(t.TempDir(), "outer.rtf")
	if err := os.WriteFile(path, outer, 0o600); err != nil {
		t.Fatal(err)
	}
	for args, labels := range map[string]int{"-format=json": 0, "-format=text": 0, "-format=text -children=separate": 0, "-format=text -children=false": 1, "-format=json -children=false": 0} {
		var out, errs bytes.Buffer
		if status := run(context.Background(), append(strings.Fields("-quiet "+args), path), &out, &errs); status != 0 {
			t.Fatalf("%s: status %d: %s", args, status, errs.String())
		}
		if n := strings.Count(out.String(), "label"); n != labels {
			t.Errorf("%s: the text of the picture is there %d times, want %d:\n%s", args, n, labels, out.String())
		}
		if inner := strings.Contains(out.String(), "inside"); inner != (args != "-format=text -children=false") {
			t.Errorf("%s: the text of the embedded document: %v", args, inner)
		}
	}
}

// TestReads: what the command says of an embedded file beforehand
// (Options.ChildReads) is whether it reads it.
func TestReads(t *testing.T) {
	for _, c := range []struct {
		name, mime string
		data       []byte
		want       bool
	}{
		{"a document", "", []byte(`{\rtf1 a}`), true},
		{"one after a byte order mark and spaces", "", []byte("\xEF\xBB\xBF \r\n{\\rtf1 a}"), true},
		{"a workbook named as one", "application/rtf", []byte("PK\x03\x04"), false},
		{"nothing", "", nil, false},
	} {
		if got := reads(c.name, c.mime, bytes.NewReader(c.data), int64(len(c.data))); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if reads("a.rtf", "application/rtf", nil, 0) {
		t.Error("without the bytes it cannot be told")
	}
}

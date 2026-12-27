// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"io"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestRawUTF8: text that is not escaped is read as UTF-8 where all of it
// in the file is UTF-8, whatever code page the file names, with
// text.encoding_detected; escapes stay in the code page. Where a byte of
// it is not UTF-8, or the code page is a double-byte one, nothing changes.
func TestRawUTF8(t *testing.T) {
	long := strings.Repeat("x", 4095) // a run of text is cut at 4096 bytes
	for _, c := range []struct{ name, src, want, warn string }{
		{"no code page", `{\rtf1 it’s\par}`, "it’s", "the file names no code page (\\ansicpg)"},
		{"another named", `{\rtf1\ansi\ansicpg1252 Graubünden, caf\'e9\par}`, "Graubünden, café", "the file names code page 1252"},
		{"Cyrillic font", `{\rtf1\ansi\ansicpg1251{\fonttbl{\f0\fcharset204 A;}}\f0 Привет \'cf\par}`, "Привет П", "the file names code page 1251"},
		{"cut runs", `{\rtf1 ` + long + `é` + long + `ü\par}`, long + "é" + long + "ü", "no code page"},
		{"line end in a character", "{\\rtf1 a\xc3\r\n\xa9b\\par}", "aéb", "no code page"},
		{"after binary data", "{\\rtf1 {\\*\\x\\bin2 \xff\xfe}é\\par}", "é", "no code page"},
		{"data after the end", "{\\rtf1 é\\par}\xff\xfe", "é", "no code page"},
		{"fallback of one byte", `{\rtf1\uc1 a\u8217’b\par}`, "a’b", "no code page"},
		{"fallback of three", `{\rtf1\uc3 a\u8217’b é\par}`, "a’b é", "no code page"},
		{"one byte is not UTF-8", "{\\rtf1\\ansi\\ansicpg1252 Ã¼ \xc3\xbc caf\xe9\\par}", "ÃƒÂ¼ Ã¼ café", ""},
		{"windows-1252", "{\\rtf1\\ansi\\ansicpg1252 caf\xe9 \x93a\x94\\par}", "café “a”", ""},
		{"escaped only", `{\rtf1\ansi\ansicpg1252 \'c3\'bc\par}`, "Ã¼", ""},
		{"Japanese", "{\\rtf1\\ansi\\ansicpg932 \xc3\xa9\\par}", "ﾃｩ", ""},
		{"Japanese font", "{\\rtf1\\ansi\\ansicpg1252{\\fonttbl{\\f0\\fcharset128 A;}}\\f0 \xc3\xa9\\par}", "ﾃｩ", ""},
		{"named UTF-8", `{\rtf1\ansi\ansicpg65001 é\par}`, "é", ""},
	} {
		doc := extract(t, c.src, nil)
		if got := doc.Parts[0].Blocks[0].Text; got != c.want {
			t.Errorf("%s: %.60q, want %.60q", c.name, got, c.want)
		}
		msg, ok := warningOf(doc.Warnings, gofastcore.WarnTextEncodingDetected)
		if ok != (c.warn != "") || !strings.Contains(msg, c.warn) {
			t.Errorf("%s: text.encoding_detected %v %q, want %q", c.name, ok, msg, c.warn)
		}
	}
}

// TestRawUTF8Elsewhere: the title, the label of a list and the HTML a
// document encapsulates are read by the same rule as its text.
func TestRawUTF8Elsewhere(t *testing.T) {
	doc := extract(t, `{\rtf1\ansi\ansicpg1252{\info{\title Übersicht}}{\*\listtable{\list{\listlevel\levelnfc0\levelstartat1{\leveltext\'03§\'00.;}{\levelnumbers\'02;}}\listid1}}`+
		`{\*\listoverridetable{\listoverride\listid1\ls1}}\pard\ls1\ilvl0 Erster\par}`, nil)
	if got := doc.Metadata.Title; got != "Übersicht" {
		t.Errorf("title %q", got)
	}
	if got := doc.Parts[0].Blocks[0].Marker; got != "§1." {
		t.Errorf("label %q", got)
	}

	c := &capture{}
	doc = extract(t, `{\rtf1\ansi\ansicpg1252\fromhtml1 {\*\htmltag64 <p title="ü">}it’s \'e9{\*\htmltag72 </p>}}`, &gofastcore.Options{Child: c.child})
	if want := "<p title=\"&#252;\">it&#8217;s \xe9</p>"; string(c.html) != want {
		t.Errorf("HTML %q, want %q", c.html, want)
	}
	if _, ok := warningOf(doc.Warnings, gofastcore.WarnTextEncodingDetected); !ok {
		t.Error("no text.encoding_detected on a document that encapsulates HTML")
	}
}

// countReads counts the bytes read.
type countReads struct {
	r io.ReaderAt
	n *int64
}

func (c countReads) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.r.ReadAt(p, off)
	*c.n += int64(n)
	return n, err
}

// TestRawUTF8Reads: only a document that has text that is not escaped is
// read once more for it, and one whose first such byte is not UTF-8 not
// to its end. A read that fails in that pass alone is an error too.
func TestRawUTF8Reads(t *testing.T) {
	fill := strings.Repeat(`plain text \'e9\par `, 20000)
	reads := func(src string) int64 {
		var n int64
		if _, err := Extract(t.Context(), countReads{strings.NewReader(src), &n}, int64(len(src)), nil); err != nil {
			t.Fatal(err)
		}
		return n
	}
	size := int64(len(fill))
	plain, latin, utf := reads(`{\rtf1 `+fill+`}`), reads("{\\rtf1 \xe9 "+fill+`}`), reads(`{\rtf1 é `+fill+`}`)
	if plain > size*3/2 || latin > plain+100<<10 || utf < plain+size || utf > plain+size*3/2 {
		t.Errorf("of %d bytes: read %d with none, %d with windows-1252, %d with UTF-8", size, plain, latin, utf)
	}
	src := `{\rtf1 é ` + fill + `}`
	for _, at := range []int64{int64(len(src)) / 2, int64(len(src)) - 1} {
		checkReadError(t, "unescaped UTF-8", src, at, int64(len(src)), "gofastrtf: ")
	}
}

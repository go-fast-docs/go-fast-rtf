// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/go-fast-docs/go-fast-core"
)

// win1252C1 is windows-1252 for the bytes 0x80 to 0x9F, written out here:
// what a code point from U+0080 to U+009F is read as. 0 is one of the five
// windows-1252 leaves undefined, which is written as U+FFFD.
var win1252C1 = [32]rune{
	0x20AC, 0, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0, 0x017D, 0,
	0, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0, 0x017E, 0x0178,
}

// c1Message is the message of text.c1_read_as_windows_1252 for the two
// counts, as core words it.
func c1Message(mapped, replaced int) string {
	return gofastcore.C1ReadAsWindows1252Message(mapped, replaced, "")
}

// c1Warning returns the message of text.c1_read_as_windows_1252 on the
// body, "" for none, and checks its severity.
func c1Warning(t *testing.T, doc *gofastcore.Document) string {
	t.Helper()
	msg := ""
	for _, w := range doc.Parts[0].Warnings {
		if w.Code == gofastcore.WarnTextC1ReadAsWindows1252 {
			if msg != "" {
				t.Errorf("the warning is raised twice: %+v", doc.Parts[0].Warnings)
			}
			if w.Severity != gofastcore.SeverityWarning {
				t.Errorf("severity %v, want warning", w.Severity)
			}
			msg = w.Message
		}
	}
	return msg
}

// TestC1ReadAsWindows1252 checks each code point from U+0080 to U+009F
// written as \uN: it is read as the windows-1252 character of its value,
// or U+FFFD where windows-1252 has none, inside the text and at its ends
// (U+0085 is the ellipsis, not white space), none is removed, and the
// document says so in text.c1_read_as_windows_1252 with both counts, not
// in text.control_characters_removed.
func TestC1ReadAsWindows1252(t *testing.T) {
	for i, want := range win1252C1 {
		c := 0x80 + i
		mapped, replaced := 3, 0
		if want == 0 {
			want, mapped, replaced = 0xFFFD, 0, 3
		}
		doc := extract(t, wrap(fmt.Sprintf(`\pard \u%d?a\u%d?b\u%d?\par`, c, c, c)), nil)
		bs := blocks(doc)
		w := string(want)
		if len(bs) != 1 || bs[0].Text != w+"a"+w+"b"+w {
			t.Errorf("U+%04X: %s", c, dump(doc))
			continue
		}
		if got := c1Warning(t, doc); got != c1Message(mapped, replaced) {
			t.Errorf("U+%04X: warning %q, want %q", c, got, c1Message(mapped, replaced))
		}
		if doc.Parts[0].Has(gofastcore.WarnTextControlCharactersRemoved) {
			t.Errorf("U+%04X: counted as a control character removed: %+v", c, doc.Parts[0].Warnings)
		}
	}
	// Text with none says nothing.
	if got := c1Warning(t, extract(t, wrap(`\pard caf\'e9 \'80 \u8364?\par`), nil)); got != "" {
		t.Errorf("text with no such code point: warning %q", got)
	}
}

// TestC1EveryPlace checks that the same code points are read the same
// wherever the library gives text, and counted once each: the text of a
// paragraph, a table cell, a header, a footnote, a comment and its author,
// a tracked deletion, a label the file writes (\listtext) and one the
// library writes from a level's \leveltext, a bookmark's name, a
// picture's alternative text, a link's address, the metadata, and the
// stored text (a document variable, a custom property, a field's
// instruction, the text after the end).
func TestC1EveryPlace(t *testing.T) {
	const c = `\u128?\u133?\u129?` // euro sign, ellipsis, U+FFFD
	const want = "\u20ac\u2026\ufffd"
	src := `{\rtf1\ansi\ansicpg1252\deff0{\fonttbl{\f0 Times;}}` +
		`{\info{\title T` + c + `}{\author A` + c + `}{\*\company C` + c + `}}` +
		`{\*\listtable{\list{\listlevel\levelnfc0\levelstartat1{\leveltext \'05\'00` + c + `.;}}\listid1}}` +
		`{\*\listoverridetable{\listoverride\listid1\ls1}}` +
		`{\*\docvar {V` + c + `}{W` + c + `}}` +
		`{\*\userprops{\propname P` + c + `}\proptype30{\staticval Q` + c + `}}` +
		`{\header\pard H` + c + `\par}` +
		`\pard {\*\bkmkstart B` + c + `}` + c + `body` + c + `{\footnote\pard F` + c + `\par}` +
		`{\*\atnid I}{\*\atnauthor U` + c + `}\chatn{\*\annotation\pard N` + c + `\par}` +
		`{\deleted D` + c + `}\par` +
		`\pard\ls1{\listtext L` + c + `\tab}item\par` +
		`\pard\ls1 item\par` +
		`\pard {\field{\*\fldinst HYPERLINK "http://e.example/` + c + `"}{\fldrslt link}}\par` +
		`\pard {\shp{\*\shpinst{\sp{\sn wzDescription}{\sv X` + c + `}}{\sp{\sn pib}{\sv {\pict\pngblip 89504e470d0a1a0a}}}}}\par` +
		`\pard\intbl cell` + c + `\cell\row` +
		`}` + "after \x81"
	doc := extract(t, src, &gofastcore.Options{Spans: true})
	out := dump(doc)
	for _, s := range []string{
		`"title": "T` + want + `"`, `"A` + want + `"`, `"C` + want + `"`,
		`"text": "` + want + `body` + want, `"anchor": "B` + want + `"`,
		`"text": "H` + want + `"`, `"text": "F` + want + `"`, `"text": "N` + want + `"`, `"author": "U` + want + `"`,
		`"text": "D` + want + `"`, `"marker": "L` + want + `"`, `"marker": "2` + want + `."`,
		`"href": "http://e.example/` + want + `"`, `"text": "X` + want + `"`, `"cell` + want + `"`,
		`"V` + want + `: W` + want + `"`, `"P` + want + `: Q` + want + `"`,
		`HYPERLINK \"http://e.example/` + want + `\"`, `"text": "after ` + "\ufffd" + `"`,
	} {
		if !strings.Contains(out, s) {
			t.Errorf("not in the document: %s", s)
		}
	}
	if strings.ContainsFunc(out, func(r rune) bool { return r >= 0x80 && r < 0xA0 }) {
		t.Errorf("a code point from U+0080 to U+009F is left in the document")
	}
	// 20 texts hold the three code points (the body's twice; the link's
	// address is read from the field's instruction, which is one text),
	// and the byte after the end is one more replaced.
	if got, want := c1Warning(t, doc), c1Message(2*20, 20+1); got != want {
		t.Errorf("warning %q, want %q\n%s", got, want, out)
	}
	if t.Failed() {
		t.Log(out)
	}
}

// TestC1FromCodePages states which bytes \'hh gives as a code point from
// U+0080 to U+009F: those the code page of the text leaves undefined
// (the WHATWG Encoding Standard gives each the C1 control of its value),
// and in a code page of ISO 8859 all 32, which are that standard's own
// controls. Each is read as the windows-1252 character of the byte and
// counted; every other byte is the code page's character and is not.
// In windows-1252 itself the 27 bytes it defines are its characters, as
// they always were, and the five it leaves undefined are U+FFFD.
func TestC1FromCodePages(t *testing.T) {
	all := "80 81 82 83 84 85 86 87 88 89 8A 8B 8C 8D 8E 8F 90 91 92 93 94 95 96 97 98 99 9A 9B 9C 9D 9E 9F"
	for _, cp := range []struct {
		cpg   int
		bytes string
	}{
		{437, ""}, {850, ""}, {866, ""}, {1256, ""}, {10000, ""}, {936, ""}, {949, ""}, {950, ""},
		{874, "81 82 83 84 86 87 88 89 8A 8B 8C 8D 8E 8F 90 98 99 9A 9B 9C 9D 9E 9F"},
		{932, "80"},
		{1250, "81 83 88 90 98"},
		{1251, "98"},
		{1252, "81 8D 8F 90 9D"},
		{1253, "81 88 8A 8C 8D 8E 8F 90 98 9A 9C 9D 9E 9F"},
		{1254, "81 8D 8E 8F 90 9D 9E"},
		{1255, "81 8A 8C 8D 8E 8F 90 9A 9C 9D 9E 9F"},
		{1257, "81 83 88 8A 8C 90 98 9A 9C 9F"},
		{1258, "81 8A 8D 8E 8F 90 9A 9D 9E"},
		{28591, "81 8D 8F 90 9D"}, {28599, "81 8D 8E 8F 90 9D 9E"},
		{28592, all}, {28593, all}, {28594, all}, {28595, all}, {28596, all}, {28597, all}, {28598, all},
		{28600, all}, {28603, all}, {28604, all}, {28605, all},
	} {
		isC1 := map[int]bool{}
		for h := range strings.FieldsSeq(cp.bytes) {
			var b int
			fmt.Sscanf(h, "%X", &b)
			isC1[b] = true
		}
		mapped, replaced := 0, 0
		for b := 0x80; b < 0xA0; b++ {
			// Each byte between letters, so that a lead byte of a
			// double-byte code page has its trail byte.
			doc := extract(t, fmt.Sprintf(`{\rtf1\ansi\ansicpg%d\deff0{\fonttbl{\f0 Times;}}\pard a\'%02xb\par}`, cp.cpg, b), nil)
			text := blocks(doc)[0].Text
			msg := c1Warning(t, doc)
			want := win1252C1[b-0x80]
			switch {
			case !isC1[b]:
				if msg != "" {
					t.Errorf("code page %d, byte %02X: text %q, warning %q; want the code page's character and no warning", cp.cpg, b, text, msg)
				}
				continue
			case want == 0:
				want = 0xFFFD
				replaced++
				if msg != c1Message(0, 1) {
					t.Errorf("code page %d, byte %02X: warning %q", cp.cpg, b, msg)
				}
			default:
				mapped++
				if msg != c1Message(1, 0) {
					t.Errorf("code page %d, byte %02X: warning %q", cp.cpg, b, msg)
				}
			}
			if text != "a"+string(want)+"b" {
				t.Errorf("code page %d, byte %02X: text %q, want %q", cp.cpg, b, text, "a"+string(want)+"b")
			}
		}
		if mapped+replaced != len(isC1) {
			t.Errorf("code page %d: %d bytes checked, want %d", cp.cpg, mapped+replaced, len(isC1))
		}
	}
}

// TestC1WithinBounds checks that text kept up to a bound of bytes is
// within it as written: a code point from U+0080 to U+009F is two bytes,
// and the euro sign and U+FFFD it is written as are three. A bookmark's
// name is kept up to 256 bytes: of 200 times U+0080, 85 euro signs are
// kept (255 bytes), and the 345 bytes of the 115 others are said to be
// left out.
func TestC1WithinBounds(t *testing.T) {
	doc := extract(t, wrap(`\pard {\*\bkmkstart `+strings.Repeat(`\u128?`, 200)+`}text\par`), nil)
	b := blocks(doc)[0]
	if b.Loc.Anchor != strings.Repeat("\u20ac", 85) {
		t.Errorf("anchor of %d bytes, %d characters", len(b.Loc.Anchor), utf8.RuneCountInString(b.Loc.Anchor))
	}
	wantCut(t, "body", doc.Parts[0].Warnings, "bookmark names are cut at 256 bytes", "1 cut", "345 bytes left out")
	if got, want := c1Warning(t, doc), c1Message(85, 0); got != want {
		t.Errorf("warning %q, want %q: only the characters kept are counted", got, want)
	}
}

// TestC1CountedWhereGiven checks that only the code points of text the
// document gives are counted: those of a style's name, or of the name of
// a bookmark that is not a block's anchor, which are read and given
// nowhere, say nothing.
func TestC1CountedWhereGiven(t *testing.T) {
	doc := extract(t, `{\rtf1\ansi{\fonttbl{\f0 Times;}}{\stylesheet{\s1 N\u128?\'81;}}`+
		`\pard\s1 text{\*\bkmkstart B\u128?}\par}`, nil)
	if b := blocks(doc)[0]; b.Text != "text" || b.Loc.Anchor != "" {
		t.Fatalf("%s", dump(doc))
	}
	if got := c1Warning(t, doc); got != "" {
		t.Errorf("warning %q for text that is not given", got)
	}
}

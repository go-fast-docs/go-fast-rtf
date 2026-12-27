// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// numberingWarning returns the message of text.numbering_format_unknown
// on the body, "" for none, and checks its severity.
func numberingWarning(t *testing.T, doc *gofastcore.Document) string {
	t.Helper()
	msg := ""
	for _, w := range doc.Parts[0].Warnings {
		if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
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

// TestNumberingFormatUnknown checks that a label number the library
// writes in decimal because go-fast-core's numbering does not know its
// format (\levelnfc 45, Hebrew letters: hebrew1) is counted, by the
// format's name, in text.numbering_format_unknown, worded by core; that
// only the numbers of labels given are counted (not those of an item with
// a label of the file's, of an empty item, or of a title, which has no
// label; a label of two numbers counts each); that a code [MS-OSHARED]
// does not name is counted as "nfc" and its number; and that a known
// format, a bullet included, says nothing.
func TestNumberingFormatUnknown(t *testing.T) {
	doc := func(levels, items string) string {
		return `{\rtf1\ansi{\fonttbl{\f0 Times;}}{\stylesheet{\s0 Normal;}{\s1 Title;}}` +
			`{\*\listtable{\list` + levels + `\listid1}}` +
			`{\*\listoverridetable{\listoverride\listid1\ls1}}` + items + `}`
	}
	level := func(nfc string, text string) string {
		return `{\listlevel\levelnfc` + nfc + `\levelstartat1{\leveltext ` + text + `;}}`
	}
	one, two := `\'02\'00.`, `\'04\'00.\'01.`
	for _, c := range []struct {
		name, src string
		markers   []string
		want      string
	}{
		{"known", doc(level("0", one)+level("4", two), `\pard\ls1 a\par\pard\ls1\ilvl1 b\par`), []string{"1.", "1.a."}, ""},
		{"bullet", doc(level("23", `\'01\u8226?`), `\pard\ls1 a\par`), []string{"\u2022"}, ""},
		{"hebrew1", doc(level("45", one), `\pard\ls1 a\par\pard\ls1 b\par\pard\ls1 c\par`), []string{"1.", "2.", "3."},
			`3 label numbers in the numbering format "hebrew1" were written in decimal, as the format is not known`},
		{"two numbers in a label", doc(level("45", one)+level("46", two), `\pard\ls1 a\par\pard\ls1\ilvl1 b\par`), []string{"1.", "1.1."},
			`3 label numbers with a numbering format not known were written in decimal: 2 in "hebrew1", 1 in "arabicAlpha"`},
		{"labels not given", doc(level("45", one),
			`\pard\ls1{\listtext x\tab}a\par`+ // the file's label
				`\pard\ls1\par`+ // an empty item
				`\pard\s1\ls1 title\par`+ // a title has no label
				`\pard\ls1 d\par`), []string{"x", "", "4."},
			`1 label number in the numbering format "hebrew1" was written in decimal, as the format is not known`},
		{"a code with no name", doc(level("60", one), `\pard\ls1 a\par`), []string{"1."},
			`1 label number in the numbering format "nfc60" was written in decimal, as the format is not known`},
		{"a cell", doc(level("8", one), `\pard\intbl\ls1 a\cell\row`), nil,
			`1 label number in the numbering format "hex" was written in decimal, as the format is not known`},
	} {
		d := extract(t, c.src, nil)
		var markers []string
		for _, b := range blocks(d) {
			if b.Kind != gofastcore.KindTable {
				markers = append(markers, b.Marker)
			}
		}
		if strings.Join(markers, "|") != strings.Join(c.markers, "|") {
			t.Errorf("%s: markers %q, want %q", c.name, markers, c.markers)
		}
		if got := numberingWarning(t, d); got != c.want {
			t.Errorf("%s: warning %q, want %q", c.name, got, c.want)
		}
	}
}

// TestNoteNumberFormats checks the number of a footnote or an endnote in
// the format the document states for them: each of the formats the
// numbering knows is written as the format asks (\ftnnchi, the marks of
// the Chicago Manual of Style, was not read, and its notes were numbered
// 1, 2, 3), and one it does not know (\ftnndbnum, Kanji numbering) is
// written in decimal and counted in text.numbering_format_unknown, for
// the notes that are given.
func TestNoteNumberFormats(t *testing.T) {
	note := `x{\super\chftn}{\footnote\pard{\super\chftn} n.\par}`
	end := `x{\super\chftn}{\footnote\ftnalt\pard{\super\chftn} e.\par}`
	for _, c := range []struct {
		words   string
		markers string
		want    string
	}{
		{``, "1 2 3 i ii", ""},
		{`\ftnnar\aftnnar`, "1 2 3 1 2", ""},
		{`\ftnnalc\aftnnauc`, "a b c A B", ""},
		{`\ftnnrlc\aftnnruc`, "i ii iii I II", ""},
		{`\ftnnruc\aftnnalc`, "I II III a b", ""},
		{`\ftnnchi\aftnnchi`, "* \u2020 \u2021 * \u2020", ""},
		{`\ftnncnum\aftnnar`, "\u2460 \u2461 \u2462 1 2", ""},
		{`\ftnndbnum\aftnnzodiac`, "1 2 3 1 2",
			`5 label numbers with a numbering format not known were written in decimal: 3 in "ideographDigital", 2 in "ideographTraditional"`},
		{`\ftnnganada`, "1 2 3 i ii",
			`3 label numbers in the numbering format "ganada" were written in decimal, as the format is not known`},
	} {
		d := extract(t, wrap(c.words+`\pard `+note+note+note+end+end+`\par`), nil)
		var markers []string
		for _, b := range blocks(d) {
			if b.Kind == gofastcore.KindFootnote {
				markers = append(markers, b.Marker)
			}
		}
		if got := strings.Join(markers, " "); got != c.markers {
			t.Errorf("%s: markers %q, want %q", c.words, got, c.markers)
		}
		if got := numberingWarning(t, d); got != c.want {
			t.Errorf("%s: warning %q, want %q", c.words, got, c.want)
		}
	}
	// Past the 26th, a note numbered in letters repeats its letter (aa,
	// bb), as Word numbers and as go-fast-core's numbering writes for
	// every library; this library wrote ab.
	many := extract(t, wrap(`\ftnnalc\pard `+strings.Repeat(note, 28)+`\par`), nil)
	if bs := blocks(many); len(bs) != 29 || bs[27].Marker != "aa" || bs[28].Marker != "bb" {
		t.Errorf("notes 27 and 28 in letters: %q and %q", bs[len(bs)-2].Marker, bs[len(bs)-1].Marker)
	}
	// A note with no text is counted and gives no block: its number is
	// not one written in decimal for a label given.
	d := extract(t, wrap(`\ftnnganada\pard x{\footnote{\super\chftn}}`+note+`\par`), nil)
	if got, want := numberingWarning(t, d), `1 label number in the numbering format "ganada" was written in decimal, as the format is not known`; got != want {
		t.Errorf("a note with no text: warning %q, want %q", got, want)
	}
}

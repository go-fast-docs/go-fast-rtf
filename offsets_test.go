// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// Every block of an RTF file records its location in the file (Loc.Offset and
// Loc.Length): a paragraph from the token that gives it its first
// character to the end of the one that ends it; a table, and each of its
// rows, over their paragraphs; a footnote over its own paragraphs; a
// field (its instruction, as a note) and a picture over their groups. Line ends before a
// token are not its own, and a byte-order mark counts.
func TestOffsets(t *testing.T) {
	src := "\xEF\xBB\xBF{\\rtf1\\ansi{\\fonttbl{\\f0 Arial;}}\r\n" +
		"\\pard First paragraph.\\par\r\n" +
		"\\pard Second{\\b  bold} one{\\footnote \\pard A note.}.\\par\r\n" +
		"{\\field{\\*\\fldinst HYPERLINK \"https://example.com\"}{\\fldrslt Link}}\\par\r\n" +
		"\\trowd\\cellx1000\\cellx2000\\pard\\intbl A1\\cell B1\\cell\\row\r\n" +
		"\\trowd\\cellx1000\\cellx2000\\pard\\intbl A2\\cell B2\\cell\\row\r\n" +
		"\\pard{\\pict\\pngblip\\picw10\\pich10 89504e47}\\par}"
	doc := extract(t, src, nil)
	at := func(s string) int64 { return int64(strings.Index(src, s)) }
	want := map[string]gofastcore.Location{
		"First paragraph.":                  {Offset: at("First"), Length: int64(len("First paragraph.\\par"))},
		"Second bold one.":                  {Offset: at("Second"), Length: at("\r\n{\\field") - at("Second")},
		"A note.":                           {Offset: at("A note."), Length: int64(len("A note.}"))},
		"HYPERLINK \"https://example.com\"": {Offset: at("{\\field"), Length: int64(len("{\\field{\\*\\fldinst HYPERLINK \"https://example.com\"}{\\fldrslt Link}}"))},
		"Link":                              {Offset: at("Link"), Length: at("\r\n\\trowd") - at("Link")},
	}
	var table *gofastcore.Block
	for i := range doc.Parts[0].Blocks {
		b := &doc.Parts[0].Blocks[i]
		if b.Kind == gofastcore.KindTable {
			table = b
			continue
		}
		if b.Kind == gofastcore.KindImage {
			if g := (gofastcore.Location{Offset: at("{\\pict"), Length: int64(len("{\\pict\\pngblip\\picw10\\pich10 89504e47}"))}); b.Loc != g {
				t.Errorf("picture: %+v, want %+v", b.Loc, g)
			}
			continue
		}
		w, ok := want[b.Text]
		if !ok {
			t.Errorf("block %q not expected", b.Text)
			continue
		}
		if b.Loc != w {
			t.Errorf("%q: %+v (%q), want %+v (%q)", b.Text, b.Loc, src[b.Loc.Offset:b.Loc.Offset+b.Loc.Length], w, src[w.Offset:w.Offset+w.Length])
		}
		delete(want, b.Text)
	}
	if len(want) > 0 {
		t.Errorf("blocks missing: %v", want)
	}
	if table == nil {
		t.Fatal("no table")
	}
	row1, row2 := at("A1"), at("A2")
	end1 := at("\\row\r\n\\trowd\\cellx1000\\cellx2000\\pard\\intbl A2") + int64(len("\\row"))
	end2 := at("\\row\r\n\\pard{\\pict") + int64(len("\\row"))
	rows := []gofastcore.Location{{Offset: row1, Length: end1 - row1}, {Offset: row2, Length: end2 - row2}}
	if table.Loc != (gofastcore.Location{Offset: row1, Length: end2 - row1}) || len(table.Table.RowLocs) != 2 || table.Table.RowLocs[0] != rows[0] || table.Table.RowLocs[1] != rows[1] {
		t.Errorf("table %+v, rows %+v, want rows %+v", table.Loc, table.Table.RowLocs, rows)
	}
}

// A table whose cell holds only a nested table takes the nested table's
// place; a thematic break (an empty paragraph in a Horizontal Line style)
// is placed at the token that ends it.
func TestOffsetsNestedAndBreak(t *testing.T) {
	src := "{\\rtf1{\\stylesheet{\\s0 Normal;}{\\s1 Horizontal Line;}}" +
		"\\trowd\\cellx3000\\pard\\intbl\\itap2 in\\nestcell{\\*\\nesttableprops\\trowd\\cellx1000\\nestrow}{\\nonesttables\\par}\\pard\\intbl\\itap1\\cell\\row" +
		"\\pard\\s1\\par}"
	doc := extract(t, src, nil)
	var kinds []string
	for _, b := range doc.Parts[0].Blocks {
		kinds = append(kinds, fmt.Sprint(b.Kind))
		if b.Loc.Length == 0 {
			t.Errorf("%s %q has no place", b.Kind, b.Text)
		}
		if b.Kind == gofastcore.KindThematicBreak && src[b.Loc.Offset:b.Loc.Offset+b.Loc.Length] != "\\par" {
			t.Errorf("break at %q", src[b.Loc.Offset:b.Loc.Offset+b.Loc.Length])
		}
		if b.Kind == gofastcore.KindTable && !strings.HasPrefix(src[b.Loc.Offset:], "in\\nestcell") {
			t.Errorf("table at %q", src[b.Loc.Offset:b.Loc.Offset+b.Loc.Length])
		}
	}
	if strings.Join(kinds, " ") != "table thematic_break" {
		t.Errorf("blocks %v", kinds)
	}
}

// Word's horizontal line (a shape with fHorizRule) is placed by its
// group, and a table of empty cells by the tokens that end them.
func TestOffsetsRuleShapeAndEmptyTable(t *testing.T) {
	src := "{\\rtf1\\pard{\\shp{\\*\\shpinst{\\sp{\\sn fHorizRule}{\\sv 1}}}}\\par" +
		"\\trowd\\cellx1000\\cellx2000\\pard\\intbl\\cell\\cell\\row\\pard\\par}"
	doc := extract(t, src, nil)
	for _, b := range doc.Parts[0].Blocks {
		if b.Loc.Length == 0 {
			t.Errorf("%v has no place", b.Kind)
			continue
		}
		got := src[b.Loc.Offset : b.Loc.Offset+b.Loc.Length]
		switch b.Kind {
		case gofastcore.KindThematicBreak:
			if !strings.HasPrefix(got, "{\\shp{") || !strings.HasSuffix(got, "}") {
				t.Errorf("break at %q", got)
			}
		case gofastcore.KindTable:
			if got != "\\cell\\cell\\row" {
				t.Errorf("table at %q", got)
			}
		}
	}
}

// A code block of several paragraphs joined into one records the location
// of them all: from its first paragraph's first character to the end of
// the token that ends its last. It recorded its first paragraph alone.
func TestOffsetsJoinedCode(t *testing.T) {
	src := "{\\rtf1\\ansi\\deff0{\\stylesheet{\\s1 Preformatted Text;}}\r\n" +
		"\\pard\\s1 line one\\par\r\n" +
		"\\pard\\s1   line two\\par\r\n" +
		"\\pard\\s1 line three\\par\r\n" +
		"\\pard after\\par\r\n" +
		"\\pard\\s1 alone\\par}"
	bs := blocks(extract(t, src, nil))
	at := func(s string) int64 { return int64(strings.Index(src, s)) }
	end := func(s string) int64 { return at(s) + int64(len(s)) }
	want := []struct {
		kind gofastcore.Kind
		text string
		loc  gofastcore.Location
	}{
		{gofastcore.KindCode, "line one\n  line two\nline three", gofastcore.Location{Offset: at("line one"), Length: end("line three\\par") - at("line one")}},
		{gofastcore.KindParagraph, "after", gofastcore.Location{Offset: at("after"), Length: int64(len("after\\par"))}},
		{gofastcore.KindCode, "alone", gofastcore.Location{Offset: at("alone"), Length: int64(len("alone\\par"))}},
	}
	if len(bs) != len(want) {
		t.Fatalf("%d blocks, want %d", len(bs), len(want))
	}
	for i, w := range want {
		if b := bs[i]; b.Kind != w.kind || b.Text != w.text || b.Loc != w.loc {
			t.Errorf("block %d: %s %q %+v, want %s %q %+v", i, b.Kind, b.Text, b.Loc, w.kind, w.text, w.loc)
		}
	}
}

// The note of a tracked deletion records its location: the deleted run,
// from the token of its first character to the end of the token of its
// last, whatever groups and escapes it is written in. It recorded none.
func TestOffsetsDeletion(t *testing.T) {
	src := "{\\rtf1\\ansi{\\*\\revtbl{Unknown;}{Alice;}}\r\n" +
		"\\pard Keep {\\deleted\\revauthdel1 gone }this, {\\deleted\\revauthdel1 caf\\'e9 and} {\\deleted\\b more}\r\nstays.\\par\r\n" +
		"\\pard {\\deleted first of all }then text.\\par}"
	doc := extract(t, src, nil)
	at := func(s string) int64 { return int64(strings.Index(src, s)) }
	want := map[string]gofastcore.Location{
		"gone":          {Offset: at("gone "), Length: int64(len("gone "))},
		"caf\u00e9 and": {Offset: at("caf"), Length: int64(len("caf\\'e9 and"))},
		"more":          {Offset: at("more"), Length: int64(len("more"))},
		"first of all":  {Offset: at("first of all "), Length: int64(len("first of all "))},
	}
	for _, b := range blocks(doc) {
		if b.Kind != gofastcore.KindNote {
			continue
		}
		w, ok := want[b.Text]
		if !ok {
			t.Errorf("note %q not expected", b.Text)
			continue
		}
		if b.Loc != w {
			t.Errorf("%q: %+v, want %+v (%q)", b.Text, b.Loc, w, src[w.Offset:w.Offset+w.Length])
		}
		delete(want, b.Text)
	}
	if len(want) > 0 {
		t.Errorf("notes missing: %v", want)
	}
}

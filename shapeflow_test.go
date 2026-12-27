// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// shown writes the blocks of a document on one line: each block's kind
// and text (a line break as "|"), a table's rows, and "(hidden)" where the
// block is declared hidden whole.
func shown(doc *gofastcore.Document) string {
	var got []string
	for _, b := range blocks(doc) {
		s := b.Kind.String() + ":" + strings.ReplaceAll(b.Text, "\n", "|")
		if b.Table != nil {
			for _, row := range b.Table.Rows {
				s += "[" + strings.Join(row, ",") + "]"
			}
		}
		if b.Display == gofastcore.DisplayHidden {
			s += "(hidden)"
		}
		got = append(got, s)
	}
	return strings.Join(got, " ")
}

// TestShapeInFootnoteInTextBox checks that a shape in a footnote that
// stands in another shape's text box gives its text, and gives it as a
// shape in a footnote of the body does: its paragraphs are the note's,
// after the paragraph of the note it stands in, and its picture follows
// the note. The shape was kept by the shape around the footnote, as a
// member of a group is, and its blocks went to the footnote once that
// shape ended, after the footnote had: they were lost.
func TestShapeInFootnoteInTextBox(t *testing.T) {
	hidden := `{\sp{\sn fHidden}{\sv 1}}`
	pib := `{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Alt}}`
	note := func(props string) string { return `{\footnote N {\shp{\*\shpinst` + props + `{\shptxt LOST\par}}}}` }
	for _, c := range []struct {
		name string
		// in is the paragraph with the note, in a text box; body, the same
		// paragraph in the body, which must give the same blocks.
		in, body, want string
	}{
		{"in a text box",
			`{\shp{\*\shpinst{\shptxt B` + note("") + `\par}}}`, `\pard B` + note("") + `\par`,
			"paragraph:B footnote:N|LOST"},
		{"the note goes on after the shape",
			`{\shp{\*\shpinst{\shptxt B{\footnote N {\shp{\shptxt LOST\par}} M\par}\par}}}`, `\pard B{\footnote N {\shp{\shptxt LOST\par}} M\par}\par`,
			"paragraph:B footnote:N  M|LOST"},
		{"in a table cell of a text box",
			`{\shp{\*\shpinst{\shptxt \intbl B` + note("") + `\cell\row}}}`, `\pard\intbl B` + note("") + `\cell\row`,
			"table:[B] footnote:N|LOST"},
		{"the shape in the note hidden",
			`{\shp{\*\shpinst{\shptxt B` + note(hidden) + `\par}}}`, `\pard B` + note(hidden) + `\par`,
			"paragraph:B footnote:N|LOST(hidden)"},
		{"with a picture",
			`{\shp{\*\shpinst{\shptxt B` + note(pib) + `\par}}}`, `\pard B` + note(pib) + `\par`,
			"paragraph:B footnote:N|LOST image:Alt"},
		{"a comment",
			`{\shp{\*\shpinst{\shptxt B{\annotation N {\shp{\shptxt LOST\par}}}\par}}}`, `\pard B{\annotation N {\shp{\shptxt LOST\par}}}\par`,
			"paragraph:B note:N|LOST"},
		{"a group in the note, in a group",
			`{\shpgrp{\shp{\shptxt B{\footnote N {\shpgrp{\shp{\shptxt L1\par}}{\shp{\shptxt L2\par}}}}\par}}}`, `\pard B{\footnote N {\shpgrp{\shp{\shptxt L1\par}}{\shp{\shptxt L2\par}}}}\par`,
			"paragraph:B footnote:N|L1|L2"},
		{"nested twice: a note in a text box in a note",
			`{\shp{\*\shpinst{\shptxt A{\footnote N1 {\shp{\shptxt B{\footnote N2 {\shp{\shptxt LOST\par}}}\par}}}\par}}}`,
			`\pard A{\footnote N1 {\shp{\shptxt B{\footnote N2 {\shp{\shptxt LOST\par}}}\par}}}\par`,
			"paragraph:A footnote:N1|B footnote:N2|LOST"},
	} {
		got := shown(extract(t, wrap(c.in), nil))
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		if body := shown(extract(t, wrap(c.body), nil)); body != c.want {
			t.Errorf("%s, in the body:\n got %s\nwant %s", c.name, body, c.want)
		}
	}
	// In a shape that declares itself hidden, the note is hidden with the
	// shape's text, the text of the shape in the note with it.
	if got, want := shown(extract(t, wrap(`{\shp{\*\shpinst`+hidden+`{\shptxt B`+note("")+`\par}}}`), nil)), "paragraph:B(hidden) footnote:N|LOST(hidden)"; got != want {
		t.Errorf("in a hidden shape:\n got %s\nwant %s", got, want)
	}
	// In the text box of a shape that is in a text box itself: the text
	// was given, as a paragraph of the outer text box, before the
	// paragraph the note stands in.
	if got, want := shown(extract(t, wrap(`{\shp{\*\shpinst{\shptxt A{\shp{\shptxt B`+note("")+`\par}}\par}}}`), nil)), "paragraph:A paragraph:B footnote:N|LOST"; got != want {
		t.Errorf("in a text box in a text box:\n got %s\nwant %s", got, want)
	}
}

// TestDrawingObjectInTextBox checks that the text box of a drawing object
// (\do ... \dptxbxtext) that stands in a shape's text box gives its
// paragraphs, those of the shapes in it and its pictures, in the order
// they read, as it does in the body: after the paragraph of the text box
// it stands in. It was taken for the shape's own text box, and its blocks
// went to the shape's text box once the shape ended, after the text box
// had: they were lost.
func TestDrawingObjectInTextBox(t *testing.T) {
	hidden := `{\sp{\sn fHidden}{\sv 1}}`
	pib := `{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Alt}}`
	do := func(text string) string { return `{\do\dobxpage{\dptxbx{\dptxbxtext ` + text + `\par}}}` }
	box := func(props string) string { return `{\shp{\*\shpinst` + props + `{\shptxt S\par}}}` }
	for _, c := range []struct {
		name string
		// in is the text with the drawing object, in a text box; the same
		// text in the body must give the same blocks.
		in, want string
	}{
		{"in a text box",
			`B` + do(`D1\par D2`+box("")) + `B2\par C\par`,
			"paragraph:BB2 paragraph:D1 paragraph:D2 paragraph:S paragraph:C"},
		{"in a table cell of a text box",
			`\intbl B` + do(`D1\par D2`+box("")) + `B2\cell\row\pard C\par`,
			"table:[BB2] paragraph:D1 paragraph:D2 paragraph:S paragraph:C"},
		{"a hidden shape in it",
			`B` + do(`D1\par D2`+box(hidden)) + `B2\par C\par`,
			"paragraph:BB2 paragraph:D1 paragraph:D2 paragraph:S(hidden) paragraph:C"},
		{"nested twice",
			`B` + do(`D1`+do(`E1\par E2`+box(""))+`\par D2`) + `B2\par C\par`,
			"paragraph:BB2 paragraph:D1 paragraph:E1 paragraph:E2 paragraph:S paragraph:D2 paragraph:C"},
		{"with a picture of a shape in it and one in its text",
			`B` + do(`D1\par D2`+box(pib)+`{\pict\pngblip 89504e47}`) + `B2\par C\par`,
			"paragraph:BB2 paragraph:D1 paragraph:D2 image:Alt paragraph:S image: paragraph:C"},
		{"a text box of no shape (\\shptxt)",
			`B{\shptxt D1\par D2` + box("") + `\par}B2\par C\par`,
			"paragraph:BB2 paragraph:D1 paragraph:D2 paragraph:S paragraph:C"},
	} {
		got := shown(extract(t, wrap(`{\shp{\*\shpinst{\shptxt `+c.in+`}}}`), nil))
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		if body := shown(extract(t, wrap(`\pard `+c.in), nil)); body != c.want {
			t.Errorf("%s, in the body:\n got %s\nwant %s", c.name, body, c.want)
		}
	}
	for _, c := range []struct{ name, src, want string }{
		// In a shape that declares itself hidden, its text is hidden with
		// the shape's.
		{"in a hidden shape",
			`{\shp{\*\shpinst` + hidden + `{\shptxt B` + do(`D1\par D2`+box("")) + `B2\par C\par}}}`,
			"paragraph:BB2(hidden) paragraph:D1(hidden) paragraph:D2(hidden) paragraph:S(hidden) paragraph:C(hidden)"},
		// In the text box of a shape that is in a text box itself: the
		// text was given, before the paragraph it stands in.
		{"in a text box in a text box",
			`{\shp{\*\shpinst{\shptxt O{\shp{\*\shpinst{\shptxt A` + do("X") + `A2\par}}}\par}}}`,
			"paragraph:O paragraph:AA2 paragraph:X"},
		// In a footnote in a text box, it is the note's.
		{"in a footnote in a text box",
			`{\shp{\*\shpinst{\shptxt B{\footnote N` + do("D1") + `\par}\par}}}`,
			"paragraph:B footnote:N|D1"},
		// A drawing object that stands in a shape and not in its text
		// box is read as the shape's text box, as it was.
		{"in a shape, outside its text box",
			`{\shp{\*\shpinst` + do("D1") + `{\shptxt B\par}` + pib + `}}`,
			"image:Alt paragraph:D1 paragraph:B"},
	} {
		if got := shown(extract(t, wrap(c.src), nil)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// nestedDrawingObjects is a document of text boxes of no shape in one
// another: drawing objects' (\do ... \dptxbxtext) four deep and a \shptxt
// outside any shape, with shapes, one hidden, a group, a picture, a
// footnote, a tracked deletion and a table cell in them; and what it gives.
func nestedDrawingObjects() (src, want string) {
	pib := func(alt string) string {
		return `{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv ` + alt + `}}`
	}
	hidden := `{\sp{\sn fHidden}{\sv 1}}`
	do := func(text string) string { return `{\do\dobxpage{\dptxbx{\dptxbxtext ` + text + `}}}` }
	box := func(text, props string) string { return `{\shp{\*\shpinst{\shptxt ` + text + `\par}` + props + `}}` }
	src = `\pard X` +
		do(`A1 `+
			do(`B1 `+
				do(`C1 `+do(`D1\par D2\par`)+box("S1", hidden+pib("One"))+`C1b\par C2{\pict\pngblip 89504e47}\par`)+
				`B1b{\footnote N1 `+do(`FN\par`)+`\par}\par `+
				`\intbl T1`+do(`E1\par`)+box("S2", "")+`\cell\row \pard B2{\deleted gone}\par`)+
			`{\shpgrp{\*\shpinst`+box("G1", "")+box("G2", hidden)+`}}`+
			`A1b\par A2`+do(`F1`)+`\par`) +
		`{\shptxt H1 ` + do(`I1\par`) + `\par H2\par}` +
		` Y\par Z` + do(`J1\par`) + do(`J2\par`) + `\par`
	want = "paragraph:X Y paragraph:A1 A1b paragraph:B1 B1b paragraph:C1 C1b paragraph:D1 paragraph:D2 " +
		"image:One(hidden) paragraph:S1(hidden) paragraph:C2 image: footnote:N1|FN table:[T1] paragraph:E1 paragraph:S2 " +
		"paragraph:B2 note:gone paragraph:G1 paragraph:G2(hidden) paragraph:A2 paragraph:F1 paragraph:H1 paragraph:I1 " +
		"paragraph:H2 paragraph:Z paragraph:J1 paragraph:J2"
	return src, want
}

// TestNestedDrawingObjectsOrder states what text boxes of no shape nested
// in one another give: the blocks of each after the paragraph of the text
// box it stands in, or after its table, in the order they read, with what
// the shapes in them give. The output is what it was before such a text
// box was kept whole by the flow it stands in.
func TestNestedDrawingObjectsOrder(t *testing.T) {
	src, want := nestedDrawingObjects()
	if got := shown(extract(t, wrap(src), nil)); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

// TestNestedDrawingObjectsCost checks that text boxes of no shape nested
// in one another cost no more than their blocks, however deep, as shapes
// nested in text boxes do (TestNestedTextBoxesCost): such a text box is
// kept whole by the flow it stands in, and its blocks are given once. Each
// of them used to hand every block in it to the flow around it, one by
// one, so that 200 blocks in 100 drawing objects allocated eight times
// what they do in 10. The same holds of a \shptxt outside any shape, and
// of drawing objects and shapes' text boxes in turn, which used to lose
// their text. The bytes allocated are counted, at sizes that take a few
// megabytes at most. A level of drawing object costs more of its own than
// a level of shape does (three groups and a flow, some 3 KB), which is
// counted apart: what is compared is what the blocks cost, the bytes
// allocated with them less those allocated for the same levels empty.
func TestNestedDrawingObjectsCost(t *testing.T) {
	const leaves = 200
	allocated := func(open, leaf, end string, depth, n int) uint64 {
		src := `{\rtf1\ansi ` + strings.Repeat(open, depth) +
			strings.Repeat(leaf, n) + strings.Repeat(end, depth) + `\par}`
		least := ^uint64(0)
		for range 3 {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			doc, err := Extract(context.Background(), strings.NewReader(src), int64(len(src)), nil)
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(blocks(doc)); got != n {
				t.Fatalf("depth %d: %d blocks, want %d", depth, got, n)
			}
			least = min(least, after.TotalAlloc-before.TotalAlloc)
		}
		return least
	}
	do, doEnd := `{\do\dobxpage{\dptxbx{\dptxbxtext `, `}}}`
	for _, c := range []struct{ name, open, leaf, end string }{
		{"drawing objects", do, do + `x\par` + doEnd, doEnd},
		{"drawing objects with shapes in the innermost", do, `{\shp{\shptxt x\par}}`, doEnd},
		{"text boxes of no shape (\\shptxt)", `{\shptxt `, do + `x\par` + doEnd, `}`},
		{"drawing objects and shapes' text boxes in turn", do + `{\shp{\shptxt `, do + `x\par` + doEnd, `}}` + doEnd},
	} {
		var of [2]uint64 // what the blocks cost at 10 levels and at 100
		for i, depth := range [...]int{10, 100} {
			with, empty := allocated(c.open, c.leaf, c.end, depth, leaves), allocated(c.open, c.leaf, c.end, depth, 0)
			t.Logf("%s, %d levels: %d bytes allocated with %d blocks, %d with none", c.name, depth, with, leaves, empty)
			of[i] = with - min(empty, with)
		}
		if shallow, deep := of[0], of[1]; deep > shallow+shallow/2 {
			t.Errorf("%s: %d blocks cost %d bytes at 100 levels and %d at 10: their cost grows with the depth", c.name, leaves, deep, shallow)
		}
	}
}

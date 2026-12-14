package gofastrtf

import (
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

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb/cfbtest"
)

// emf is an EMF file of 100 by 80 pixels that draws lines of text, one
// under the other, or where there are none paints m over all of it. One
// that is cut ends before its records do.
func emf(m image.Image, cut bool, lines ...string) []byte {
	long := func(b []byte, v ...int) []byte {
		for _, v := range v {
			b = binary.LittleEndian.AppendUint32(b, uint32(v))
		}
		return b
	}
	var recs []byte
	n := 2
	rec := func(kind int, fields []int, tail []byte) {
		recs = append(long(long(recs, kind, 8+4*len(fields)+len(tail)), fields...), tail...)
		n++
	}
	for i, s := range lines {
		u := utf16.Encode([]rune(s))
		b := make([]byte, (2*len(u)+3)&^3)
		for k, c := range u {
			binary.LittleEndian.PutUint16(b[2*k:], c)
		}
		one := int(math.Float32bits(1))
		rec(84, []int{0, 0, 100, 80, 1, one, one, 2, 20 * i, len(u), 76, 0, 0, 0, -1, -1, 0}, b) // EMR_EXTTEXTOUTW
	}
	if m != nil {
		w, h := m.Bounds().Dx(), m.Bounds().Dy()
		head := long(binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(long(nil, 40, w, h), 1), 24), 0, 0, 0, 0, 0, 0)
		var pix []byte
		for y := h - 1; y >= 0; y-- {
			row := make([]byte, (3*w+3)&^3)
			for x := range w {
				c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
				row[3*x], row[3*x+1], row[3*x+2] = c.B, c.G, c.R
			}
			pix = append(pix, row...)
		}
		rec(81, []int{0, 0, 99, 79, 0, 0, 0, 0, w, h, 80, len(head), 80 + len(head), len(pix), 0, 0x00CC0020, 100, 80}, append(head, pix...)) // EMR_STRETCHDIBITS
	}
	if !cut {
		recs = long(recs, 14, 20, 0, 0, 20)
	}
	b := long(nil, 1, 100, 0, 0, 99, 79, 0, 0, 2540, 2032, 0x464D4520, 0x10000, 100+len(recs), n, 16, 0, 0, 0, 1000, 1000, 254, 254, 0, 0, 0)
	return append(b, recs...)
}

// emfIcon is the EMF file of an icon with a label, as OLE makes it.
func emfIcon(label string) []byte {
	b := append(emf(image.NewGray(image.Rect(0, 0, 4, 2)), true), emf(nil, true, label)[100:]...)
	for range 2 {
		b = append(b, 70, 0, 0, 0, 32, 0, 0, 0, 18, 0, 0, 0) // EMR_COMMENT
		for _, c := range "IconOnly\x00\x00" {
			b = append(b, byte(c), 0)
		}
	}
	return append(b, 14, 0, 0, 0, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20, 0, 0, 0) // EMR_EOF
}

// drawnLines is what the pictures of a document and the text drawn in them
// are.
func drawnLines(doc *gofastcore.Document) string {
	var out []string
	for _, p := range doc.Parts {
		for i := range p.Blocks {
			b := &p.Blocks[i]
			switch {
			case b.Image != nil:
				s := fmt.Sprintf("%d %s %s", p.Number, b.Image.ID, b.Image.MIME)
				if c := b.Attrs[gofastcore.AttrChild]; c != "" {
					s += " child " + c
				}
				out = append(out, s)
			case b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText:
				s := fmt.Sprintf("%d %q of %s", p.Number, b.Text, b.Attrs[gofastcore.AttrPicture])
				if b.Display != 0 {
					s += " " + b.Display.String()
				}
				if i > 0 && p.Blocks[i-1].Image != nil && p.Blocks[i-1].Loc != b.Loc {
					s += " at another place than its picture"
				}
				out = append(out, s)
			}
			if _, left := b.Attrs["\x00object"]; left {
				out = append(out, "the mark of an object is left")
			}
		}
	}
	return strings.Join(out, "\n")
}

// emfPict is a picture group with an EMF file.
func emfPict(words string, data []byte) string {
	return `{\pict\emfblip` + words + ` ` + hex.EncodeToString(data) + `}`
}

// TestDrawings: the text that a drawing of Windows (EMF) draws follows it,
// whatever Options.Images is, at the first of the places that show it,
// though each has a copy of it. One that is one bitmap and no more is given as that.
func TestDrawings(t *testing.T) {
	photo, err := png.Decode(bytes.NewReader(grid{"abc", "def"}.png(t)))
	if err != nil {
		t.Fatal(err)
	}
	labels := emfPict("", emf(nil, false, "Größe", "1 000 €"))
	bitmap := emf(photo, false)
	shape := `{\shp{\*\shpinst{\sp{\sn wzDescription}{\sv alt}}{\sp{\sn gtextUNICODE}{\sv ART}}{\sp{\sn pib}{\sv ` + labels + `}}}}`
	for _, c := range []struct{ name, src, want, none string }{
		{"in the text", `\pard a` + labels + ` b` + emfPict(`\picwgoal300\pichgoal200\piccropl100`, bitmap) + labels + `\par`,
			"1 pict-1 image/emf\n1 \"Größe\\n1 000 €\" of pict-1\n1 pict-2-bitmap image/png\n1 pict-3 image/emf",
			"1 \"Größe\\n1 000 €\" of pict-1"},
		{"of a shape", `\pard a` + shape + `\par`, "1 pict-1 image/emf\n1 \"Größe\\n1 000 €\" of pict-1", "1 \"Größe\\n1 000 €\" of pict-1"},
		{"in headers", `{\header\pard ` + labels + `\par}\pard a\par\sect{\header\pard ` + labels + `\par}\pard b\par`,
			"1 pict-1 image/emf\n1 \"Größe\\n1 000 €\" of pict-1\n1 pict-2 image/emf", "1 \"Größe\\n1 000 €\" of pict-1"},
		{"hidden first", `\pard a{\v ` + labels + `}` + labels + labels + `\par`,
			"1 pict-1 image/emf\n1 \"Größe\\n1 000 €\" of pict-1 hidden\n1 pict-2 image/emf\n1 \"Größe\\n1 000 €\" of pict-1\n1 pict-3 image/emf",
			"1 \"Größe\\n1 000 €\" of pict-1 hidden\n1 \"Größe\\n1 000 €\" of pict-1"},
	} {
		for mode, want := range map[gofastcore.ImageMode]string{gofastcore.ImagesMeta: c.want, gofastcore.ImagesData: c.want, gofastcore.ImagesNone: c.none} {
			doc := extract(t, wrap(c.src), &gofastcore.Options{Images: mode})
			if got := drawnLines(doc); got != want {
				t.Errorf("%s, images %v:\n%s\nwant:\n%s", c.name, mode, got, want)
			}
			for _, img := range images(doc) {
				if mode == gofastcore.ImagesData && img.MIME == "image/png" && readGrid(t, img.Data) != "abc/def" {
					t.Errorf("%s: the bitmap is %s", c.name, readGrid(t, img.Data))
				}
			}
			if len(doc.Warnings)+len(doc.Parts[0].Warnings) != 0 {
				t.Errorf("%s: %v %v", c.name, doc.Warnings, doc.Parts[0].Warnings)
			}
		}
	}
	// The text of WordArt comes after it, as after the picture.
	bs := blocks(extract(t, wrap(`\pard a`+shape+`\par`), nil))
	if len(bs) != 4 || bs[1].Text != "alt" || bs[2].Attrs[gofastcore.AttrNoteType] != gofastcore.NotePictureText || bs[3].Text != "ART" {
		t.Errorf("%+v", bs)
	}
}

// TestDrawingNotRead: a drawing that ends before its records do is said,
// once however many places show it, and the text up to there is given. A
// body of drawings alone holds no text but pictures.
func TestDrawingNotRead(t *testing.T) {
	cut := emfPict("", emf(nil, true, "before"))
	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesNone, gofastcore.ImagesMeta} {
		doc := extract(t, wrap(`\pard `+cut+cut+`\par`), &gofastcore.Options{Images: mode})
		if got := drawnLines(doc); strings.Count(got, `"before" of pict-1`) != 1 {
			t.Errorf("images %v: %s", mode, got)
		}
		if w, ok := warningOf(doc.Parts[0].Warnings, gofastcore.WarnInputUnreadContent); !ok || w != gofastcore.UnreadContentMessage([]gofastcore.Unread{{N: 1, One: "damaged drawing (WMF or EMF)"}}) {
			t.Errorf("images %v: %v", mode, doc.Parts[0].Warnings)
		}
		if !doc.Parts[0].Has(gofastcore.WarnPartImageOnly) {
			t.Errorf("images %v: %v", mode, doc.Parts[0].Warnings)
		}
	}
}

// TestObjectPictures: the picture of an embedded file names it, and the
// text drawn in it is given only where the file is not read.
// The label of an icon is given always.
func TestObjectPictures(t *testing.T) {
	object := func(data, look string) string {
		return `{\object\objemb{\*\objclass Excel.Sheet.8}{\*\objdata ` + data + `}{\result ` + look + `}}`
	}
	book := ole1("Excel.Sheet.8", cfbtest.Compound(map[string][]byte{"Workbook": []byte("a book")}))
	other := ole1("Package", []byte("data"))
	equation := ole1("Equation.3", cfbtest.Compound(map[string][]byte{"Equation Native": {1, 2, 3}}))
	for _, icon := range []bool{false, true} {
		look := emf(nil, false, "label")
		if icon {
			look = emfIcon("label")
		}
		src := wrap(`\pard a` + object(book, emfPict("", look)) + object(equation, emfPict("", emf(nil, false, "x"))) +
			object(other, emfPict("", emf(nil, true, "damaged"))) + `\par`)
		reads := func(want string) gofastcore.ChildReadsFunc {
			return func(name, mime string, r io.ReaderAt, size int64) bool { return strings.HasSuffix(name, want) }
		}
		child := collect(new([]handed))
		const first, rest, last = "1 pict-1 image/emf child 1\n", "1 \"label\" of pict-1\n", "1 pict-2 image/emf\n1 \"x\" of pict-2\n1 pict-3 image/emf child 2"
		const damaged = "\n1 \"damaged\" of pict-3"
		kept := ""
		if icon {
			kept = rest
		}
		for _, c := range []struct {
			opts   gofastcore.Options
			want   string
			unread string
		}{
			{gofastcore.Options{Child: child, ChildReads: reads(".xls")}, first + kept + last + damaged, "1 damaged drawing (WMF or EMF), 1 equation"},
			{gofastcore.Options{Child: child, ChildReads: reads("")}, first + kept + last, "1 equation"},
			{gofastcore.Options{Child: child}, first + rest + last + damaged, "1 damaged drawing (WMF or EMF), 1 equation"},
			{gofastcore.Options{ChildReads: reads("")}, first + rest + last + damaged, "1 damaged drawing (WMF or EMF), 1 equation"},
			{gofastcore.Options{Child: child, ChildReads: reads(""), Images: gofastcore.ImagesNone}, kept + "1 \"x\" of pict-2", "1 equation"},
		} {
			doc := extract(t, src, &c.opts)
			if got := drawnLines(doc); got != c.want {
				t.Errorf("%s\nwant:\n%s", got, c.want)
			}
			if w, _ := warningOf(doc.Parts[0].Warnings, gofastcore.WarnInputUnreadContent); w != c.unread {
				t.Errorf("%q, want %q", w, c.unread)
			}
		}
	}
}

// TestDrawingLimits: the text drawn in pictures is taken from the text the
// document may hold, and the pictures from what it may decode. The document
// is the same with any number of workers.
func TestDrawingLimits(t *testing.T) {
	var body strings.Builder
	for i := range 40 {
		body.WriteString(`\pard text ` + emfPict("", emf(nil, false, fmt.Sprintf("drawing %d %s", i, strings.Repeat("label ", 100)))) + `\par`)
	}
	src := wrap(body.String())
	for _, c := range []struct {
		limits  gofastcore.Limits
		mode    gofastcore.ImageMode
		message string
	}{
		{gofastcore.Limits{MaxTextBytes: 24 << 10}, gofastcore.ImagesNone, " drawings (WMF or EMF) is left out"},
		{gofastcore.Limits{MaxTextBytes: 32 << 10}, gofastcore.ImagesData, " drawings (WMF or EMF) is left out"},
		{gofastcore.Limits{MaxDecodedBytes: 20 << 10}, gofastcore.ImagesNone, "the text drawn in pictures past it is not read, and"},
		{gofastcore.Limits{MaxDecodedBytes: 20 << 10}, gofastcore.ImagesMeta, "the text drawn in pictures past it is not read, and"},
		{gofastcore.Limits{MaxDecodedBytes: 20 << 10}, gofastcore.ImagesData, "pictures past it have no data, the text drawn in them is not read, and"},
	} {
		var first []byte
		for _, workers := range []int{1, 2, 8} {
			doc := extract(t, src, &gofastcore.Options{Images: c.mode, Workers: workers, Limits: c.limits})
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
				if n := strings.Count(drawnLines(doc), "drawing"); n < 5 || n > 35 || !strings.Contains(string(js), c.message) || strings.Count(string(js), `"text":"text"`) != 40 {
					t.Errorf("%+v, images %v: the text of %d drawings is given, %v", c.limits, c.mode, n, doc.Parts[0].Warnings)
				}
			}
			if !bytes.Equal(js, first) {
				t.Errorf("%+v, images %v: %d workers give another document", c.limits, c.mode, workers)
			}
		}
	}
}

// TestDrawingOfHTML: the pictures of a body that is given as the HTML the
// document encapsulates are not read.
func TestDrawingOfHTML(t *testing.T) {
	src := `{\rtf1\ansi\fromhtml1 {\*\htmltag64 <p>}\htmlrtf ` + emfPict("", emf(nil, true, "label")) + `\htmlrtf0 text{\*\htmltag72 </p>}}`
	doc := extract(t, src, &gofastcore.Options{Child: func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		d := gofastcore.New("html")
		p := gofastcore.Part{Kind: gofastcore.PartBody, Number: 1, Blocks: []gofastcore.Block{{Kind: gofastcore.KindParagraph, Text: "text"}}}
		p.Finish()
		d.Parts = append(d.Parts, p)
		return d, nil
	}})
	if _, ok := warningOf(doc.Parts[0].Warnings, gofastcore.WarnInputUnreadContent); ok || len(blocks(doc)) != 0 {
		t.Errorf("%s", dump(doc))
	}
}

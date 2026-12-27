// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestAltTextWithImagesNone checks go-fast-core's rule for ImagesNone:
// where the library, with images on, gives an image block with
// alternative text, it gives with ImagesNone a note of type attribute
// with that text, at the picture's location, once, with the format's own
// name for the text, wzDescription, in Attrs["attribute"]; a picture
// with no alternative text gives nothing; and with images on the output
// is as it was. The text is the picture's own (wzDescription in its
// \picprop), else its shape's.
func TestAltTextWithImagesNone(t *testing.T) {
	const png = "89504e470d0a1a0a0000000d49484452000000100000000808060000001f15c489"
	desc := func(alt string) string { return `{\sp{\sn wzDescription}{\sv ` + alt + `}}` }
	pict := func(alt string) string {
		prop := ""
		if alt != "" {
			prop = `{\*\picprop` + desc(alt) + `}`
		}
		return `{\pict` + prop + `\pngblip\picw16\pich8 ` + png + `}`
	}
	shape := func(props, pictAlt string) string {
		return `{\shp{\*\shpinst{\sp{\sn pib}{\sv ` + pict(pictAlt) + `}}` + props + `}}`
	}
	type want struct {
		alt     string // the alternative text; "" for none
		group   string // the group the block's location is
		display gofastcore.Display
	}
	for _, c := range []struct {
		name, body string
		want       []want
	}{
		{"a picture's own", `\pard A ` + pict("A red dot") + ` B\par`, []want{{"A red dot", pict("A red dot"), 0}}},
		{"no alternative text", `\pard A ` + pict("") + ` B\par`, []want{{"", pict(""), 0}}},
		{"only white space", `\pard A ` + pict("  ") + ` B\par`, []want{{"", pict("  "), 0}}},
		{"two pictures", `\pard A ` + pict("One") + pict("") + pict("Three") + ` B\par`,
			[]want{{"One", pict("One"), 0}, {"", pict(""), 0}, {"Three", pict("Three"), 0}}},
		{"the shape's", `\pard A` + shape(desc("Logo"), "") + ` B\par`, []want{{"Logo", pict(""), 0}}},
		{"the shape's after its picture's own", `\pard A` + shape(desc("Logo"), "Own") + ` B\par`, []want{{"Own", pict("Own"), 0}}},
		{"a shape's picture with none", `\pard A` + shape("", "") + ` B\par`, []want{{"", pict(""), 0}}},
		{"a hidden shape", `\pard A` + shape(desc("Logo")+`{\sp{\sn fHidden}{\sv 1}}`, "") + ` B\par`, []want{{"Logo", pict(""), gofastcore.DisplayHidden}}},
		{"in a table cell", `\trowd\cellx3000\pard\intbl A ` + pict("In a cell") + `\cell\row`, []want{{"In a cell", pict("In a cell"), 0}}},
		{"a shape with a description and no picture", `\pard A{\shp{\*\shpinst` + desc("No picture") + `}} B\par`, nil},
	} {
		src := wrap(c.body)
		on := blocks(extract(t, src, nil))
		none := blocks(extract(t, src, &gofastcore.Options{Images: gofastcore.ImagesNone}))
		// With images on: an image block for each picture, with its
		// alternative text, as before.
		var images []gofastcore.Block
		for _, b := range on {
			if b.Kind == gofastcore.KindImage {
				images = append(images, b)
			}
			if b.Kind == gofastcore.KindNote {
				t.Errorf("%s: a note with images on: %+v", c.name, b)
			}
		}
		if len(images) != len(c.want) {
			t.Errorf("%s: %d image blocks with images on, want %d", c.name, len(images), len(c.want))
			continue
		}
		// With ImagesNone: the blocks that are not images, the same, and
		// in the place of each image with alternative text its note.
		var wantNone []gofastcore.Block
		i := 0
		for _, b := range on {
			if b.Kind != gofastcore.KindImage {
				wantNone = append(wantNone, b)
				continue
			}
			w := c.want[i]
			i++
			if b.Text != w.alt || b.Display != w.display {
				t.Errorf("%s: image %d has text %q, display %v, want %q, %v", c.name, i, b.Text, b.Display, w.alt, w.display)
			}
			if l := b.Loc; src[l.Offset:l.Offset+l.Length] != w.group {
				t.Errorf("%s: image %d is at %+v, want its group", c.name, i, l)
			}
			if w.alt == "" {
				continue
			}
			wantNone = append(wantNone, gofastcore.Block{Kind: gofastcore.KindNote, Text: w.alt, Loc: b.Loc, Display: w.display,
				Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, "attribute": "wzDescription"}})
		}
		if len(none) != len(wantNone) {
			t.Errorf("%s: %d blocks with ImagesNone, want %d: %+v", c.name, len(none), len(wantNone), none)
			continue
		}
		for k, b := range none {
			w := wantNone[k]
			if b.Kind != w.Kind || b.Text != w.Text || b.Loc != w.Loc || b.Display != w.Display || b.Image != nil ||
				len(b.Attrs) != len(w.Attrs) || b.Attrs["attribute"] != w.Attrs["attribute"] || b.Attrs[gofastcore.AttrNoteType] != w.Attrs[gofastcore.AttrNoteType] {
				t.Errorf("%s: block %d with ImagesNone is %s %q %+v %v %v, want %s %q %+v %v %v", c.name, k,
					b.Kind, b.Text, b.Loc, b.Display, b.Attrs, w.Kind, w.Text, w.Loc, w.Display, w.Attrs)
			}
		}
	}
}

// TestAltTextNoteOrder checks where the note stands with other content
// of its object: before the text of its shape's text box and before the
// WordArt text its picture draws, where the image block stands with
// images on (core's rule for authors 10).
func TestAltTextNoteOrder(t *testing.T) {
	order := func(body string, images gofastcore.ImageMode) string {
		var got []string
		for _, b := range blocks(extract(t, wrap(body), &gofastcore.Options{Images: images})) {
			got = append(got, b.Kind.String()+":"+b.Text)
		}
		return strings.Join(got, " ")
	}
	box := `\pard X{\shp{\*\shpinst{\shptxt Caption\par}{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Logo}}}}\par`
	art := `\pard Title: {\pict{\*\picprop{\sp{\sn wzDescription}{\sv A banner}}{\sp{\sn gtextUNICODE}{\sv Summer 2025}}}\wmetafile8 0100}\par`
	for _, c := range []struct{ name, body, on, none string }{
		{"text box", box, "paragraph:X image:Logo paragraph:Caption", "paragraph:X note:Logo paragraph:Caption"},
		{"WordArt", art, "paragraph:Title: image:A banner paragraph:Summer 2025", "paragraph:Title: note:A banner paragraph:Summer 2025"},
	} {
		if got := order(c.body, gofastcore.ImagesMeta); got != c.on {
			t.Errorf("%s, images on:\n got %s\nwant %s", c.name, got, c.on)
		}
		if got := order(c.body, gofastcore.ImagesNone); got != c.none {
			t.Errorf("%s, ImagesNone:\n got %s\nwant %s", c.name, got, c.none)
		}
	}
}

// TestAltTextNoteCut checks that a description cut at its bound is
// reported with ImagesNone as it is with images on.
func TestAltTextNoteCut(t *testing.T) {
	src := wrap(`\pard A{\pict{\*\picprop{\sp{\sn wzDescription}{\sv ` + strings.Repeat("d", 70_000) + `}}}\pngblip 89504e47}\par`)
	for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
		doc := extract(t, src, &gofastcore.Options{Images: images})
		wantCut(t, "body", doc.Parts[0].Warnings, "picture and shape descriptions (wzDescription) are cut at 65536 bytes: 1 cut")
		if bs := blocks(doc); len(bs) != 2 || len(bs[1].Text) != 65536 {
			t.Errorf("%v: %d blocks", images, len(bs))
		}
	}
}

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// placeDisplay reads the document with the word MARK in the place of "@"
// in body and gives the reason on the word: a span's over it, a table
// region's, or the whole block's. It says what text carries at a place.
func placeDisplay(t *testing.T, doc func(string) string, name, body string) gofastcore.Display {
	t.Helper()
	for _, b := range blocks(extract(t, doc(strings.Replace(body, "@", "MARK", 1)), nil)) {
		texts := []string{b.Text}
		if b.Table != nil {
			texts = b.Table.Rows[0]
		}
		for _, text := range texts {
			i := strings.Index(text, "MARK")
			if i < 0 {
				continue
			}
			if b.Table != nil && len(b.Table.Display) > 0 {
				return b.Table.Display[0].Display
			}
			for _, sp := range b.Spans {
				if sp.Display != 0 && sp.Start <= i && sp.End >= i+4 {
					return sp.Display
				}
			}
			return b.DisplayWhole()
		}
	}
	t.Fatalf("%s: no MARK", name)
	return 0
}

// TestShapeDisplayAsText checks that what a shape itself gives carries
// the reason text carries where the shape is anchored (\v on the run, or
// set by a paragraph or character style), with a picture or without one:
// its WordArt text, the break of a horizontal line, its picture and,
// with ImagesNone, the note of the picture's alternative text; the same
// for the shapes of a group anchored there. Each place is read with a
// word in it, which says what text carries there, then with each shape,
// images on and ImagesNone.
func TestShapeDisplayAsText(t *testing.T) {
	const (
		art   = `{\shp{\*\shpinst{\sp{\sn gtextUNICODE}{\sv Own}}}}`
		rule  = `{\shp{\*\shpinst{\sp{\sn fHorizRule}{\sv 1}}{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}}}`
		pict  = `{\shp{\*\shpinst{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Own}}}}`
		group = `{\shpgrp{\*\shpinst{\shp{\*\shpinst{\sp{\sn gtextUNICODE}{\sv Own}}}}{\shp{\*\shpinst{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Own}}}}}}`
	)
	styles := `{\stylesheet{\s5\v Hidden;}{\s6\sbasedon5 Based;}{\*\cs7\v Secret;}}`
	doc := func(body string) string {
		return `{\rtf1\ansi\deff0{\fonttbl{\f0 Times;}}` + styles + body + `}`
	}
	hidden := gofastcore.DisplayHidden
	for _, c := range []struct {
		name, body string
		want       gofastcore.Display
	}{
		{"shown", `\pard a @ b\par`, 0},
		{"hidden group", `\pard a {\v @} b\par`, hidden},
		{"hidden run", `\pard a \v @\v0  b\par`, hidden},
		{"hidden paragraph", `\pard\v a @ b\par`, hidden},
		{"hidden ended", `\pard a {\v x\v0 @} b\par`, 0},
		{"hidden ended by plain", `\pard a {\v x\plain @} b\par`, 0},
		{"paragraph style", `\pard\plain\s5 a @ b\par`, hidden},
		{"style based on a hidden one", `\pard\plain\s6 a @ b\par`, hidden},
		{"paragraph style, shown again", `\pard\plain\s5 a \v0 @ b\par`, 0},
		{"character style", `\pard a {\cs7 @} b\par`, hidden},
		{"hidden in a table cell", `\trowd\cellx3000\pard\intbl {\v @}\cell\row`, hidden},
		{"shown in a table cell", `\trowd\cellx3000\pard\intbl a @\cell\row`, 0},
		{"hidden in a footnote", `\pard a{\footnote\pard n {\v @}\par} b\par`, hidden},
		{"hidden in a shown header", `{\header\pard h {\v @}\par}\pard b\par`, hidden},
		{"shown in a shown header", `{\header\pard h @\par}\pard b\par`, 0},
		{"deleted", `\pard a {\deleted @} b\par`, 0},
	} {
		if got := placeDisplay(t, doc, c.name, c.body); got != c.want {
			t.Errorf("%s: text there carries %q, want %q", c.name, got, c.want)
			continue
		}
		for _, shape := range []struct {
			what, src string
			n         [2]int // blocks of the shape with images on, with ImagesNone
		}{
			{"WordArt shape", art, [2]int{1, 1}},
			{"horizontal line shape", rule, [2]int{1, 1}},
			{"picture shape", pict, [2]int{1, 1}},
			{"group", group, [2]int{2, 2}},
		} {
			src := doc(strings.Replace(c.body, "@", shape.src, 1))
			for k, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
				n := 0
				for _, b := range blocks(extract(t, src, &gofastcore.Options{Images: images})) {
					// The shape's blocks: its break, and those with its
					// text, which in a footnote is a line of the note.
					got := b.Display
					switch i := strings.Index(b.Text, "Own"); {
					case b.Kind == gofastcore.KindThematicBreak:
					case i < 0:
						continue
					case b.Text != "Own":
						got = b.DisplayWhole()
						for _, sp := range b.Spans {
							if sp.Display != 0 && sp.Start <= i && sp.End >= i+3 {
								got = sp.Display
							}
						}
					}
					n += strings.Count(b.Text, "Own")
					if b.Kind == gofastcore.KindThematicBreak {
						n++
					}
					if got != c.want {
						t.Errorf("%s, %s, images %v: %s carries %q, want %q, as text there", c.name, shape.what, images, b.Kind, got, c.want)
					}
				}
				if n != shape.n[k] {
					t.Errorf("%s, %s, images %v: %d blocks of the shape, want %d: %s", c.name, shape.what, images, n, shape.n[k], dump(extract(t, src, &gofastcore.Options{Images: images})))
				}
			}
		}
	}
}

// TestShapeDisplayAndTextBox checks how the anchor and the text box
// combine: what the shape itself gives goes by the text where it is
// anchored, and the text of its text box by its own character
// properties, which are the anchor's until the box changes them. A shape
// the file declares hidden itself (fHidden) hides both, as before.
func TestShapeDisplayAndTextBox(t *testing.T) {
	shape := func(props, box string) string {
		return `{\shp{\*\shpinst{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Own}}` + props + `{\shptxt ` + box + ` Box\par}}}`
	}
	const fHidden = `{\sp{\sn fHidden}{\sv 1}}`
	hidden := gofastcore.DisplayHidden
	for _, c := range []struct {
		name, body string
		own, box   gofastcore.Display
	}{
		{"anchor shown", `\pard a` + shape("", "") + `\par`, 0, 0},
		{"anchor hidden, box as the anchor", `\pard a{\v ` + shape("", "") + `}\par`, hidden, hidden},
		{"anchor hidden, box reset by plain", `\pard a{\v ` + shape("", `\pard\plain`) + `}\par`, hidden, 0},
		{"anchor hidden, box shown by v0", `\pard a{\v ` + shape("", `\v0`) + `}\par`, hidden, 0},
		{"anchor shown, box hidden", `\pard a` + shape("", `\v`) + `\par`, 0, hidden},
		{"fHidden, anchor shown", `\pard a` + shape(fHidden, `\pard\plain`) + `\par`, hidden, hidden},
		{"fHidden, anchor hidden, box reset", `\pard a{\v ` + shape(fHidden, `\pard\plain`) + `}\par`, hidden, hidden},
	} {
		for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
			var own, box *gofastcore.Block
			bs := blocks(extract(t, wrap(c.body), &gofastcore.Options{Images: images}))
			for i := range bs {
				switch bs[i].Text {
				case "Own":
					own = &bs[i]
				case "Box":
					box = &bs[i]
				}
			}
			if own == nil || box == nil {
				t.Errorf("%s, images %v: blocks missing", c.name, images)
				continue
			}
			if own.Display != c.own || box.DisplayWhole() != c.box {
				t.Errorf("%s, images %v: the shape's %s carries %q and its text box %q, want %q and %q", c.name, images, own.Kind, own.Display, box.DisplayWhole(), c.own, c.box)
			}
		}
	}
}

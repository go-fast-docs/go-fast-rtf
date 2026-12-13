package gofastrtf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestPictureDisplayAsText checks that a picture standing where the file
// declares text hidden (\v, on the run, or set by a paragraph or character
// style) carries the reason text there carries, and none where text there
// carries none: its image block with images on, and with ImagesNone the
// note of its alternative text. Each case is read three times: with a
// word where the picture is to stand, which says what text carries there,
// then with the picture, images on and ImagesNone.
func TestPictureDisplayAsText(t *testing.T) {
	const pict = `{\pict{\*\picprop{\sp{\sn wzDescription}{\sv Alt}}}\pngblip 89504e47}`
	const shape = `{\shp{\*\shpinst{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv Alt}}}}`
	styles := `{\stylesheet{\s5\v Hidden;}{\s6\sbasedon5 Based;}{\*\cs7\v Secret;}}`
	doc := func(body string) string {
		return `{\rtf1\ansi\deff0{\fonttbl{\f0 Times;}}` + styles + body + `}`
	}
	// textDisplay reads the document with the word MARK at the place and
	// gives the reason on it: a span's over it, or the whole block's.
	textDisplay := func(name, body string) gofastcore.Display {
		for _, b := range blocks(extract(t, doc(strings.Replace(body, "@", "MARK", 1)), nil)) {
			b := b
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
	for _, c := range []struct {
		name, body string
		want       gofastcore.Display
	}{
		{"shown", `\pard a @ b\par`, 0},
		{"hidden group", `\pard a {\v @} b\par`, gofastcore.DisplayHidden},
		{"hidden run", `\pard a \v @\v0  b\par`, gofastcore.DisplayHidden},
		{"hidden paragraph", `\pard\v a @ b\par`, gofastcore.DisplayHidden},
		{"hidden ended", `\pard a {\v x\v0 @} b\par`, 0},
		{"hidden ended by plain", `\pard a {\v x\plain @} b\par`, 0},
		{"paragraph style", `\pard\plain\s5 a @ b\par`, gofastcore.DisplayHidden},
		{"style based on a hidden one", `\pard\plain\s6 a @ b\par`, gofastcore.DisplayHidden},
		{"paragraph style, shown again", `\pard\plain\s5 a \v0 @ b\par`, 0},
		{"character style", `\pard a {\cs7 @} b\par`, gofastcore.DisplayHidden},
		{"hidden in a table cell", `\trowd\cellx3000\pard\intbl {\v @}\cell\row`, gofastcore.DisplayHidden},
		{"shown in a table cell", `\trowd\cellx3000\pard\intbl a @\cell\row`, 0},
		{"hidden in a footnote", `\pard a{\footnote\pard n {\v @}\par} b\par`, gofastcore.DisplayHidden},
		{"hidden in a shown header", `{\header\pard h {\v @}\par}\pard b\par`, gofastcore.DisplayHidden},
		// Deleted text is not text the file declares hidden: it is a
		// deletion note, with no reason, and a picture there has none.
		{"deleted", `\pard a {\deleted @} b\par`, 0},
	} {
		if got := textDisplay(c.name, c.body); got != c.want {
			t.Errorf("%s: text there carries %q, want %q", c.name, got, c.want)
			continue
		}
		for _, picture := range []struct{ what, src string }{{"picture", pict}, {"shape's picture", shape}} {
			src := doc(strings.Replace(c.body, "@", picture.src, 1))
			for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
				n := 0
				kind := gofastcore.KindImage
				if images == gofastcore.ImagesNone {
					kind = gofastcore.KindNote
				}
				for _, b := range blocks(extract(t, src, &gofastcore.Options{Images: images})) {
					if b.Kind != kind || b.Text != "Alt" {
						continue
					}
					n++
					if b.Display != c.want {
						t.Errorf("%s, %s, images %v: %s carries %q, want %q, as text there", c.name, picture.what, images, b.Kind, b.Display, c.want)
					}
				}
				if n != 1 {
					t.Errorf("%s, %s, images %v: %d blocks of the picture: %s", c.name, picture.what, images, n, dump(extract(t, src, &gofastcore.Options{Images: images})))
				}
			}
		}
	}
}

// TestPictureDisplayOtherBlocks checks the other blocks a picture gives,
// the WordArt text it draws and the break of a horizontal line: they
// carry the reason of text where the picture stands, as its image block.
func TestPictureDisplayOtherBlocks(t *testing.T) {
	art := `{\pict{\*\picprop{\sp{\sn gtextUNICODE}{\sv Summer}}}\wmetafile8 0100}`
	rule := `{\pict{\*\picprop{\sp{\sn fHorizRule}{\sv 1}}}\wmetafile8 0100}`
	for _, c := range []struct {
		name, body string
		kind       gofastcore.Kind
		want       gofastcore.Display
	}{
		{"WordArt, hidden", `\pard a{\v ` + art + `}\par`, gofastcore.KindParagraph, gofastcore.DisplayHidden},
		{"WordArt, shown", `\pard a` + art + `\par`, gofastcore.KindParagraph, 0},
		{"horizontal line, hidden", `\pard a{\v ` + rule + `}\par`, gofastcore.KindThematicBreak, gofastcore.DisplayHidden},
		{"horizontal line, shown", `\pard a` + rule + `\par`, gofastcore.KindThematicBreak, 0},
	} {
		for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
			bs := blocks(extract(t, wrap(c.body), &gofastcore.Options{Images: images}))
			last := bs[len(bs)-1]
			if last.Kind != c.kind || last.Display != c.want {
				t.Errorf("%s, images %v: %s %q carries %q, want %s with %q", c.name, images, last.Kind, last.Text, last.Display, c.kind, c.want)
			}
			if c.kind == gofastcore.KindParagraph && images == gofastcore.ImagesMeta && bs[len(bs)-2].Display != c.want {
				t.Errorf("%s: the image carries %q", c.name, bs[len(bs)-2].Display)
			}
		}
	}
}

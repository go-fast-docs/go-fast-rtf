package gofastrtf

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// grid is a picture as the letters of its pixels, a string a row.
type grid []string

// png writes the grid as a PNG: a letter is a shade.
func (g grid) png(t testing.TB) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, len(g[0]), len(g)))
	for y, row := range g {
		for x := range row {
			img.SetGray(x, y, color.Gray{row[x]})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// readGrid reads a grid back from the data of a picture.
func readGrid(t testing.TB, data []byte) string {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var rows grid
	for y := range img.Bounds().Dy() {
		row := ""
		for x := range img.Bounds().Dx() {
			row += string(rune(color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y))
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "/")
}

// images returns the images of a document.
func images(doc *gofastcore.Document) (out []*gofastcore.Image) {
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			if img := doc.Parts[i].Blocks[j].Image; img != nil {
				out = append(out, img)
			}
		}
	}
	return out
}

// TestPictureCropped: the data of a picture that the document crops, in
// the line of the text or as a shape's, is the part it shows, and the
// image says what is cut off and how large the picture is whole.
func TestPictureCropped(t *testing.T) {
	stored := grid{"abcd", "efgh"}.png(t)
	const whole = `\picw400\pich200\picwgoal1000\pichgoal500`
	says := func(l, t, r, b float64) *gofastcore.ImageCrop {
		return &gofastcore.ImageCrop{Left: l, Top: t, Right: r, Bottom: b, Width: 4, Height: 2}
	}
	for _, c := range []struct {
		crop, suffix, shown string
		says                *gofastcore.ImageCrop
	}{
		{whole + `\piccropl250\piccropr0\piccropt0\piccropb250`, "-crop1-0-3-1", "bcd", says(0.25, 0, 0, 0.5)},
		{whole + `\piccropr500\piccropt250`, "-crop0-1-2-1", "ef", says(0, 0.5, 0.5, 0)},
		// A border is not added, and not said; 65036 is how some writers
		// give -500.
		{whole + `\piccropl-500\piccropt65036\piccropr250`, "-crop0-0-3-2", "abc/efg", says(0, 0, 0.25, 0)},
		{whole + `\piccropl-500\piccropr65505`, "", "", nil},
		// Less than half a pixel, and a picture whose size is not said.
		{whole + `\piccropl100`, "", "", nil},
		{`\picw400\pich200\piccropl250`, "", "", nil},
		// Nothing is left.
		{whole + `\piccropl500\piccropr500`, "", "", says(0.5, 0, 0.5, 0)},
	} {
		pict := `{\pict` + c.crop + `\pngblip ` + hex.EncodeToString(stored) + `}`
		for _, src := range []string{
			`\pard a ` + pict + ` b\par`,
			`\pard a {\shp{\*\shpinst{\sp{\sn pib}{\sv ` + pict + `}}{\sp{\sn wzDescription}{\sv Alt}}}} b\par`,
		} {
			doc := extract(t, wrap(src), &gofastcore.Options{Images: gofastcore.ImagesData})
			with, without := images(doc), images(extract(t, wrap(src), nil))
			if len(with) != 1 || len(without) != 1 {
				t.Fatalf("%s: %d and %d images", c.crop, len(with), len(without))
			}
			img, m, want := with[0], without[0], c.shown
			if want == "" {
				want = "abcd/efgh"
			}
			if img.ID != "pict-1"+c.suffix || fmt.Sprint(img.Width, img.Height) != fmt.Sprint(strings.Index(want+"/", "/"), strings.Count(want, "/")+1) || !reflect.DeepEqual(img.Crop, c.says) {
				t.Errorf("%s: %s %dx%d, crop %+v", c.crop, img.ID, img.Width, img.Height, img.Crop)
			}
			if m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil || !reflect.DeepEqual(m.Crop, c.says) {
				t.Errorf("%s: without data %+v", c.crop, m)
			}
			if c.suffix == "" && !bytes.Equal(img.Data, stored) {
				t.Errorf("%s: other bytes than those of the file", c.crop)
			} else if got := readGrid(t, img.Data); got != want {
				t.Errorf("%s: %s, want %s", c.crop, got, want)
			}
			if said := doc.Parts[0].Has(gofastcore.WarnImageAsStored); said != (c.says != nil && c.suffix == "") {
				t.Errorf("%s: warnings %v", c.crop, doc.Parts[0].Warnings)
			}
		}
	}
	// A metafile is not decoded here: it is whole, and the part says so.
	doc := extract(t, wrap(`\pard {\pict`+whole+`\piccropl250\wmetafile8 d7cdc69a}\par`), &gofastcore.Options{Images: gofastcore.ImagesData})
	got := images(doc)
	if len(got) != 1 || got[0].ID != "pict-1" || len(got[0].Data) != 4 || !reflect.DeepEqual(got[0].Crop, &gofastcore.ImageCrop{Left: 0.25}) {
		t.Errorf("a metafile: %+v", got)
	}
	const want = "the data of 1 image is not as the document shows it: the document crops it, so that its data holds more than the document shows, and its format is not decoded here: image/wmf"
	said := ""
	for _, w := range doc.Parts[0].Warnings {
		if w.Code == gofastcore.WarnImageAsStored {
			said = w.Message
		}
	}
	if said != want {
		t.Errorf("a metafile: %q", said)
	}
}

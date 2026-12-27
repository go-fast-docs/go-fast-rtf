// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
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
// the line of the text or as a shape's, is the whole picture, as the file
// holds it, and the image says what is cut off and how large the picture
// is whole.
func TestPictureCropped(t *testing.T) {
	stored := grid{"abcd", "efgh"}.png(t)
	const whole = `\picw400\pich200\picwgoal1000\pichgoal500`
	says := func(l, t, r, b float64) *gofastcore.ImageCrop {
		return &gofastcore.ImageCrop{Left: l, Top: t, Right: r, Bottom: b, Width: 4, Height: 2}
	}
	for _, c := range []struct {
		crop string
		says *gofastcore.ImageCrop
	}{
		{whole + `\piccropl250\piccropr0\piccropt0\piccropb250`, says(0.25, 0, 0, 0.5)},
		{whole + `\piccropr500\piccropt250`, says(0, 0.5, 0.5, 0)},
		// A border is not added, and not said; 65036 is how some writers
		// give -500.
		{whole + `\piccropl-500\piccropt65036\piccropr250`, says(0, 0, 0.25, 0)},
		{whole + `\piccropl-500\piccropr65505`, nil},
		// Less than half a pixel, and a picture whose size is not said.
		{whole + `\piccropl100`, nil},
		{`\picw400\pich200\piccropl250`, nil},
		// Nothing is left.
		{whole + `\piccropl500\piccropr500`, says(0.5, 0, 0.5, 0)},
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
			img, m := with[0], without[0]
			if img.ID != "pict-1" || img.Width != 4 || img.Height != 2 || !reflect.DeepEqual(img.Crop, c.says) {
				t.Errorf("%s: %s %dx%d, crop %+v", c.crop, img.ID, img.Width, img.Height, img.Crop)
			}
			if m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil || !reflect.DeepEqual(m.Crop, c.says) {
				t.Errorf("%s: without data %+v", c.crop, m)
			}
			if !bytes.Equal(img.Data, stored) {
				t.Errorf("%s: other bytes than those of the file", c.crop)
			}
			if doc.Parts[0].Has(gofastcore.WarnImageAsStored) {
				t.Errorf("%s: warnings %v", c.crop, doc.Parts[0].Warnings)
			}
		}
	}
	// A metafile is not decoded here: it is given whole, and no warning
	// says that its data is not as shown, for nothing is made of it.
	doc := extract(t, wrap(`\pard {\pict`+whole+`\piccropl250\wmetafile8 d7cdc69a}\par`), &gofastcore.Options{Images: gofastcore.ImagesData})
	got := images(doc)
	if len(got) != 1 || got[0].ID != "pict-1" || len(got[0].Data) != 4 || !reflect.DeepEqual(got[0].Crop, &gofastcore.ImageCrop{Left: 0.25}) {
		t.Errorf("a metafile: %+v", got)
	}
	if doc.Parts[0].Has(gofastcore.WarnImageAsStored) {
		t.Errorf("a metafile: %v", doc.Parts[0].Warnings)
	}
}

// checkInks checks the images that extract gives of a document that shows
// testdata/cmyk.jpg, a JPEG of four inks: they have the IDs of want, the
// first has an RGB JPEG as its data, and without data they are the same.
func checkInks(t testing.TB, name string, extract func(gofastcore.ImageMode) *gofastcore.Document, want ...string) {
	t.Helper()
	with, without := extract(gofastcore.ImagesData), images(extract(gofastcore.ImagesMeta))
	got := images(with)
	if len(got) != len(want) || len(without) != len(want) {
		t.Fatalf("%s: %d and %d images, want %d", name, len(got), len(without), len(want))
	}
	for i, img := range got {
		if m := without[i]; img.ID != want[i] || m.ID != want[i] || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
			t.Errorf("%s: image %d is %s %dx%d, without data %s %dx%d; want %s", name, i+1, img.ID, img.Width, img.Height, m.ID, m.Width, m.Height, want[i])
		}
		if i > 0 && want[i] == want[0] {
			if img.Data != nil {
				t.Errorf("%s: image %d has its data again", name, i+1)
			}
			continue
		}
		cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "jpeg" || cfg.ColorModel != color.YCbCrModel || cfg.Width != img.Width || cfg.Height != img.Height {
			t.Errorf("%s: image %d is a %s of %dx%d, %v", name, i+1, format, cfg.Width, cfg.Height, err)
		}
	}
	for _, p := range with.Parts {
		if p.Has(gofastcore.WarnImageAsStored) {
			t.Errorf("%s: %v", name, p.Warnings)
		}
	}
}

// inks returns testdata/cmyk.jpg, which go-fast-core's
// picture/testdata/make.py makes: 23 wide and 17 high.
func inks(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/cmyk.jpg")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// jpegComment returns a JPEG of the same pixels as data, with text put in
// a comment (COM) segment right after its start: other bytes, so another
// picture of the same pixels.
func jpegComment(data []byte, text string) []byte {
	body := append([]byte("\xff\xfe"), byte((len(text)+2)>>8), byte(len(text)+2))
	body = append(body, text...)
	out := make([]byte, 0, len(data)+len(body))
	out = append(out, data[:2]...)
	out = append(out, body...)
	return append(out, data[2:]...)
}

// madeInk reports whether data is a JPEG in the colours of a screen, as a
// made JPEG of four inks is: not the CMYK it is stored as.
func madeInk(data []byte) bool {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	return err == nil && format == "jpeg" && cfg.ColorModel == color.YCbCrModel
}

// madeAsStored counts, of a document's images, those whose data is a made
// RGB JPEG and those given as they are stored (data that is not an RGB
// JPEG), and its limit.exceeded warnings.
func madeAsStored(doc *gofastcore.Document) (made, asStored, limited int) {
	for _, img := range images(doc) {
		if img.Data == nil {
			continue
		}
		if madeInk(img.Data) {
			made++
		} else {
			asStored++
		}
	}
	for _, p := range doc.Parts {
		for _, w := range p.Warnings {
			if w.Code == gofastcore.WarnLimitExceeded {
				limited++
			}
		}
	}
	return
}

// TestPictureAnyWorkers: many pictures of one part are the same, each with
// its data in the same block, and so are the warnings, for any number of
// workers and under any limit. The pictures are JPEGs of four inks, so
// that they are made (given as an RGB JPEG): five of them, of which the
// fifth is damaged. Under the four limits 16, 15, 12 and 8 are made and
// 4, 3, 3 and 2 are given as they are stored, with a limit.exceeded for
// each but the first.
func TestPictureAnyWorkers(t *testing.T) {
	data := inks(t)
	stored := make([][]byte, 5)
	for i := range stored {
		stored[i] = jpegComment(data, fmt.Sprintf("go-fast-rtf picture %d", i))
	}
	stored[4] = stored[4][:len(stored[4])-30]
	var body strings.Builder
	for i := range 20 {
		fmt.Fprintf(&body, `\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500\jpegblip %x}\par`+"\n", stored[i%5])
	}
	file := wrap(body.String())
	for _, c := range []struct {
		limit               int64
		made, asStored, lim int
	}{
		{0, 16, 4, 0},
		{18_000, 15, 3, 1},
		{15_000, 12, 3, 1},
		{10_000, 8, 2, 1},
	} {
		var first []byte
		var made, asStored, lim int
		for _, workers := range []int{1, 2, 7} {
			doc := extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: c.limit}})
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
				made, asStored, lim = madeAsStored(doc)
			} else if !bytes.Equal(first, js) {
				t.Errorf("limit %d: %d workers give another document", c.limit, workers)
			}
			if c.limit == 0 && len(images(doc)) != 20 {
				t.Errorf("%d images", len(images(doc)))
			}
		}
		if made != c.made || asStored != c.asStored || lim != c.lim {
			t.Errorf("limit %d: %d made, %d as stored, %d limit.exceeded; want %d, %d, %d", c.limit, made, asStored, lim, c.made, c.asStored, c.lim)
		}
	}
}

// TestPictureInLastPart: a JPEG of four inks in the last (only) part,
// which is still being made when all is read, is there as a made RGB JPEG
// of the same size as the stored picture, with one and with four workers.
func TestPictureInLastPart(t *testing.T) {
	data := inks(t)
	file := wrap(fmt.Sprintf(`\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500\jpegblip %x}\par`, data))
	for _, workers := range []int{1, 4} {
		got := images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}))
		if len(got) != 1 || got[0].Data == nil {
			t.Fatalf("%d workers: %d images", workers, len(got))
		}
		img := got[0]
		cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "jpeg" || cfg.ColorModel != color.YCbCrModel || cfg.Width != img.Width || cfg.Height != img.Height {
			t.Errorf("%d workers: a %s of %dx%d, not the stored %dx%d (%v)", workers, format, cfg.Width, cfg.Height, img.Width, img.Height, err)
		}
	}
}

// TestPictureNames: a name this library gives, pict-N, cannot end like the
// pixels or the position of a picture, so that none has "-r0" after it
// and no two pictures have one name.
func TestPictureNames(t *testing.T) {
	var body strings.Builder
	for i := range 300 {
		crop := ""
		if i%2 == 1 {
			crop = `\piccropl500`
		}
		fmt.Fprintf(&body, `\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500%s\pngblip %x}\par`+"\n", crop, grid{"abcd", "efgh"}.png(t))
	}
	seen := map[string]bool{}
	for i, img := range images(extract(t, wrap(body.String()), &gofastcore.Options{Images: gofastcore.ImagesMeta})) {
		want := fmt.Sprintf("pict-%d", i+1)
		if img.ID != want || seen[img.ID] {
			t.Errorf("picture %d is %s, want %s", i+1, img.ID, want)
		}
		seen[img.ID] = true
	}
	if len(seen) != 300 {
		t.Errorf("%d names", len(seen))
	}
}

// TestPictureAsShownCancelled: the end of the context while a JPEG of
// four inks is being made ends the reading. The whole reading looks at the
// context nine times; the last six of those are the making of the picture
// (its decoding and writing), so ending 3 and 5 looks before the end is
// within the making.
func TestPictureAsShownCancelled(t *testing.T) {
	data := inks(t)
	file := wrap(fmt.Sprintf(`\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500\jpegblip %x}\par`, data))
	opts := &gofastcore.Options{Images: gofastcore.ImagesData, Workers: 1}
	ctx := &countedContext{Context: t.Context(), after: 1 << 30}
	doc, err := Extract(ctx, strings.NewReader(file), int64(len(file)), opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := images(doc); len(got) != 1 || got[0].Data == nil {
		t.Fatalf("a context that never ends: %d images", len(got))
	} else if !madeInk(got[0].Data) {
		t.Fatalf("a context that never ends: the picture is not made as an RGB JPEG")
	}
	for _, left := range []int64{3, 5} {
		ended := &countedContext{Context: t.Context(), after: ctx.n.Load() - left}
		if _, err := Extract(ended, strings.NewReader(file), int64(len(file)), opts); !errors.Is(err, context.Canceled) {
			t.Errorf("ended %d looks before the end: %v", left, err)
		}
	}
}

// countedContext ends after a number of looks at it (Err).
type countedContext struct {
	context.Context
	n     atomic.Int64
	after int64
}

func (c *countedContext) Err() error {
	if c.n.Add(1) > c.after {
		return context.Canceled
	}
	return nil
}

// TestPictureInks: a JPEG of four inks is given as an RGB JPEG, also where
// the document neither crops nor turns it, with the ID it has as it is
// stored.
func TestPictureInks(t *testing.T) {
	data := inks(t)
	const size = `\picw400\pich200\picwgoal1000\pichgoal500`
	for _, c := range []struct{ crop, id string }{{"", "pict-1"}, {`\piccropl500`, "pict-1"}} {
		file := wrap(`\pard a {\pict` + size + c.crop + `\jpegblip ` + hex.EncodeToString(data) + `} b\par`)
		checkInks(t, c.id, func(m gofastcore.ImageMode) *gofastcore.Document {
			return extract(t, file, &gofastcore.Options{Images: m})
		}, c.id)
	}
}

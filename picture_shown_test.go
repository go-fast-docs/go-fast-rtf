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

// TestPictureAnyWorkers: many pictures of one part are the same, each with
// its data in the same block, and so are the warnings, for any number of
// workers and under any limit.
func TestPictureAnyWorkers(t *testing.T) {
	stored := make([][]byte, 5)
	for i := range stored {
		g := make(grid, 30+10*i)
		for y := range g {
			row := make([]byte, 50)
			for x := range row {
				row[x] = 'a' + byte((x*x*7+y*13+x*y*i)%26)
			}
			g[y] = string(row)
		}
		stored[i] = g.png(t)
	}
	stored[4] = stored[4][:len(stored[4])-30]
	var body strings.Builder
	for i := range 20 {
		fmt.Fprintf(&body, `\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500\piccropl%d\pngblip %x}\par`+"\n", i%4*100, stored[i%5])
	}
	file := wrap(body.String())
	for _, limit := range []int64{0, 60_000, 20_000, 12_000} {
		var first []byte
		for _, workers := range []int{1, 2, 7} {
			doc := extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: limit}})
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
			} else if !bytes.Equal(first, js) {
				t.Errorf("limit %d: %d workers give another document", limit, workers)
			}
			if limit == 0 && len(images(doc)) != 20 {
				t.Errorf("%d images", len(images(doc)))
			}
		}
	}
}

// TestPictureInLastPart: a picture of the last part, which is still
// being made when all is read, is there as the document shows it.
func TestPictureInLastPart(t *testing.T) {
	big := make(grid, 500)
	for y := range big {
		big[y] = strings.Repeat("abcdefg", 100)
	}
	file := wrap(fmt.Sprintf(`\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500\piccropl500\pngblip %x}\par`, big.png(t)))
	for _, workers := range []int{1, 4} {
		got := images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}))
		if len(got) != 1 || got[0].Data == nil {
			t.Fatalf("%d workers: %d images", workers, len(got))
		}
		if rows := strings.Split(readGrid(t, got[0].Data), "/"); len(rows) != 500 || rows[0] != big[0][350:] {
			t.Errorf("%d workers: %d rows of %d", workers, len(rows), len(rows[0]))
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
		if i%2 == 1 {
			want += "-crop2-0-2-2"
		}
		if img.ID != want || seen[img.ID] {
			t.Errorf("picture %d is %s, want %s", i+1, img.ID, want)
		}
		seen[img.ID] = true
	}
	if len(seen) != 300 {
		t.Errorf("%d names", len(seen))
	}
}

// TestPictureAsShownCancelled: the end of the context while a picture is
// cropped ends the reading.
func TestPictureAsShownCancelled(t *testing.T) {
	big := make(grid, 600)
	for y := range big {
		big[y] = strings.Repeat("abcdefgh", 100)
	}
	file := wrap(fmt.Sprintf(`\pard a {\pict\picw400\pich200\picwgoal1000\pichgoal500\piccropl500\pngblip %x}\par`, big.png(t)))
	opts := &gofastcore.Options{Images: gofastcore.ImagesData, Workers: 1}
	ctx := &countedContext{Context: t.Context(), after: 1 << 30}
	if _, err := Extract(ctx, strings.NewReader(file), int64(len(file)), opts); err != nil {
		t.Fatal(err)
	}
	// The last looks are those of the writing of the picture.
	for _, left := range []int64{3, 10} {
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
	for _, c := range []struct{ crop, id string }{{"", "pict-1"}, {`\piccropl500`, "pict-1-crop12-0-11-17"}} {
		file := wrap(`\pard a {\pict` + size + c.crop + `\jpegblip ` + hex.EncodeToString(data) + `} b\par`)
		checkInks(t, c.id, func(m gofastcore.ImageMode) *gofastcore.Document {
			return extract(t, file, &gofastcore.Options{Images: m})
		}, c.id)
	}
}

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// readBlocks reads src and writes each block of its first part as kind and
// text.
func readBlocks(t *testing.T, e Extractor, src string, limit int64) (string, *gofastcore.Document) {
	t.Helper()
	doc, err := e.Extract(context.Background(), strings.NewReader(src), int64(len(src)), &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: limit}})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, b := range blocks(doc) {
		out = append(out, fmt.Sprintf("%v:%s", b.Kind, b.Text))
	}
	return strings.Join(out, "|"), doc
}

// TestDestinationsOfOneGroup reads groups that begin several destinations:
// each stands in the one before it, and all end with the group.
func TestDestinationsOfOneGroup(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"a shape and its text box", `A{\shp\shpinst\shptxt box\par}B\par`, "paragraph:AB|paragraph:box"},
		{"two shapes", `A{\shp\shptxt one\par}{\shp\shptxt two\par}B\par`, "paragraph:AB|paragraph:one|paragraph:two"},
		{"a shape in a footnote", `A{\footnote\shp\shptxt box\par}B\par`, "paragraph:AB|footnote:box"},
		{"two notes", `A{\footnote one\footnote two}B\par`, "paragraph:AB|footnote:one|footnote:two"},
	} {
		if got, _ := readBlocks(t, Extractor{}, `{\rtf1\ansi `+c.src+`}`, 0); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
	// A property of the shape after its text box still finds the shape.
	_, doc := readBlocks(t, Extractor{}, `{\rtf1\ansi A{\shp\shptxt box\par{\sp{\sn fHidden}{\sv 1}}}\par}`, 0)
	if b := blocks(doc); len(b) != 2 || b[1].Display == 0 {
		t.Errorf("the text of a hidden shape is not declared hidden: %+v", b)
	}
}

// TestDestinationsOfOneGroupBounded checks that destinations of one group
// count as groups do against MaxGroupDepth, and that no text is lost past
// it.
func TestDestinationsOfOneGroupBounded(t *testing.T) {
	src := `{\rtf1\ansi A{` + strings.Repeat(`\footnote x`, 50) + `}\par}`
	got, doc := readBlocks(t, Extractor{MaxGroupDepth: 10}, src, 0)
	if n := strings.Count(got, "x"); n != 50 {
		t.Errorf("%d of 50 letters are given: %s", n, got)
	}
	if n := strings.Count(got, "footnote:"); n > 10 {
		t.Errorf("%d notes in one another at a depth of 10", n)
	}
	limited := false
	for _, w := range doc.Parts[0].Warnings {
		limited = limited || w.Code == gofastcore.WarnLimitExceeded
	}
	if !limited {
		t.Error("the bound is reached without limit.exceeded")
	}
}

// TestPictureInNoteInTextBox checks that a picture in a footnote in a text
// box follows the note, and is not taken for the shape's own, which comes
// before the text of the box.
func TestPictureInNoteInTextBox(t *testing.T) {
	const pict = `{\pict\pngblip 89504e470d0a1a0a0000000d494844520000000100000001}`
	for _, c := range []struct{ name, src, want string }{
		{"in a note in the box", `A{\shp{\shptxt box{\footnote note` + pict + `}\par}}\par`, "paragraph:A|paragraph:box|footnote:note|image:"},
		{"in the box", `A{\shp{\shptxt box` + pict + `\par}}\par`, "paragraph:A|paragraph:box|image:"},
		{"of the shape", `A{\shp{\sp{\sn pib}{\sv ` + pict + `}}{\shptxt box\par}}\par`, "paragraph:A|image:|paragraph:box"},
	} {
		if got, _ := readBlocks(t, Extractor{}, `{\rtf1\ansi `+c.src+`}`, 0); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestOpenAtTextLimit checks that what was read of a note or a text box
// that is open where the text limit stops the reading is given.
func TestOpenAtTextLimit(t *testing.T) {
	line := strings.Repeat("word ", 40)
	many := strings.Repeat(line+`\par `, 2000)
	const limit = 64 << 10
	for _, c := range []struct{ name, src string }{
		{"a text box", `A{\shp{\shptxt ` + many + `}}\par`},
		{"a footnote", `A{\footnote ` + many + `}\par`},
		{"a footnote in a text box", `A{\shp{\shptxt box{\footnote ` + many + `}\par}}\par`},
		{"a comment", `A{\*\annotation ` + many + `}\par`},
	} {
		_, doc := readBlocks(t, Extractor{}, `{\rtf1\ansi `+c.src+`}`, limit)
		n := 0
		for _, b := range blocks(doc) {
			n += len(b.Text)
		}
		if n < limit/3 || n > limit {
			t.Errorf("%s: %d bytes of text are given at a limit of %d", c.name, n, limit)
		}
	}
}

// TestNestedNotesCost checks that the tables in notes in one another cost
// the same however deep the notes are.
func TestNestedNotesCost(t *testing.T) {
	const tables = 200
	allocated := func(depth, n int) uint64 {
		src := `{\rtf1\ansi A` + strings.Repeat(`{\footnote x `, depth) +
			strings.Repeat(`\trowd\cellx100\pard\intbl y\cell\row\pard z\par `, n) + strings.Repeat(`}`, depth) + `\par}`
		least := ^uint64(0)
		for range 3 {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			doc, err := Extract(context.Background(), strings.NewReader(src), int64(len(src)), nil)
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(blocks(doc)); got != 1+depth+n {
				t.Fatalf("depth %d: %d blocks, want %d", depth, got, 1+depth+n)
			}
			least = min(least, after.TotalAlloc-before.TotalAlloc)
		}
		return least
	}
	var of [2]uint64
	for i, depth := range [...]int{10, 100} {
		with, empty := allocated(depth, tables), allocated(depth, 0)
		of[i] = with - min(empty, with)
	}
	if of[1] > of[0]+of[0]/2 {
		t.Errorf("%d tables cost %d bytes in 100 notes in one another and %d in 10: their cost grows with the depth", tables, of[1], of[0])
	}
}

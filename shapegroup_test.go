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

// TestNestedShapeGroupsOrder states what shapes nested in groups give:
// each shape its picture, then the text of its text box and the shapes in
// it where they stand, and hidden on every block of a group that declares
// itself hidden (fHidden), however deep the block is in it.
func TestNestedShapeGroupsOrder(t *testing.T) {
	pib := func(alt string) string {
		return `{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv ` + alt + `}}`
	}
	hidden := `{\sp{\sn fHidden}{\sv 1}}`
	box := func(text string) string { return `{\shp{\*\shpinst{\shptxt ` + text + `\par}}}` }
	src := `\pard X{\shpgrp{\*\shpinst` + pib("Outer") +
		box("A") +
		`{\shpgrp{\*\shpinst` + box("B") +
		`{\shpgrp{\*\shpinst{\shp{\*\shpinst{\shptxt C\par}` + pib("Deep") + `}}` + box("D") + `}}` +
		pib("Middle") + hidden + box("E") + `}}` +
		box("F") + `}}\par`
	var got []string
	for _, b := range blocks(extract(t, wrap(src), nil)) {
		s := b.Kind.String() + ":" + b.Text
		if b.Display == gofastcore.DisplayHidden {
			s += "(hidden)"
		}
		got = append(got, s)
	}
	want := "paragraph:X image:Outer paragraph:A " +
		"image:Middle(hidden) paragraph:B(hidden) image:Deep(hidden) paragraph:C(hidden) paragraph:D(hidden) paragraph:E(hidden) " +
		"paragraph:F"
	if g := strings.Join(got, " "); g != want {
		t.Errorf("\n got %s\nwant %s", g, want)
	}
}

// TestNestedShapeGroupsCost checks that shapes nested in groups cost no
// more than their blocks, however deep the groups: a group keeps its
// members and the outermost gives their blocks once. Each group used to
// copy every block in it, twice, so that 200 shapes in 100 groups
// allocated ten times what they do in 10. The bytes allocated are
// counted, at sizes that take a few megabytes at most.
func TestNestedShapeGroupsCost(t *testing.T) {
	const shapes = 200
	allocated := func(depth int) uint64 {
		src := `{\rtf1\ansi ` + strings.Repeat(`{\shpgrp`, depth) +
			strings.Repeat(`{\shp{\shptxt x\par}}`, shapes) + strings.Repeat(`}`, depth) + `\par}`
		least := ^uint64(0)
		for range 3 {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			doc, err := Extract(context.Background(), strings.NewReader(src), int64(len(src)), nil)
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(blocks(doc)); n != shapes {
				t.Fatalf("depth %d: %d blocks, want %d", depth, n, shapes)
			}
			least = min(least, after.TotalAlloc-before.TotalAlloc)
		}
		return least
	}
	shallow, deep := allocated(10), allocated(100)
	t.Logf("bytes allocated for %d shapes: %d in 10 groups, %d in 100 groups", shapes, shallow, deep)
	// The 90 groups more cost their own state (a shape and a group each),
	// not the blocks again: well under half as much again.
	if deep > shallow+shallow/2 {
		t.Errorf("%d shapes in 100 groups allocate %d bytes, in 10 groups %d: the cost grows with the depth", shapes, deep, shallow)
	}
}

// nestedTextBoxes is a document of text boxes in text boxes, four deep,
// the second and the innermost in shapes that declare themselves hidden
// (fHidden), with pictures, a group of shapes in a text box, and a shape in
// a table cell of a text box; and what it gives.
func nestedTextBoxes() (src, want string) {
	pib := func(alt string) string {
		return `{\sp{\sn pib}{\sv {\pict\pngblip 89504e47}}}{\sp{\sn wzDescription}{\sv ` + alt + `}}`
	}
	hidden := `{\sp{\sn fHidden}{\sv 1}}`
	box := func(text string) string { return `{\shp{\*\shpinst{\shptxt ` + text + `\par}}}` }
	src = `\pard X` +
		`{\shp{\*\shpinst` + pib("One") + `{\shptxt A1 ` +
		`{\shp{\*\shpinst{\shptxt B1 ` +
		`{\shp{\*\shpinst` + hidden + `{\shptxt C1 ` +
		`{\shp{\*\shpinst{\shptxt D1\par}` + pib("Four") + `}}` +
		`C1b\par C2\par}}}` +
		`{\shpgrp{\*\shpinst` + box("G1") + `{\shp{\*\shpinst{\shptxt G2\par}` + hidden + `}}` + box("G3") + `}}` +
		`B1b\par \intbl T1` + box("E1") + `\cell\row \pard B2` +
		`{\shp{\*\shpinst{\shptxt F1 ` + box("F2") + `\par}` + hidden + pib("Six") + `}}` +
		`\par}` + pib("Two") + `}}` +
		`A1b\par A2\par}}} Y\par Z\par`
	want = "paragraph:X Y image:One paragraph:A1 A1b image:Two paragraph:B1 B1b " +
		"paragraph:C1 C1b(hidden) image:Four(hidden) paragraph:D1(hidden) paragraph:C2(hidden) " +
		"paragraph:G1 paragraph:G2(hidden) paragraph:G3 table:T1 paragraph:E1 paragraph:B2 " +
		"image:Six(hidden) paragraph:F1(hidden) paragraph:F2(hidden) paragraph:A2 paragraph:Z"
	return src, want
}

// TestNestedTextBoxesOrder states what shapes nested in text boxes give:
// the blocks of a shape in a text box stand after the paragraph of the
// box the shape stands in, its picture first, at every depth; after the
// table, where the shape stands in a cell; and hidden on every block of a
// shape that declares itself hidden (fHidden), those of the shapes in its
// text box with its own.
func TestNestedTextBoxesOrder(t *testing.T) {
	src, want := nestedTextBoxes()
	var got []string
	for _, b := range blocks(extract(t, wrap(src), nil)) {
		s := b.Kind.String() + ":" + b.Text
		if b.Table != nil {
			s += b.Table.Rows[0][0]
		}
		if b.Display == gofastcore.DisplayHidden {
			s += "(hidden)"
		}
		got = append(got, s)
	}
	if g := strings.Join(got, " "); g != want {
		t.Errorf("\n got %s\nwant %s", g, want)
	}
}

// TestNestedTextBoxesCost checks that shapes nested in text boxes cost no
// more than their blocks, however deep the text boxes, as those nested in
// groups do (TestNestedShapeGroupsCost): a shape that ends in a text box
// is kept by the shape the box is of, and the outermost gives the blocks
// once. Each text box used to copy every block of the shapes in it, so
// that 200 shapes in 100 text boxes allocated more than eight times what they do in
// 10. The same holds of groups and text boxes mixed, a group in each text
// box. The bytes allocated are counted, at sizes that take a few megabytes
// at most.
func TestNestedTextBoxesCost(t *testing.T) {
	const shapes = 200
	allocated := func(open, end string, depth int) uint64 {
		src := `{\rtf1\ansi ` + strings.Repeat(open, depth) +
			strings.Repeat(`{\shp{\shptxt x\par}}`, shapes) + strings.Repeat(end, depth) + `\par}`
		least := ^uint64(0)
		for range 3 {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			doc, err := Extract(context.Background(), strings.NewReader(src), int64(len(src)), nil)
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(blocks(doc)); n != shapes {
				t.Fatalf("depth %d: %d blocks, want %d", depth, n, shapes)
			}
			least = min(least, after.TotalAlloc-before.TotalAlloc)
		}
		return least
	}
	for _, c := range []struct {
		name, open, end string
		shallow, deep   int // how many of open
	}{
		{"text boxes", `{\shp{\shptxt `, `}}`, 10, 100},
		// Five and fifty of a group holding a shape with a text box: 10
		// and 100 levels of shapes.
		{"groups and text boxes", `{\shpgrp{\shp{\shptxt `, `}}}`, 5, 50},
	} {
		shallow, deep := allocated(c.open, c.end, c.shallow), allocated(c.open, c.end, c.deep)
		t.Logf("%s: bytes allocated for %d shapes: %d at 10 levels, %d at 100 levels", c.name, shapes, shallow, deep)
		// The 90 levels more cost their own state (a shape, a group and
		// the text of a text box each), not the blocks again: under half
		// as much again.
		if deep > shallow+shallow/2 {
			t.Errorf("%s: %d shapes at 100 levels allocate %d bytes, at 10 levels %d: the cost grows with the depth", c.name, shapes, deep, shallow)
		}
	}
}

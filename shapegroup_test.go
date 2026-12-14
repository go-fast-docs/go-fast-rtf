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

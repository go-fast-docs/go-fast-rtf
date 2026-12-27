// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestImageOnlyWhateverImages checks go-fast-core's rule for
// part.image_only: a part of pictures alone has the warning whether the
// pictures have alternative text or not, and whatever Options.Images is:
// with ImagesNone the notes of their alternative text do not make the
// part one with text. A part with text has neither warning.
func TestImageOnlyWhateverImages(t *testing.T) {
	const png = "89504e470d0a1a0a0000000d49484452000000100000000808060000001f15c489"
	described := `{\pict{\*\picprop{\sp{\sn wzDescription}{\sv A red dot}}}\pngblip ` + png + `}`
	plain := `{\pict\pngblip ` + png + `}`
	for _, c := range []struct {
		name, body string
		want       string
	}{
		{"a picture with alternative text", described, gofastcore.WarnPartImageOnly},
		{"a picture without", plain, gofastcore.WarnPartImageOnly},
		{"two pictures", described + plain + `\par`, gofastcore.WarnPartImageOnly},
		{"a picture and text", `\pard Text ` + described + `\par`, ""},
		{"nothing", `\pard\par`, gofastcore.WarnPartNoText},
	} {
		for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData, gofastcore.ImagesNone} {
			doc := extract(t, wrap(c.body), &gofastcore.Options{Images: images})
			got := ""
			for _, w := range doc.Parts[0].Warnings {
				if w.Code == gofastcore.WarnPartImageOnly || w.Code == gofastcore.WarnPartNoText {
					got += w.Code
				}
			}
			if got != c.want {
				t.Errorf("%s, images %v: %q, want %q", c.name, images, got, c.want)
			}
		}
	}
}

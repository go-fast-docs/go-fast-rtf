// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestCaptionElsewhere: a paragraph of the caption style in a header is
// header text, and in a footnote the note's text: as one of any other
// style is.
func TestCaptionElsewhere(t *testing.T) {
	doc := extract(t, `{\rtf1\ansi{\stylesheet{\s0 Normal;}{\s1 caption;}}`+
		`{\header\pard\plain\s1 Head\par}`+
		`\pard\plain\s0 Body{\footnote\pard\plain\s1 Noted\par}\par}`, nil)
	got := map[string]gofastcore.Kind{}
	for _, b := range blocks(doc) {
		got[b.Text] = b.Kind
	}
	if got["Head"] != gofastcore.KindHeader || got["Noted"] != gofastcore.KindFootnote {
		t.Errorf("kinds %v\n%s", got, dump(doc))
	}
}

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestListLabelControlCharacters checks that a control character in a
// level's \leveltext (a byte, or \uN) does not reach the label the
// library writes for a list item, so that the document is valid, and is
// counted in text.control_characters_removed for each label it is left
// out of, as one left out of a \listtext or of the text is; a label with
// none gives no warning. A code point from U+0080 to U+009F is not one of
// them: it is read as its windows-1252 character, in a label as in the
// text (U+0085 is the ellipsis), and counted in
// text.c1_read_as_windows_1252 for each label.
func TestListLabelControlCharacters(t *testing.T) {
	doc := func(leveltext, items string) string {
		return `{\rtf1\ansi{\fonttbl{\f0 Times;}}{\*\listtable{\list{\listlevel\levelnfc0\levelstartat1{\leveltext ` + leveltext + `;}}\listid1}}` +
			`{\*\listoverridetable{\listoverride\listid1\ls1}}` + items + `}`
	}
	const two = `\pard\ls1 a\par\pard\ls1 b\par`
	for _, c := range []struct {
		name, src string
		markers   []string
		removed   string
	}{
		{"none", doc(`\'02\'00.`, two), []string{"1.", "2."}, ""},
		{"a byte", doc(`\'03\'00\'0b.`, two), []string{"1.", "2."}, "2 control characters with no meaning as text were removed from the text"},
		{"DEL and U+0085", doc(`\'04\'00\'7f`+"\\u133 ?.", two), []string{"1\u2026.", "2\u2026."}, "2 control characters with no meaning as text were removed from the text"},
		// At the end of a label it stays too: it is no white space that
		// ends the label (go-fast-core v0.9.1).
		{"U+0085 at the end", doc(`\'02\'00`+"\\u133 ?", two), []string{"1\u2026", "2\u2026"}, ""},
		// A label the file writes is the marker, and the computed one is
		// not written: nothing is left out of it. An empty item gives no
		// block and no label.
		{"listtext and an empty item", doc(`\'03\'00\'0b.`, `\pard\ls1{\listtext 1.\tab}a\par\pard\ls1\par\pard\ls1 c\par`), []string{"1.", "3."}, "1 control character with no meaning as text was removed from the text"},
		{"in a listtext", doc(`\'02\'00.`, `\pard\ls1{\listtext 1\'0b.\tab}a\par`), []string{"1."}, "1 control character with no meaning as text was removed from the text"},
	} {
		d := extract(t, c.src, nil) // extract checks Validate
		bs := blocks(d)
		if len(bs) != len(c.markers) {
			t.Errorf("%s: %s", c.name, dump(d))
			continue
		}
		for i, b := range bs {
			if b.Marker != c.markers[i] {
				t.Errorf("%s: marker %d is %q, want %q", c.name, i, b.Marker, c.markers[i])
			}
		}
		got := ""
		for _, w := range d.Parts[0].Warnings {
			if w.Code == gofastcore.WarnTextControlCharactersRemoved {
				got = w.Message
			}
		}
		if got != c.removed {
			t.Errorf("%s: warning %q, want %q", c.name, got, c.removed)
		}
		c1 := ""
		if c.name == "DEL and U+0085" || c.name == "U+0085 at the end" {
			c1 = gofastcore.C1ReadAsWindows1252Message(2, 0, "")
		}
		if got, _ := warningOf(d.Parts[0].Warnings, gofastcore.WarnTextC1ReadAsWindows1252); got != c1 {
			t.Errorf("%s: warning %q, want %q", c.name, got, c1)
		}
	}
}

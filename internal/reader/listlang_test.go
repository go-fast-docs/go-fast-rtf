// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package reader

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core/numbering"
)

// TestListLanguageTag checks the language given to core's numbering for
// a label (numbering.Lists.Language): the tag of the language the level
// states, else the paragraph's, else the document's, as go-fast-core's
// langid names it; none for an identifier langid names no tag, and for
// one that is not stated.
func TestListLanguageTag(t *testing.T) {
	r := &reader{lists: numbering.New()}
	r.lists.Definitions[10] = &numbering.Definition{}
	r.lists.Instances[1] = &numbering.Instance{Definition: 10}
	r.lists.Instances[2] = &numbering.Instance{Definition: 10}
	r.lists.Instances[2].Override[1].Level = &numbering.Level{Set: true}
	r.listLang = map[int]*[numbering.MaxLevels]int32{10: {0, 1031, 1036}}
	r.lsLang = map[int]*[numbering.MaxLevels]int32{2: {0, 3084}}
	for _, c := range []struct {
		deflang int32
		p       para
		want    string
	}{
		{0, para{ls: 1}, ""},
		{1031, para{ls: 1}, "de-DE"},
		{1036, para{ls: 1}, "fr-FR"},
		{3084, para{ls: 1}, "fr-CA"},
		{2060, para{ls: 1}, "fr-BE"},
		{0x7C04, para{ls: 1}, "zh-Hant"},
		{0x400C, para{ls: 1}, "fr"}, // French, of no region langid names
		{0x3C14, para{ls: 1}, ""},   // langid names no tag: no language
		{1024, para{ls: 1}, ""},     // not proofed: no language
		{1031, para{ls: 1, lang: 4108}, "fr-CH"},
		{1036, para{ls: 1, lang: 1033}, "en-US"},
		{1036, para{ls: 1, ilvl: 1, lang: 1033}, "de-DE"}, // the level's
		{1033, para{ls: 1, ilvl: 2}, "fr-FR"},
		{1033, para{ls: 2, ilvl: 1, lang: 1031}, "fr-CA"}, // the override's level
		{1033, para{ls: 2, ilvl: 2, lang: 1031}, "fr-FR"}, // the list's, the override giving no level there
		{1036, para{ls: 9, lang: 1033}, "en-US"},          // no such list
		{1036, para{ls: 1, ilvl: 99}, "fr-FR"},
	} {
		r.lang = c.deflang
		if got := r.listLanguage(c.p); got != c.want {
			t.Errorf("deflang %d, %+v: %q, want %q", c.deflang, c.p, got, c.want)
		}
	}
}

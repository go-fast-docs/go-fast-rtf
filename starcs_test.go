// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestStarredCharacterStyleGroup checks that the text of a group
// {\*\csN ...} in the body is read: OpenOffice.org writes every run in a
// character style so. The group takes the character style as \csN does
// without the star: a style that declares hidden text gives hidden, and
// its formatting gives spans. In the style sheet {\*\csN ...} defines the
// style, as before.
func TestStarredCharacterStyleGroup(t *testing.T) {
	src := `{\rtf1\ansi{\fonttbl{\f0 Times;}}` +
		`{\stylesheet{\s0 Normal;}{\*\cs15\b Strong Emphasis;}{\*\cs16\v Hidden Char;}}` +
		`\pard Before {\*\cs15\b strong} after.\par` +
		`\pard {\*\cs15 A whole paragraph in a character style.}\par` +
		`\pard Shown {\*\cs16 secret} shown.\par}`
	doc := extract(t, src, &gofastcore.Options{Spans: true})
	bs := blocks(doc)
	want := []string{"Before strong after.", "A whole paragraph in a character style.", "Shown secret shown."}
	if len(bs) != len(want) {
		t.Fatalf("%d blocks, want %d:\n%s", len(bs), len(want), dump(doc))
	}
	for i, w := range want {
		if bs[i].Text != w {
			t.Errorf("block %d: %q, want %q", i, bs[i].Text, w)
		}
	}
	if s := bs[0].Spans; len(s) != 1 || s[0].Style != gofastcore.StyleBold || bs[0].Text[s[0].Start:s[0].End] != "strong" {
		t.Errorf("spans of block 0: %+v", s)
	}
	if s := bs[1].Spans; len(s) != 1 || s[0].Style != gofastcore.StyleBold || s[0].Start != 0 || s[0].End != len(bs[1].Text) {
		t.Errorf("spans of block 1: %+v", s)
	}
	if s := bs[2].Spans; len(s) != 1 || s[0].Display != gofastcore.DisplayHidden || bs[2].Text[s[0].Start:s[0].End] != "secret" {
		t.Errorf("spans of block 2: %+v", s)
	}
	if len(doc.Parts[0].Warnings) != 0 {
		t.Errorf("warnings: %+v", doc.Parts[0].Warnings)
	}
}

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strconv"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestChildrenBound checks that the embedded documents listed are bounded
// at 4,096, as go-fast-odf, go-fast-msbin and go-fast-pdf bound theirs:
// the objects past them are not listed, and limit.exceeded on the
// document says how many. An object past the bound is read as any other
// (its \result is content), and its picture names no document.
func TestChildrenBound(t *testing.T) {
	const bound, past = 4096, 5
	object := `{\object\objlink{\*\objclass Excel.Sheet.8}{\result {\pict\pngblip 89504e47}}}`
	src := `{\rtf1\ansi\pard ` + strings.Repeat(object, bound+past) + `\par}`
	doc := extract(t, src, nil)
	if len(doc.Children) != bound {
		t.Errorf("%d children, want %d", len(doc.Children), bound)
	}
	wantCut(t, "document", doc.Warnings, "embedded objects past 4096 were not listed ("+strconv.Itoa(past)+")")
	var named, unnamed int
	last := ""
	for _, b := range blocks(doc) {
		if b.Kind != gofastcore.KindImage {
			continue
		}
		if c, ok := b.Attrs[gofastcore.AttrChild]; ok {
			if unnamed > 0 {
				t.Fatalf("picture names child %s after one that names none", c)
			}
			named++
			last = c
		} else {
			unnamed++
		}
	}
	if named != bound || unnamed != past || last != strconv.Itoa(bound) {
		t.Errorf("%d pictures name a child (the last %q) and %d none, want %d (%d) and %d", named, last, unnamed, bound, bound, past)
	}
	// At the bound, nothing is left out and nothing is said.
	doc = extract(t, `{\rtf1\ansi\pard `+strings.Repeat(object, bound)+`\par}`, nil)
	if len(doc.Children) != bound || limitWarnings(doc.Warnings) != nil {
		t.Errorf("at the bound: %d children, warnings %q", len(doc.Children), limitWarnings(doc.Warnings))
	}
}

// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"runtime"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
)

// TestTableCutAtBudget checks that a table larger than the text budget is
// cut at the limit, keeping the rows that fit, rather than left out whole.
func TestTableCutAtBudget(t *testing.T) {
	row := `\trowd\cellx3000\cellx6000\pard\intbl ` + strings.Repeat("x", 100) + `\cell ` + strings.Repeat("y", 100) + `\cell\row`
	src := wrap(`\pard Before\par` + strings.Repeat(row, 200) + `\pard After\par`)
	doc := extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: 8192}})
	body := doc.Parts[0]
	if !body.Has(gofastcore.WarnLimitExceeded) {
		t.Fatalf("no limit.exceeded: %+v", body.Warnings)
	}
	var tb *gofastcore.Table
	for _, b := range body.Blocks {
		if b.Kind == gofastcore.KindTable {
			tb = b.Table
		}
	}
	if tb == nil || len(tb.Rows) == 0 || len(tb.Rows) >= 200 {
		t.Fatalf("table cut at the limit should keep the rows that fit: %s", dump(doc))
	}
}

// TestCustomPropertiesBounded checks that a run of empty \propname words
// does not allocate a property for each.
func TestCustomPropertiesBounded(t *testing.T) {
	if testing.Short() {
		t.Skip("allocates a few megabytes of input")
	}
	src := wrap(`{\*\userprops` + strings.Repeat(`\propname`, 1_000_000) + `}\pard Body\par`)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	extract(t, src, nil)
	runtime.ReadMemStats(&after)
	if got := after.TotalAlloc - before.TotalAlloc; got > 48<<20 {
		t.Errorf("allocated %d MB for %d KB of input", got>>20, len(src)>>10)
	}
}

// TestHeldBlocksBounded checks that blocks held back until their
// paragraph ends (field notes, here) are bounded by the text budget while
// they are read, not only when the paragraph is finished: a paragraph of
// many small fields costs far more in blocks than in input.
func TestHeldBlocksBounded(t *testing.T) {
	if testing.Short() {
		t.Skip("allocates a few megabytes of input")
	}
	field := `{\field{\*\fldinst PAGE}{\fldrslt 1}}`
	src := wrap(`\pard ` + strings.Repeat(field, 200_000) + `\par`)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	doc := extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: 64 << 10}})
	runtime.ReadMemStats(&after)
	if !doc.Parts[0].Has(gofastcore.WarnLimitExceeded) {
		t.Errorf("no limit.exceeded: %+v", doc.Parts[0].Warnings)
	}
	if got := after.TotalAlloc - before.TotalAlloc; got > 48<<20 {
		t.Errorf("allocated %d MB for %d KB of input under a 64 KB text budget", got>>20, len(src)>>10)
	}
}

// TestFurnitureCutAtBudget checks that a header the document's settings
// switch off (a left-page one without \facingp) that does not fit in the
// text budget is left out, not remembered where it would have been: that
// panicked with an index out of range when the headers and footers were
// placed.
func TestFurnitureCutAtBudget(t *testing.T) {
	src := furnitureCutInput
	full := extract(t, src, nil)
	if bs := full.Parts[0].Blocks; len(bs) != 3 || bs[0].Kind != gofastcore.KindHeader || bs[0].Display != gofastcore.DisplayHidden {
		t.Fatalf("without a limit: %s", dump(full))
	}
	// Each budget from none to the whole text: at some of them the footer
	// fits and the left-page header after it does not.
	cut := false
	for n := 1; n <= 400; n++ {
		doc := extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(n)}})
		var header, footer bool
		for _, b := range doc.Parts[0].Blocks {
			header = header || b.Kind == gofastcore.KindHeader
			footer = footer || b.Kind == gofastcore.KindFooter
		}
		cut = cut || footer && !header
	}
	if !cut {
		t.Error("no budget held the footer but not the header")
	}
}

// furnitureCutInput is a footer and then a left-page header without
// \facingp, which is hidden: at a text budget that holds the footer but
// not the header, the header is cut.
var furnitureCutInput = `{\rtf1\ansi{\footer \pard Page foot\par}{\headerl \pard Left page head\par}\pard Body text\par}`

// TestTextBudgetCountsTextAsWritten checks that the text budget is
// charged with the text a document holds as it is written, not as it was
// read: a code point from U+0080 to U+009F is two bytes read, and the
// euro sign or U+FFFD written for it is three. Under every budget, what
// the blocks of the document cost (BlockCost and the bytes of a block's
// text and label, and for a table RowCost for each row and CellCost and
// the bytes of each cell: limittest.TableCost) is within the budget:
// the text of paragraphs, of cells, of labels, of the notes of tracked
// deletions and of stored text, all of it such code points.
func TestTextBudgetCountsTextAsWritten(t *testing.T) {
	c := strings.Repeat(`\u128?\u129?`, 40) // 160 bytes read, 240 written
	src := `{\rtf1\ansi\ansicpg1252{\fonttbl{\f0 Times;}}` +
		`{\*\listtable{\list{\listlevel\levelnfc0\levelstartat1{\leveltext \'0a\'00\u128?\u128?\u128?\u128?\u128?\u128?\u128?\u128?.;}}\listid1}}` +
		`{\*\listoverridetable{\listoverride\listid1\ls1}}` +
		`{\*\docvar {n}{` + c + `}}` +
		strings.Repeat(`\pard `+c+`{\deleted `+c+`}\par`, 4) +
		strings.Repeat(`\pard\ls1 `+c+`\par`, 4) +
		strings.Repeat(`\trowd\pard\intbl `+c+`\cell `+c+`\cell\row`, 4) +
		`\pard end\par}`
	cost := func(doc *gofastcore.Document) (n int) {
		for _, p := range doc.Parts {
			for _, b := range p.Blocks {
				n += gofastcore.BlockCost + len(b.Text) + len(b.Marker)
				if b.Table != nil {
					n += int(limittest.TableCost(b.Table)) - gofastcore.BlockCost
				}
			}
		}
		return n
	}
	whole := cost(extract(t, src, nil))
	// 21 texts of 240 bytes each as written, 160 as read.
	if whole < (1+4*2+4+4*2)*240 {
		t.Fatalf("the whole document costs %d", whole)
	}
	for limit := 1; limit <= whole+10; limit++ {
		doc := extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
		got := cost(doc)
		if got > limit {
			t.Fatalf("under a text budget of %d bytes the document holds %d", limit, got)
		}
		_, cut := warningOf(doc.Warnings, gofastcore.WarnLimitExceeded)
		for _, p := range doc.Parts {
			cut = cut || p.Has(gofastcore.WarnLimitExceeded)
		}
		if cut != (got < whole) {
			t.Fatalf("under a text budget of %d bytes: %d of %d held, limit.exceeded %v", limit, got, whole, cut)
		}
	}
}

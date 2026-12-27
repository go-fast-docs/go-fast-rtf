// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"fmt"
	"io"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
)

// tablesOf gives the tables of a document, of every part.
func tablesOf(doc *gofastcore.Document) (tables []*gofastcore.Table, rows int) {
	for _, p := range doc.Parts {
		for _, b := range p.Blocks {
			if b.Table != nil {
				tables = append(tables, b.Table)
				rows += len(b.Table.Rows)
			}
		}
	}
	return tables, rows
}

// rowsFile is an RTF file of a table of many rows that are the same,
// read where it stands (io.ReaderAt) and held nowhere, as a file on a
// disk is: so that what a test measures while it is read is what the
// reader holds, and not the file.
type rowsFile struct {
	head, row, tail string
	count           int
}

// rowsInput is a table of the rows r, in the body, in a footnote or in
// the text box of a shape: around is what stands before and after the
// rows. A row of no cell is a \row alone; link makes each cell's text a
// hyperlink, the cell's detail when spans are read.
func rowsInput(r limittest.Rows, around [2]string, link bool) *rowsFile {
	cell := r.Text + `\cell`
	if link {
		cell = `{\field{\*\fldinst HYPERLINK "u"}{\fldrslt ` + r.Text + `}}\cell`
	}
	return &rowsFile{
		head:  `{\rtf1\ansi ` + around[0],
		row:   `\trowd\intbl ` + strings.Repeat(cell, r.Cells) + `\row` + "\n",
		count: r.Count,
		tail:  around[1] + `}`,
	}
}

func (f *rowsFile) size() int64 {
	return int64(len(f.head)) + int64(f.count)*int64(len(f.row)) + int64(len(f.tail))
}

func (f *rowsFile) ReadAt(p []byte, off int64) (n int, err error) {
	rows := int64(f.count) * int64(len(f.row))
	for n < len(p) {
		switch at := off + int64(n); {
		case at < int64(len(f.head)):
			n += copy(p[n:], f.head[at:])
		case at < int64(len(f.head))+rows:
			n += copy(p[n:], f.row[(at-int64(len(f.head)))%int64(len(f.row)):])
		case at < f.size():
			n += copy(p[n:], f.tail[at-int64(len(f.head))-rows:])
		default:
			return n, io.EOF
		}
	}
	return n, nil
}

// readRows reads f under a text limit, with spans or without, and checks
// that the document is valid.
func readRows(t testing.TB, f *rowsFile, limit int64, spans bool) (*gofastcore.Document, error) {
	doc, err := Extract(t.Context(), f, f.size(), &gofastcore.Options{Spans: spans, Limits: gofastcore.Limits{MaxTextBytes: limit}})
	if err != nil {
		return nil, err
	}
	return doc, doc.Validate()
}

// The flows a table is read in besides the body: a footnote and a shape's
// text box, whose blocks are held until the note or the shape ends. The
// rows of a table are held against the text budget where each ends, in
// every flow (the reader's endRow), so that what is held of a table there
// is bounded as in the body. Reading stops where the budget does not hold
// a row more, and a note or a text box that is open there is not given:
// the document is cut off before it, with limit.exceeded.
var rowFlows = []struct {
	name   string
	around [2]string
}{
	{"footnote", [2]string{`\pard Text{\super\chftn}{\footnote\pard{\super\chftn} Note\par`, `\pard End}\par`}},
	{"text box", [2]string{`\pard Text{\shp{\*\shpinst{\shptxt \pard Box\par`, `\pard End\par}}}\par`}},
}

// skipRows skips the tests of tables of millions of rows with -short, and
// under the race detector: it makes them ten times slower, half a minute of
// the suite, and has nothing to find in them, each table being read on
// one goroutine. CI runs them, at both limits, in a step of their own
// without it.
func skipRows(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("reads tables of two million rows")
	}
	if limittest.Race {
		t.Skip("reads tables of two million rows on one goroutine: run without -race")
	}
}

// TestTableRowsCost checks that the rows of a table take RowCost each of
// the text budget beyond their cells (go-fast-core's rule, limittest's
// CheckRows): 2,097,152 rows of one empty cell, of one cell of one byte
// and of no cell, under a limit of 4 and of 16 MiB, keep no more rows than
// the limit holds and hold no more memory than the rule allows, in each
// flow a table is read in. A row of no cell gives no row here. It is not
// run under the race detector (skipRows).
func TestTableRowsCost(t *testing.T) {
	skipRows(t)
	limittest.CheckRows(t, "RTF table", func(r limittest.Rows, limit int64) (int, error) {
		doc, err := readRows(t, rowsInput(r, bodyFlow, false), limit, false)
		if err != nil {
			return 0, err
		}
		_, rows := tablesOf(doc)
		return rows, nil
	})
	// In a footnote and in a text box, the memory held while the rows are
	// read, by the same ceiling.
	for _, flow := range rowFlows {
		for _, r := range limittest.SmallRows {
			for _, limit := range []int64{limittest.Low, limittest.High} {
				src := rowsInput(r, flow.around, false)
				var doc *gofastcore.Document
				var err error
				u := limittest.Measure(func() { doc, err = readRows(t, src, limit, false) })
				if err != nil {
					t.Fatal(err)
				}
				_, rows := tablesOf(doc)
				what := fmt.Sprintf("RTF table in a %s, %d %s, limit %d MiB", flow.name, r.Count, r.Name, limit>>20)
				t.Logf("%s: %d rows kept, %v", what, rows, u)
				if rows > r.Fit(limit) {
					t.Errorf("%s: %d rows kept, more than the %d the limit holds", what, rows, r.Fit(limit))
				}
				if u.Peak > limittest.Ceiling(limit) {
					t.Errorf("%s: held %.1f MiB, more than %d MiB", what, float64(u.Peak)/(1<<20), limittest.Ceiling(limit)>>20)
				}
				if err := wantLimit(doc); r.Cells > 0 && err != nil {
					t.Errorf("%s: %v", what, err)
				}
			}
		}
	}
}

// bodyFlow is a table in the body, with a paragraph after it.
var bodyFlow = [2]string{``, `\pard After\par`}

// TestTableDetailsCost checks that a cell's detail, its link when spans
// are read, takes DetailCost and its address beyond the cell
// (limittest's CheckDetails). It is not run under the race detector
// (skipRows).
func TestTableDetailsCost(t *testing.T) {
	skipRows(t)
	limittest.CheckDetails(t, "RTF table of links", func(r limittest.Rows, limit int64) ([]*gofastcore.Table, error) {
		doc, err := readRows(t, rowsInput(r, bodyFlow, true), limit, true)
		if err != nil {
			return nil, err
		}
		tables, _ := tablesOf(doc)
		return tables, nil
	})
}

// TestTableCostExact checks what a table takes of the text budget, to
// the byte: the document is whole under a limit of what its blocks cost
// by the rule (limittest.TableCost for the table), and is cut under one
// byte less. The table has a link in one cell, read as a span and so a
// detail of the cell, and rows of one, two and three cells, which are a
// grid of three columns: the cells that fill it cost as cells do.
func TestTableCostExact(t *testing.T) {
	src := `{\rtf1\ansi \trowd\intbl a\cell\row` +
		`\trowd\intbl {\field{\*\fldinst HYPERLINK "http://e/"}{\fldrslt bb}}\cell c\cell\row` +
		`\trowd\intbl d\cell e\cell f\cell\row\pard After\par}`
	opts := func(limit int64) *gofastcore.Options {
		return &gofastcore.Options{Spans: true, Limits: gofastcore.Limits{MaxTextBytes: limit}}
	}
	doc := extract(t, src, opts(0))
	bs := blocks(doc)
	// The table, the field's code (a note) and the paragraph.
	if len(bs) != 3 || bs[0].Table == nil || len(bs[0].Table.Rows) != 3 || len(bs[0].Table.Rows[0]) != 3 || len(bs[0].Table.Cells) != 1 {
		t.Fatalf("%s", dump(doc))
	}
	table := limittest.TableCost(bs[0].Table)
	// By hand: the block, three rows, nine cells and their seven bytes,
	// one detail and its address of nine bytes.
	if want := int64(gofastcore.BlockCost + 3*gofastcore.RowCost + 9*gofastcore.CellCost + 7 + gofastcore.DetailCost + 9); table != want {
		t.Fatalf("the table costs %d by limittest.TableCost, %d by hand", table, want)
	}
	whole := table + int64(2*gofastcore.BlockCost+len(bs[1].Text)+len(bs[2].Text))
	if doc := extract(t, src, opts(whole)); len(blocks(doc)) != 3 || len(doc.Parts[0].Warnings) != 0 {
		t.Errorf("under a limit of %d, what the blocks cost: %s", whole, dump(doc))
	}
	doc = extract(t, src, opts(whole-1))
	if _, cut := warningOf(doc.Parts[0].Warnings, gofastcore.WarnLimitExceeded); !cut || len(blocks(doc)) != 2 {
		t.Errorf("under a limit of %d, one byte less than the blocks cost: %s", whole-1, dump(doc))
	}
	// The table alone: its rows are held as they end, and the limit that
	// holds all three is the table's cost.
	for limit := int64(1); limit <= table; limit++ {
		doc := extract(t, src, opts(limit))
		var cost int64
		for _, tb := range blocks(doc) {
			if tb.Table != nil {
				cost += limittest.TableCost(tb.Table)
			}
		}
		if cost > limit {
			t.Fatalf("under a limit of %d the table kept costs %d", limit, cost)
		}
	}
}

// TestTableGridCost checks that the empty cells that make a table's rows
// a grid are held against the text budget where a row makes them, before
// the grid is made: one row of 512 cells and 20,000 rows of one cell are
// ten million cells as a grid, 160 MiB of them, which a limit of 1 MiB
// does not hold, in either order. The rows kept cost no more than the
// limit and the memory held is within what limittest allows.
func TestTableGridCost(t *testing.T) {
	wide := `\trowd\intbl ` + strings.Repeat(`\cell`, 512) + `\row`
	narrow := strings.Repeat(`\trowd\intbl\cell\row`, 20000)
	const limit = 1 << 20
	for _, c := range []struct {
		name, body string
		rows       int // the rows kept
	}{
		// Each narrow row after the wide one takes RowCost and 512 cells.
		{"a wide row first", wide + narrow, (limit - 2*gofastcore.BlockCost) / (gofastcore.RowCost + 512*gofastcore.CellCost)},
		// The narrow rows are kept until the wide one, which would make
		// each of them 512 cells: reading ends there.
		{"a wide row last", narrow[:len(narrow)/2] + wide + narrow[len(narrow)/2:], 10000},
	} {
		for _, flow := range append([]struct {
			name   string
			around [2]string
		}{{"body", bodyFlow}}, rowFlows...) {
			src := `{\rtf1\ansi ` + flow.around[0] + c.body + flow.around[1] + `}`
			var doc *gofastcore.Document
			u := limittest.Measure(func() {
				doc = extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: limit}})
			})
			tables, rows := tablesOf(doc)
			var cost int64
			for _, tb := range tables {
				cost += limittest.TableCost(tb)
			}
			t.Logf("%s, %s: %d rows kept, cost %d, %v", c.name, flow.name, rows, cost, u)
			if flow.name == "body" && (rows > c.rows || rows < c.rows-8) || rows > c.rows {
				t.Errorf("%s, %s: %d rows kept, want %d or a few less", c.name, flow.name, rows, c.rows)
			}
			if cost > limit {
				t.Errorf("%s, %s: the rows kept cost %d, more than the limit", c.name, flow.name, cost)
			}
			if u.Peak > limittest.Ceiling(limit) {
				t.Errorf("%s, %s: held %.1f MiB, more than %d MiB", c.name, flow.name, float64(u.Peak)/(1<<20), limittest.Ceiling(limit)>>20)
			}
			cut := false
			for _, p := range doc.Parts {
				_, here := warningOf(p.Warnings, gofastcore.WarnLimitExceeded)
				cut = cut || here
			}
			if !cut {
				t.Errorf("%s, %s: no limit.exceeded", c.name, flow.name)
			}
		}
	}
}

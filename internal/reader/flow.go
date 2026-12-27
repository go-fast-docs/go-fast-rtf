// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package reader

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/blocktext"
	"github.com/go-fast-docs/go-fast-core/clean"
)

// flowKind says where the blocks of a flow go.
type flowKind uint8

const (
	flowBody     flowKind = iota // the body part
	flowHeader                   // running headers, before the body's blocks
	flowFooter                   // running footers, after them
	flowBox                      // a text box: after the paragraph it is in
	flowFootnote                 // one footnote block
	flowNote                     // one comment note
)

// flow builds the paragraphs and tables of one stream of text: the body, a
// header, a footnote, a text box.
type flow struct {
	r      *reader
	kind   flowKind
	parent *flow
	// off says the document's settings switch the header or footer off
	// (a left-page one without \facingp, a first-page one without
	// \titlepg).
	off bool
	// shape is the shape a text box belongs to, which keeps the text
	// box's blocks until it ends. A text box of no shape that stands in a
	// flow (a drawing object's, \dptxbxtext; a \shptxt outside a shape or
	// in a shape's own text box) has, from its first block on, a shape of
	// its own that draws nothing and only keeps its blocks (keeper).
	shape *shape

	// t builds the paragraph's text; one span is open while the
	// characters' display reasons, style and link stay the same.
	t       blocktext.Builder
	cur     gofastcore.Span
	curOpen bool
	curSpan blocktext.Span

	anchor string
	marker *strbuf
	// begun says the paragraph being read has text; verbatim, that its
	// style made it code from its first character, kept as written.
	begun, verbatim bool
	// from is where the paragraph's first character's token begins in the
	// file, when hasFrom.
	from      int64
	hasFrom   bool
	pnLevel   int32
	pnOrdered int8 // -1 bullet, 1 ordered, 0 not said
	lastP     para

	del       []byte
	delFull   bool  // the deletion reached maxDeletion; nothing more is kept
	delLost   int64 // bytes of deleted text past maxDeletion
	delAuthor string
	delDate   string
	// delFrom is where the token of the deletion's first character begins
	// in the file, and delTo where the token of its last ends.
	delFrom, delTo int64
	// delDateKept says delDate is not a date that can be read, kept as
	// written (noteDate); dateKept says so of date.
	delDateKept, dateKept bool

	after  []later
	tables []*table
	defs   []rowDef

	collected []later // footnotes and comments
	autoMark  bool    // a footnote with an automatic number
	endnote   bool
	author    string
	date      string
}

// appendRune appends c as text that is kept holds it, and returns what
// writing it counted: a ligature is written as its letters, and a code
// point from U+0080 to U+009F as go-fast-core's clean writes it, the
// windows-1252 character of its value, or U+FFFD where windows-1252 has
// none. It is written so here, and not when the text is cleaned at its
// end, so that a bound on the text is a bound on what is written, which
// may be a byte longer than the code point.
func appendRune(b []byte, c rune) ([]byte, clean.Counts) {
	if c >= 0x80 && c < 0xA0 {
		return clean.AppendCounts(b, []byte{0xC2, byte(c)}, clean.Verbatim)
	}
	if s := gofastcore.Ligature(c); s != "" {
		return append(b, s...), clean.Counts{}
	}
	return utf8.AppendRune(b, c), clean.Counts{}
}

// add appends one character with the properties of group g.
func (f *flow) add(c rune, g *group) {
	r := f.r
	f.lastP = g.p
	f.lastP.lang = g.c.lang
	if g.c.deleted {
		if len(f.del) == 0 {
			f.delFrom = r.tokFrom
			f.delAuthor = r.revAuthor(g.c.revDel)
			f.delDate, f.delDateKept = noteDate(g.c.dttmDel)
		}
		f.delTo = r.tokTo
		// As strbuf.addRune: the text is cut at the first rune that does
		// not fit.
		if n := runeBytes(c); f.delFull || len(f.del)+n > maxDeletion {
			f.delFull = true
			f.delLost += int64(n)
		} else {
			var n clean.Counts
			f.del, n = appendRune(f.del, c)
			r.c1.Add(n)
		}
		return
	}
	if len(f.del) > 0 {
		f.flushDel()
	}
	h := displayOf(&g.c)
	var st gofastcore.Style
	href := ""
	if r.opts.Spans {
		st, href = styleOf(&g.c), g.href
	}
	sp := gofastcore.Span{Display: h, Style: st, Href: href}
	if f.curOpen && f.cur != sp {
		f.t.Close(f.curSpan)
		f.curOpen = false
	}
	if !f.curOpen && (h != 0 || st != 0 || href != "") {
		f.curSpan, f.cur, f.curOpen = f.t.Open(sp), sp, true
	}
	if !f.begun {
		f.begin(g.p)
	}
	f.t.AppendRune(c, blocktext.Keep)
	if int64(f.t.Len()) > r.cfg.Text.Left() {
		r.textCut = true
	}
}

// addRun appends the characters of a run after its first, in UTF-8, with
// the properties of group g, as add would one at a time: the first, put
// by add, has settled the span and the paragraph, and the rest is one
// Append (see reader.emitChar).
func (f *flow) addRun(s []byte, g *group) {
	if g.c.deleted {
		// Deleted text is cut a character at a time (add).
		for len(s) > 0 {
			c, n := utf8.DecodeRune(s)
			f.add(c, g)
			s = s[n:]
		}
		return
	}
	// add checks the length of the text after each character. It grows
	// with each one but where the white space held at the start of the
	// paragraph is dropped, at the first character after it: the longest
	// it was is after the spaces the run starts with, or at its end. A
	// run has no other white space (plainRune).
	before, lead := f.t.Len(), 0
	for lead < len(s) && s[lead] == ' ' {
		lead++
	}
	f.t.Append(s, blocktext.Keep)
	left := f.r.cfg.Text.Left()
	if int64(f.t.Len()) > left || lead > 0 && int64(before+lead) > left {
		f.r.textCut = true
	}
}

// begin starts the text of a paragraph with properties p. RTF writes its
// white space as it stands: the text is kept, cleaned and its ligatures
// written as letters by core's blocktext. A paragraph of the body in a
// style that declares code (core's KindOfStyle), and that is not a
// heading or a list item, is kept as written: its indentation, and its
// ligatures, as go-fast-ooxml keeps code. In a table, a header, a note or
// what is joined into one, it is text like any other.
func (f *flow) begin(p para) {
	f.begun = true
	if !f.hasFrom {
		f.from, f.hasFrom = f.r.tokFrom, true
	}
	f.verbatim = false
	if f.marker == nil && p.ls == 0 && tableLevel(p) == 0 && f.inBody() {
		role, level := f.r.paraKind(p)
		f.verbatim = role == roleCode && level == 0
	}
	f.t.Flags, f.t.KeepIndent = clean.Ligatures, false
	if f.verbatim {
		f.t.Flags, f.t.KeepIndent = clean.Verbatim, true
	}
}

// inBody reports whether the blocks of the flow go to the body as blocks
// of their own: the body's, and those of text boxes in it.
func (f *flow) inBody() bool {
	for g := f; g != nil; g = g.parent {
		switch g.kind {
		case flowBody:
			return true
		case flowBox:
		default:
			return false
		}
	}
	return false
}

func styleOf(c *chr) gofastcore.Style {
	var s gofastcore.Style
	if c.bold {
		s |= gofastcore.StyleBold
	}
	if c.italic {
		s |= gofastcore.StyleItalic
	}
	if c.ul {
		s |= gofastcore.StyleUnderline
	}
	if c.strike {
		s |= gofastcore.StyleStrike
	}
	if c.sup {
		s |= gofastcore.StyleSuper
	}
	if c.sub {
		s |= gofastcore.StyleSub
	}
	return s
}

// flushDel keeps the text removed by a tracked change as a note.
func (f *flow) flushDel() {
	if len(f.del) == 0 {
		return
	}
	text := f.r.cleanBytes(f.del)
	lost := f.delLost
	f.del, f.delLost, f.delFull = f.del[:0], 0, false
	if lost > 0 { // even when what was kept is only white space
		f.r.cut(atBody, "tracked deletions are cut at", maxDeletion, 1, lost)
	}
	if text == "" {
		return
	}
	f.r.deleted++
	attrs := map[string]string{gofastcore.AttrNoteType: gofastcore.NoteDeletion}
	if f.delAuthor != "" {
		attrs[gofastcore.AttrAuthor] = f.delAuthor
	}
	if f.delDate != "" {
		attrs[gofastcore.AttrDate] = f.delDate
		if f.delDateKept {
			f.r.keptDates++
		}
	}
	// Its location is the deleted run: from the token of its first
	// character to the end of the token of its last.
	b := gofastcore.Block{Kind: gofastcore.KindNote, Text: text, Attrs: attrs,
		Loc: gofastcore.Location{Offset: f.delFrom, Length: max(f.delTo-f.delFrom, 1)}}
	f.r.holdBlock(&b)
	f.after = append(f.after, later{b: b})
}

// maxDeletion bounds the text of one tracked deletion.
const maxDeletion = 1 << 20

// tableLevel is the nesting depth of tables a paragraph is in; 0 for none.
func tableLevel(p para) int {
	switch {
	case p.itap > 0:
		return int(min(p.itap, 64))
	case p.intbl:
		return 1
	}
	return 0
}

// endPara ends the paragraph being read, with properties p.
func (f *flow) endPara(p para) { f.endParaAt(p, tableLevel(p)) }

func (f *flow) endParaAt(p para, level int) {
	f.flushDel()
	text, spans, hidden := f.t.Finish()
	f.counts()
	marker := ""
	hasMarker := f.marker != nil
	if hasMarker {
		f.r.given(f.marker)
		marker = f.r.cleanMarker(f.marker.String())
		f.r.cutBuf(atBody, "list markers (\\listtext, \\pntext) are cut at", f.marker)
	}
	// Every paragraph of a list counts in it, as Word counts it; where
	// the file gives no \listtext, the label is computed from the list's
	// definition, as go-fast-ooxml and go-fast-msbin compute Word's. An
	// empty paragraph counts and gives no block (below).
	// labelled says the block's label is one written here, whose numbers
	// in a format not known are counted: where the label is then not
	// given, they are taken back (labelNotGiven).
	labelled := false
	if p.ls > 0 {
		label, ok := f.r.listLabel(p)
		if labelled = ok && !hasMarker && label != "" && text != ""; !labelled {
			f.r.labelNotGiven()
		} else {
			// A control character the level's \leveltext gives is left
			// out of the label and counted, as put1 leaves one out of a
			// \listtext and of the text; a code point from U+0080 to
			// U+009F is read as its windows-1252 character, as there
			// (cleanText).
			label = f.r.dropControls(label)
			marker, hasMarker = f.r.cleanMarker(label), true
		}
	}
	if level > 0 {
		f.ensureTables(level)
		f.closeDeeper(level)
		t := f.tables[level-1]
		if f.hasFrom {
			t.place(f.from, f.r.tokTo)
		} else {
			// A cell with no text: the token that ends it.
			t.place(f.r.tokFrom, f.r.tokTo)
		}
		// A list item's label goes before its text. An empty item's
		// label stays the cell's text: a numbered column of a table is
		// numbers only, which Word shows.
		if marker != "" && text != "" {
			text = marker + " " + text
		} else if text == "" {
			text = marker
		}
		t.c.addPara(text, hidden, spans)
		t.after = append(t.after, f.after...)
	} else {
		f.finishTables()
		// An empty paragraph gives no block, a list item with its
		// \listtext or \pntext included: the label alone is no text, as
		// go-fast-ooxml and go-fast-msbin give no block for an empty
		// numbered paragraph.
		switch {
		case text != "":
			b := f.r.paraBlock(f, p, text, spans, hidden, marker, hasMarker)
			if labelled && b.Marker == "" {
				// A title or a subtitle, which has no label.
				f.r.labelNotGiven()
			}
			f.emit(b)
		case !hasMarker && f.inBody() && f.r.paraRule(p):
			// An empty paragraph in a style named Horizontal Line: the
			// style declares a break (core's KindOfStyle).
			// Its place is the token that ends it, the paragraph having
			// no character.
			b := gofastcore.Block{Kind: gofastcore.KindThematicBreak, Origin: gofastcore.OriginNative,
				Loc: gofastcore.Location{Offset: f.r.tokFrom, Length: max(f.r.tokTo-f.r.tokFrom, 1)}}
			f.emit(b)
		}
		f.emitLater(f.after)
		if f.kind == flowBody {
			f.r.held = 0 // all that was held has been added
		}
	}
	f.after = f.after[:0]
	f.anchor, f.marker = "", nil
	f.pnLevel, f.pnOrdered = 0, 0
	f.begun, f.verbatim = false, false
	f.hasFrom = false
}

// loc is the place in the file of the paragraph being ended: from its
// first character's token to the end of the token that ends it.
func (f *flow) loc() gofastcore.Location {
	if !f.hasFrom {
		return gofastcore.Location{}
	}
	return gofastcore.Location{Offset: f.from, Length: max(f.r.tokTo-f.from, 1)}
}

// paraBlock makes the block of a paragraph outside a table. What its
// style declares (core's KindOfStyle, as go-fast-ooxml and go-fast-msbin
// read Word's styles) comes in their order: a title or a subtitle, then an
// outline level, then a list, then a quote or code.
func (r *reader) paraBlock(f *flow, p para, text string, spans []gofastcore.Span, hidden gofastcore.Display, marker string, hasMarker bool) gofastcore.Block {
	b := gofastcore.Block{Kind: gofastcore.KindParagraph, Text: text, Spans: spans, Display: hidden, Loc: f.loc()}
	b.Loc.Anchor = f.anchor
	role, lvl := r.paraKind(p)
	switch {
	case f.verbatim:
		// Read as code from its first character, kept as written.
		b.Kind = gofastcore.KindCode
		return b
	case role == roleTitle:
		b.Kind, b.Level = gofastcore.KindHeading, 1
		b.Attrs = map[string]string{gofastcore.AttrStyle: gofastcore.StyleTitle}
		return b
	case role == roleSubtitle:
		b.Kind, b.Level = gofastcore.KindHeading, 2
		b.Attrs = map[string]string{gofastcore.AttrStyle: gofastcore.StyleSubtitle}
		return b
	case lvl > 0:
		b.Kind, b.Marker = gofastcore.KindHeading, marker
		if lvl > 6 {
			b.Attrs = map[string]string{gofastcore.AttrLevel: strconv.Itoa(lvl)}
			lvl = 6
			r.clamped++
		}
		b.Level = uint8(lvl)
		return b
	}
	if hasMarker || p.ls > 0 {
		b.Kind, b.Marker = gofastcore.KindListItem, marker
		level := int32(1)
		switch {
		case p.ls > 0:
			level = min(max(p.ilvl, 0), 8) + 1
		case f.pnLevel > 0:
			level = min(f.pnLevel, 9)
		}
		b.Level = uint8(level)
		b.Ordered = r.ordered(p, f, marker)
		return b
	}
	switch role {
	case roleQuote:
		b.Kind, b.Level = gofastcore.KindQuote, 1
	case roleCaption:
		b.Kind = gofastcore.KindCaption
	case roleCode:
		b.Kind = gofastcore.KindCode
	}
	return b
}

// ordered says whether a list item is numbered: from the list table, from
// the old-style \pn settings, or from its marker.
func (r *reader) ordered(p para, f *flow, marker string) bool {
	if p.ls > 0 {
		if lv := r.lists.Level(int(p.ls), int(p.ilvl)); lv != nil {
			return lv.Format != "bullet" && lv.Format != "none"
		}
	}
	if f.pnOrdered != 0 {
		return f.pnOrdered > 0
	}
	if marker == "" {
		return false
	}
	c, _ := utf8.DecodeRuneInString(marker)
	return unicode.IsDigit(c) || unicode.IsLetter(c) || c == '('
}

// What a paragraph style declares by its name, as core's KindOfStyle reads
// it.
const (
	roleNone uint8 = iota
	roleTitle
	roleSubtitle
	roleQuote
	roleCaption
	roleCode
	roleRule // a horizontal line
)

// paraRule reports whether a paragraph's style declares a horizontal line
// and the paragraph is not a heading.
func (r *reader) paraRule(p para) bool {
	role, level := r.paraKind(p)
	return role == roleRule && level == 0
}

// paraKind is what a paragraph's style declares, and its outline level
// from 1 (0 for body text): the paragraph's own \outlinelevel, else its
// style's.
func (r *reader) paraKind(p para) (role uint8, level int) {
	role, level = r.styleKind(p.style)
	if p.outline >= 0 && p.outline < 9 {
		level = int(p.outline) + 1
	}
	return role, level
}

// styleKind is what the paragraph style num declares, followed through
// \sbasedon: its kind (a title, a quote, code, ...), its own or that of
// the first style it is based on that declares one; and its outline
// level, from its own \outlinelevel, else a name "heading N", else the
// style it is based on, as go-fast-ooxml reads a Word style. Each style
// is worked out once.
func (r *reader) styleKind(num int32) (role uint8, level int) {
	var chain [16]*style
	n := 0
	for s := num; n < len(chain); n++ {
		st, ok := r.styles[s]
		if !ok || st.char {
			break
		}
		chain[n] = st
		if st.kinded || st.basedOn < 0 || st.basedOn == s {
			n++
			break
		}
		s = st.basedOn
	}
	// From the base up: each style takes what its base declares where it
	// declares nothing itself.
	for i := n - 1; i >= 0; i-- {
		st := chain[i]
		if st.kinded {
			continue
		}
		st.kinded = true
		st.role, st.level = nameKind(st.name.String())
		if st.outline >= 0 && st.outline < 9 {
			st.level = int(st.outline) + 1
		}
		if i+1 < n {
			base := chain[i+1]
			if st.role == roleNone {
				st.role = base.role
			}
			if st.level == 0 {
				st.level = base.level
			}
		}
	}
	if n == 0 {
		return roleNone, 0
	}
	return chain[0].role, chain[0].level
}

// nameKind reads a style's name with core's KindOfStyle. Word writes a
// style's aliases after its name, separated by commas ("heading
// 1,Chapter"), and ends the name with ";".
func nameKind(name string) (role uint8, level int) {
	name = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(name), ";"))
	if i := strings.IndexByte(name, ','); i >= 0 {
		name = name[:i]
	}
	k, ok := gofastcore.KindOfStyle(name)
	if !ok {
		return roleNone, 0
	}
	switch {
	case k.Style == gofastcore.StyleTitle:
		return roleTitle, 0
	case k.Style == gofastcore.StyleSubtitle:
		return roleSubtitle, 0
	case k.Kind == gofastcore.KindHeading:
		return roleNone, int(k.Level)
	case k.Kind == gofastcore.KindQuote:
		return roleQuote, 0
	case k.Kind == gofastcore.KindCaption:
		return roleCaption, 0
	case k.Kind == gofastcore.KindCode:
		return roleCode, 0
	case k.Kind == gofastcore.KindThematicBreak:
		return roleRule, 0
	}
	return roleNone, 0
}

// emit hands a finished block to where the flow's blocks go.
func (f *flow) emit(b gofastcore.Block) {
	switch f.kind {
	case flowHeader, flowFooter:
		switch b.Kind {
		case gofastcore.KindParagraph, gofastcore.KindHeading, gofastcore.KindListItem, gofastcore.KindQuote, gofastcore.KindCaption, gofastcore.KindCode:
			b.Kind = gofastcore.KindHeader
			if f.kind == flowFooter {
				b.Kind = gofastcore.KindFooter
			}
			b.Level, b.Ordered, b.Attrs = 0, false, nil
			b.MarkerInText()
		case gofastcore.KindTable:
			// A table in a header is one block of the header: its rows on
			// lines and its cells parted by tabs, as it reads across the
			// page (core's rule for authors 6, blocktext.Lines.AddTable),
			// as go-fast-ooxml and go-fast-msbin write one. A cell
			// declared hidden is a span of that text.
			var lines blocktext.Lines
			lines.AddTable(b.Table, b.DisplayWhole())
			text, spans, display := lines.Finish()
			if text == "" {
				return
			}
			kind := gofastcore.KindHeader
			if f.kind == flowFooter {
				kind = gofastcore.KindFooter
			}
			b = gofastcore.Block{Kind: kind, Text: text, Spans: spans, Display: display, Loc: b.Loc}
		}
		f.r.furniture(f, b)
	case flowBox:
		if s := f.keeper(); s != nil {
			// Held until the shape ends: its properties, fHidden among
			// them, may follow its text. A text box of no shape is held
			// by its own keeper, which waits in the flow the text box
			// stands in.
			f.r.holdBlock(&b)
			s.cost += heldCost(&b)
			s.boxed = append(s.boxed, boxed{parent: f.parent, b: b})
		} else {
			f.r.add(b)
		}
	case flowFootnote, flowNote:
		f.r.holdBlock(&b)
		f.collected = append(f.collected, later{b: b})
	default:
		f.r.add(b)
	}
}

// keeper is the shape that keeps the blocks of a text box, for a flow
// that is one: the shape the text box is of, or, for a text box of no
// shape that stands in a flow, a shape of its own, made here, that draws
// nothing. That one waits, from the text box's first block on, in the flow
// the text box stands in, where each block of the text box used to be put
// in turn: it stands there where the first of them would, and the flow
// hands it on where its paragraph ends as it hands on a shape that ended
// in it (emitLater), whole and not block by block. So text boxes of no
// shape in one another, such as drawing objects' nested, cost no more
// than their blocks, however deep, as shapes in text boxes do. It is nil
// for a flow that is no text box, and for a text box of no shape that
// stands in no flow, whose blocks are added as they come.
func (f *flow) keeper() *shape {
	if f.kind != flowBox {
		return nil
	}
	if f.shape == nil && f.parent != nil {
		f.shape = &shape{}
		f.parent.after = append(f.parent.after, later{s: f.shape})
	}
	return f.shape
}

// emitLater hands what waited for a paragraph or a table of the flow to
// end to where the flow's blocks go, in the order it came: a block as emit
// hands one, and a shape that ended in the flow, a text box, to the shape
// that keeps the text box's blocks (keeper), which keeps it as a group
// keeps a member (shape.members) and gives its blocks where it gives its
// own; so too the keeper of a text box of no shape that stands in the
// flow. In a flow that is no text box, the blocks of such a shape are
// handed one by one, there being no further to pass them. The cost of
// the shape's blocks is held in one sum, which fits where each of them
// held in turn does. Where it does not fit, reading stops there, and the
// blocks are handed one by one, so that what is held is what fits of
// them.
func (f *flow) emitLater(list []later) {
	for i := range list {
		l := &list[i]
		switch {
		case l.s == nil:
			f.emit(l.b)
		case f.keeper() != nil && (l.s.cost == 0 || f.r.hold(int64(l.s.cost))):
			k := f.keeper()
			k.cost += l.s.cost
			k.members = append(k.members, member{at: len(k.boxed), s: l.s, boxed: true, parent: f.parent})
		case l.s.note && (f.kind == flowFootnote || f.kind == flowNote):
			// A note in a note: none of its blocks is text of the note
			// it stands in, which gives them after its own (merge).
			f.r.hold(int64(l.s.cost))
			f.collected = append(f.collected, later{s: l.s})
		default:
			l.s.flatten(func(b *boxed) { f.emit(b.b) })
		}
		l.s = nil
	}
}

// end finishes the flow: the paragraph left open and the tables.
func (f *flow) end() {
	if f.t.Len() > 0 || f.marker != nil || len(f.del) > 0 {
		f.endPara(f.lastP)
	}
	f.finishTables()
	f.emitLater(f.after)
	f.after = f.after[:0]
	f.counts()
}

// merge ends a footnote or comment flow and returns its text as one block,
// paragraphs separated by line breaks, and what else it held (tables,
// pictures, notes), which follows it.
func (f *flow) merge() (text string, spans []gofastcore.Span, hidden gofastcore.Display, loc gofastcore.Location, rest []later) {
	f.end()
	// The paragraphs are lines of one text, joined by core's Lines: a
	// paragraph hidden whole goes with the line break that sets it apart,
	// so that taking the spans out gives the note shown.
	var lines blocktext.Lines
	for i := range f.collected {
		if f.collected[i].s != nil {
			rest = append(rest, f.collected[i])
			continue
		}
		b := &f.collected[i].b
		switch b.Kind {
		case gofastcore.KindParagraph, gofastcore.KindHeading, gofastcore.KindListItem, gofastcore.KindQuote, gofastcore.KindCaption, gofastcore.KindCode:
			lines.Add(b.Marker, b.Text, b.Spans, b.DisplayWhole())
			// The note's place spans its paragraphs'.
			if l := b.Loc; l.Length > 0 {
				if loc.Length == 0 {
					loc = gofastcore.Location{Offset: l.Offset, Length: l.Length}
				} else {
					end := max(loc.Offset+loc.Length, l.Offset+l.Length)
					loc.Offset = min(loc.Offset, l.Offset)
					loc.Length = end - loc.Offset
				}
			}
		default:
			rest = append(rest, later{b: *b})
		}
	}
	text, spans, hidden = lines.Finish()
	return text, spans, hidden, loc, rest
}

// counts takes what the flow's text builder counted while it cleaned the
// text (go-fast-core's blocktext) into the reader's counts, which the
// document's warnings give.
func (f *flow) counts() {
	t := &f.t
	f.r.removed += t.Removed
	f.r.c1.Mapped += t.Mapped
	f.r.c1.Replaced += t.Replaced
	t.Removed, t.Mapped, t.Replaced = 0, 0, 0
}

// cleanText gives s as text of the output, by go-fast-core's clean, as
// every library of the series cleans prose: trimmed, its ligatures
// written as letters, the control characters with no meaning as text
// removed, and a code point from U+0080 to U+009F read as the
// windows-1252 character of its value. What that removed, read so and
// replaced is counted for the document's warnings.
func (r *reader) cleanText(s string) string {
	return r.cleanBytes([]byte(s))
}

// bufText is cleanText for the text of b, which is given: what writing it
// counted is taken into the document's counts.
func (r *reader) bufText(b *strbuf) string {
	r.given(b)
	return r.cleanText(b.String())
}

// given takes what writing the text of b counted into the document's
// counts, once: its text is given.
func (r *reader) given(b *strbuf) {
	if b != nil {
		r.c1.Add(b.n)
		b.n = clean.Counts{}
	}
}

// cleanBytes is cleanText for bytes.
func (r *reader) cleanBytes(b []byte) string {
	s, n := clean.StringCounts(b, clean.Prose)
	r.removed += n.Removed
	r.c1.Mapped += n.Mapped
	r.c1.Replaced += n.Replaced
	return s
}

// dropControls leaves out of s the control characters put1 leaves out
// of the text, and counts them with those: for text that did not come
// through put1, a label written from a level's \leveltext.
func (r *reader) dropControls(s string) string {
	s, n := withoutControls(s)
	r.removed += n
	return s
}

// withoutControls is s without the control characters put1 leaves out of
// the text (the C0 controls but tab and line feed, and U+007F), and their
// number.
func withoutControls(s string) (string, int) {
	drop := func(c rune) bool { return c < 0x20 && c != '\t' && c != '\n' || c == 0x7F }
	if strings.IndexFunc(s, drop) < 0 {
		return s, 0
	}
	n := 0
	return strings.Map(func(c rune) rune {
		if drop(c) {
			n++
			return -1
		}
		return c
	}, s), n
}

// cleanMarker makes a list marker of the text of \listtext: what is left
// once the tab that ends it and surrounding space are gone.
func (r *reader) cleanMarker(s string) string {
	s = strings.ReplaceAll(r.cleanText(s), "\t", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

// Tables.

type cell struct {
	text   []byte
	hidden gofastcore.Display
	href   string
}

func (c *cell) addPara(text string, hidden gofastcore.Display, spans []gofastcore.Span) {
	if text == "" {
		return
	}
	if len(c.text) > 0 {
		c.text = append(c.text, '\n')
	}
	c.text = append(c.text, text...)
	c.hidden |= hidden
	if c.href == "" {
		for _, s := range spans {
			if s.Href != "" {
				c.href = s.Href
				break
			}
		}
	}
}

type cellDef struct {
	hm, vm uint8 // 1 first of a merge, 2 merged into it
}

type rowDef struct {
	cells  []cellDef
	next   cellDef
	header bool
}

type table struct {
	rows       [][]string
	hidden     []gofastcore.DisplayCells
	details    []gofastcore.CellDetail
	cur        []cell
	c          cell
	merges     []gofastcore.Merge
	vopen      map[int]int
	headerRows int
	pastHeader bool
	after      []later
	// The table's place in the file and the current row's (from the
	// first character of their first paragraph to the end of the last
	// token read in them), and each row's.
	from, to       int64
	hasFrom        bool
	rowFrom, rowTo int64
	rowHas         bool
	rowLocs        []gofastcore.Location
	// cols is the number of cells of the widest row kept, cells that of
	// the cells of the rows kept, and fill that of the empty cells that
	// make the rows a grid of cols columns, whose cost is held (endRow).
	cols        int
	cells, fill int64
}

// place widens the table's place and its row's to [from, to).
func (t *table) place(from, to int64) {
	if !t.hasFrom {
		t.from, t.hasFrom = from, true
	}
	t.to = max(t.to, to)
	if !t.rowHas {
		t.rowFrom, t.rowHas = from, true
	}
	t.rowTo = max(t.rowTo, to)
}

func (f *flow) ensureTables(level int) {
	for len(f.tables) < level {
		f.tables = append(f.tables, &table{vopen: map[int]int{}})
	}
}

func (f *flow) def(level int) *rowDef {
	for len(f.defs) < level {
		f.defs = append(f.defs, rowDef{})
	}
	return &f.defs[level-1]
}

// endCell ends a cell of the table at the given level (\cell, \nestcell).
func (f *flow) endCell(p para, level int) {
	f.endParaAt(p, level)
	t := f.tables[level-1]
	t.cur = append(t.cur, t.c)
	t.c = cell{}
}

// endRow ends a row of the table at the given level (\row, \nestrow).
func (f *flow) endRow(level int) {
	f.ensureTables(level)
	f.closeDeeper(level)
	t := f.tables[level-1]
	if len(t.c.text) > 0 {
		t.cur = append(t.cur, t.c)
		t.c = cell{}
	}
	if len(t.cur) == 0 {
		return
	}
	// The row's place, up to the end of the token that ends it.
	rowLoc := gofastcore.Location{}
	if t.rowHas {
		t.rowTo = max(t.rowTo, f.r.tokTo)
		t.to = max(t.to, t.rowTo)
		rowLoc = gofastcore.Location{Offset: t.rowFrom, Length: max(t.rowTo-t.rowFrom, 1)}
	}
	t.rowHas, t.rowTo = false, 0
	if len(t.rows) >= maxRows {
		t.cur = t.cur[:0]
		f.r.cutItems(atBody, "table rows past %d in one table were not read", maxRows)
		return
	}
	// What the row takes of the text budget by go-fast-core's rule, as
	// blockCost counts it when the table is added: RowCost, CellCost and
	// its text for each cell, and DetailCost and the address for a cell
	// that has a link, which is its detail. The outermost table is given
	// as a grid (table.block): every row has as many cells as the widest,
	// and the empty cells that fill it are cells of the table, which cost
	// CellCost each. They are held here, where a row makes them: a row
	// wider than those before it for each of them, a narrower one for
	// itself, so that one wide row and many narrow ones hold what the
	// grid of them takes before it is made.
	cost := int64(gofastcore.RowCost)
	for _, c := range t.cur {
		cost += int64(gofastcore.CellCost + len(c.text))
		if c.href != "" {
			cost += int64(gofastcore.DetailCost + len(c.href))
		}
	}
	cols, fill := t.cols, int64(0)
	if level == 1 {
		cols = max(cols, len(t.cur))
		fill = int64(cols)*int64(len(t.rows)+1) - t.cells - int64(len(t.cur))
		cost += (fill - t.fill) * gofastcore.CellCost
	}
	if !f.r.hold(cost) {
		// The rows before this one are kept; reading ends here.
		t.cur = t.cur[:0]
		return
	}
	t.cols, t.fill, t.cells = cols, fill, t.cells+int64(len(t.cur))
	def := f.def(level)
	ri := len(t.rows)
	row := make([]string, len(t.cur))
	for i, c := range t.cur {
		row[i] = f.r.cleanBytes(c.text)
		if c.hidden != 0 && row[i] != "" {
			t.hidden = append(t.hidden, gofastcore.DisplayCells{Row: ri, Col: i, RowSpan: 1, ColSpan: 1, Display: c.hidden})
		}
		if c.href != "" {
			t.details = append(t.details, gofastcore.CellDetail{Row: ri, Col: i, Href: c.href})
		}
		var d cellDef
		if i < len(def.cells) {
			d = def.cells[i]
		}
		switch d.vm {
		case 1:
			t.merges = append(t.merges, gofastcore.Merge{Row: ri, Col: i, RowSpan: 1, ColSpan: 1})
			t.vopen[i] = len(t.merges) - 1
		case 2:
			if m, ok := t.vopen[i]; ok {
				t.merges[m].RowSpan++
			}
		default:
			delete(t.vopen, i)
		}
		if d.hm == 1 {
			span := 1
			for j := i + 1; j < len(t.cur) && j < len(def.cells) && def.cells[j].hm == 2; j++ {
				span++
			}
			if m, ok := t.vopen[i]; ok && d.vm == 1 {
				t.merges[m].ColSpan = span
			} else if span > 1 {
				t.merges = append(t.merges, gofastcore.Merge{Row: ri, Col: i, RowSpan: 1, ColSpan: span})
			}
		}
	}
	if def.header && !t.pastHeader {
		t.headerRows++
	} else {
		t.pastHeader = true
	}
	t.rows = append(t.rows, row)
	t.rowLocs = append(t.rowLocs, rowLoc)
	t.cur = t.cur[:0]
}

// maxRows bounds the rows of one table; the text budget bounds them too,
// but a row of empty cells costs little text.
const maxRows = 1 << 20

// closeDeeper ends the tables nested deeper than level, writing each into
// the cell of the table it is in, as lines of text with cells separated by
// tabs.
func (f *flow) closeDeeper(level int) {
	for len(f.tables) > level && len(f.tables) > 1 {
		n := len(f.tables)
		t := f.tables[n-1]
		if len(t.c.text) > 0 || len(t.cur) > 0 {
			f.endRow(n)
		}
		f.tables = f.tables[:n-1]
		outer := f.tables[len(f.tables)-1]
		var lines []string
		var hidden gofastcore.Display
		for _, row := range t.rows {
			lines = append(lines, strings.TrimRight(strings.Join(row, "\t"), "\t"))
		}
		for _, h := range t.hidden {
			hidden |= h.Display
		}
		outer.c.addPara(strings.TrimSpace(strings.Join(lines, "\n")), hidden, nil)
		outer.after = append(outer.after, t.after...)
		if t.hasFrom {
			outer.place(t.from, t.to) // its text is the outer cell's
		}
	}
}

// finishTables ends every open table and emits the outermost one.
func (f *flow) finishTables() {
	if len(f.tables) == 0 {
		return
	}
	f.closeDeeper(1)
	t := f.tables[0]
	if len(t.c.text) > 0 || len(t.cur) > 0 {
		f.endRow(1)
	}
	f.tables = f.tables[:0]
	if b, ok := t.block(); ok {
		f.emit(b)
	}
	f.emitLater(t.after)
}

// block makes the table's block.
func (t *table) block() (gofastcore.Block, bool) {
	if len(t.rows) == 0 {
		return gofastcore.Block{}, false
	}
	cols := 0
	for _, row := range t.rows {
		cols = max(cols, len(row))
	}
	for i, row := range t.rows {
		for len(row) < cols {
			row = append(row, "")
		}
		t.rows[i] = row
	}
	tb := &gofastcore.Table{Rows: t.rows, HeaderRows: t.headerRows, Merges: sanitizeMerges(t.merges, len(t.rows), cols), Display: t.hidden}
	if len(t.details) > 0 {
		tb.Cells = t.details
	}
	b := gofastcore.Block{Kind: gofastcore.KindTable, Table: tb}
	if t.hasFrom {
		b.Loc = gofastcore.Location{Offset: t.from, Length: max(t.to-t.from, 1)}
		for _, l := range t.rowLocs {
			if l != (gofastcore.Location{}) {
				tb.RowLocs = t.rowLocs
				break
			}
		}
	}
	for _, h := range t.hidden {
		b.Display |= h.Display
	}
	return b, true
}

// sanitizeMerges keeps the merges that lie inside the table and do not
// overlap one before them.
func sanitizeMerges(in []gofastcore.Merge, rows, cols int) []gofastcore.Merge {
	if len(in) == 0 {
		return nil
	}
	used := map[[2]int]bool{}
	var out []gofastcore.Merge
	for _, m := range in {
		m.RowSpan = min(m.RowSpan, rows-m.Row)
		m.ColSpan = min(m.ColSpan, cols-m.Col)
		if m.RowSpan < 1 || m.ColSpan < 1 || m.RowSpan*m.ColSpan < 2 {
			continue
		}
		clash := false
		for r := m.Row; r < m.Row+m.RowSpan && !clash; r++ {
			for c := m.Col; c < m.Col+m.ColSpan; c++ {
				if used[[2]int{r, c}] {
					clash = true
					break
				}
			}
		}
		if clash {
			continue
		}
		for r := m.Row; r < m.Row+m.RowSpan; r++ {
			for c := m.Col; c < m.Col+m.ColSpan; c++ {
				used[[2]int{r, c}] = true
			}
		}
		out = append(out, m)
	}
	return out
}

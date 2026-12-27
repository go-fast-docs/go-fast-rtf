// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package reader

import (
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-rtf/internal/nfc"
	"github.com/go-fast-docs/go-fast-rtf/internal/token"
)

// knownStar lists the destinations marked \* that this reader reads.
// Every other one is skipped, as the specification asks of a reader that
// does not know it.
var knownStar = map[string]bool{
	"fldinst": true, "generator": true, "docvar": true, "userprops": true,
	"revtbl": true, "listtable": true, "listoverridetable": true,
	"atnid": true, "atnauthor": true, "annotation": true, "atndate": true,
	"shpinst": true, "shppict": true, "picprop": true, "background": true,
	"objclass": true, "objname": true, "objdata": true, "bkmkstart": true,
	"nesttableprops": true, "pn": true, "ud": true, "template": true,
	"company": true, "manager": true, "category": true, "hlinkbase": true,
	"footnote": true, "header": true, "footer": true,
	"formfield": true, "ffname": true, "ffl": true, "ffentrymcr": true, "ffexitmcr": true,
	"do": true, // a drawing object: its \dptxbxtext is read
	"hl": true, // a hyperlink of a shape's property (pihlShape)
	// A run in a character style, as OpenOffice.org writes it in the body
	// ({\*\cs15\b text}): the group is read as \csN reads without the
	// star, the style applied and its text the paragraph's.
	"cs": true,
}

// unreadStar names the skipped destinations that hold content a reader
// sees, so that a warning can say what was not read: one, and several.
var unreadStar = map[string][2]string{
	"mmath": {"equation", "equations"}, "moMathPara": {"equation", "equations"}, "moMath": {"equation", "equations"},
}

var infoItems = map[string]bool{
	"title": true, "subject": true, "author": true, "operator": true, "keywords": true,
	"comment": true, "doccomm": true, "company": true, "manager": true, "category": true,
	"hlinkbase": true,
}

// specialChar returns the character a control word stands for, if it
// stands for one. A switch, where a map was: it is asked of every control
// word, and most are none of these.
func specialChar(name string) (rune, bool) {
	switch name {
	case "emdash":
		return 0x2014, true
	case "endash":
		return 0x2013, true
	case "bullet":
		return 0x2022, true
	case "lquote":
		return 0x2018, true
	case "rquote":
		return 0x2019, true
	case "ldblquote":
		return 0x201C, true
	case "rdblquote":
		return 0x201D, true
	case "emspace":
		return 0x2003, true
	case "enspace":
		return 0x2002, true
	case "qmspace":
		return 0x2005, true
	case "zwj":
		return 0x200D, true
	case "zwnj":
		return 0x200C, true
	case "ltrmark":
		return 0x200E, true
	case "rtlmark":
		return 0x200F, true
	case "zwbo":
		return 0x200B, true
	case "zwnbo":
		return 0xFEFF, true
	case "line", "softline", "lbr":
		return '\n', true
	case "tab":
		return '\t', true
	}
	return 0, false
}

// word reads a control word.
func (r *reader) word(t *token.Token) {
	g := r.top()
	name, v, has := t.Name, t.Param, t.HasParam
	r.flushBytes()
	first := g.first
	g.first = false
	r.firstWord = first
	if first && g.star && !knownStar[name] && !(g.dest == dStyleSheet && (name == "cs" || name == "ts" || name == "ds")) {
		if what, ok := unreadStar[name]; ok {
			r.unread[what]++
		}
		r.skipGroup()
		return
	}
	if r.ucLeft > 0 {
		r.ucLeft--
		return
	}
	on := !has || v != 0

	if c, ok := specialChar(name); ok {
		if c == '\n' && g.buf == nil && g.flow == nil {
			return
		}
		r.put(c)
		return
	}

	if g.onClose == nil {
		r.control(g, name, v, has, on)
		return
	}
	// The group has begun a destination already. Another one in it stands
	// in the first, as if in a group of its own: both end with the group.
	before, depth := ending{end: g.onClose, flow: g.flow, buf: g.buf, dest: g.dest}, len(r.stack)
	g.onClose = nil
	r.control(g, name, v, has, on)
	switch {
	case len(r.stack) < depth: // the group was skipped
	case g.onClose == nil:
		g.onClose = before.end
	case depth+r.shared >= r.cfg.MaxGroupDepth:
		// Past the depth of groups, it ends where it begins, and what
		// follows is read as what the group held before it.
		r.depthCut = true
		end := g.onClose
		g.onClose = before.end
		end()
		g.flow, g.buf, g.dest = before.flow, before.buf, before.dest
	default:
		g.outer = append(g.outer, before)
		r.shared++
	}
}

// control reads a control word that is no character, in group g.
func (r *reader) control(g *group, name string, v int32, has, on bool) {
	switch g.dest {
	case dFontTbl:
		r.fontWord(name, v)
		return
	case dColorTbl:
		return // colours are not read
	case dStyleSheet:
		r.styleWord(g, name, v, has)
		return
	case dListTable, dListOverrideTable:
		r.listWord(g, name, v, has)
		return
	case dLevelText:
		switch name {
		case "u":
			r.unicode(v)
		case "uc":
			g.uc = max(v, 0)
		}
		return
	case dDate:
		if r.date != nil {
			r.date.set(name, v, has)
		}
		return
	case dPict:
		if r.pict != nil && r.pict.word(name, v) {
			return
		}
	case dInfo:
		if infoItems[name] {
			g.buf = r.infoBuf(name)
			return
		}
		switch name {
		case "creatim", "revtim", "printim", "buptim":
			g.dest = dDate
			r.date = newDate()
			r.dates[name] = r.date
			return
		}
	}

	switch name {
	// The document.
	case "ansi":
		r.setCodePage(1252)
	case "mac":
		r.setCodePage(10000)
	case "pc":
		r.setCodePage(437)
	case "pca":
		r.setCodePage(850)
	case "ansicpg":
		if has && v > 0 {
			r.setCodePage(int(v))
			r.cpNamed = true
		}
	case "deff":
		r.deff = v
		if len(r.stack) > 0 {
			r.stack[0].c.font = v
			g.c.font = v
		}
	case "deflang":
		r.lang = v
	case "uc":
		// Any count the lexer gives (32 bits): skipping costs no more than
		// reading the bytes skipped.
		g.uc = max(v, 0)
	case "u":
		r.unicode(v)
	case "fonttbl":
		g.dest, g.buf = dFontTbl, nil
	case "colortbl":
		g.dest, g.buf = dColorTbl, nil
	case "stylesheet":
		g.dest, g.buf = dStyleSheet, nil
	case "listtable":
		g.dest, g.buf = dListTable, nil
	case "listoverridetable":
		g.dest, g.buf = dListOverrideTable, nil
	case "info":
		g.dest, g.buf = dInfo, nil
	case "revtbl":
		g.dest, g.buf = dRevTbl, nil
	case "generator":
		if r.generator == nil {
			r.generator = newBuf(4096)
		}
		g.dest, g.buf = dBody, r.generator
	case "docvar":
		r.docVar(g)
	case "userprops":
		r.userProps(g)
	case "propname":
		if g.dest != dUserProps {
			break
		}
		r.propDropped = len(r.props)+len(r.userprops) >= maxStoredItems
		if r.propDropped {
			// Its text, with no buffer, goes nowhere.
			r.cutItems(atStore, "custom properties past %d were not read", maxStoredItems)
			g.buf = nil
			break
		}
		r.props = append(r.props, [2]*strbuf{newBuf(maxPropName), newBuf(maxPropValue)})
		g.buf = r.props[len(r.props)-1][0]
	case "staticval":
		if g.dest == dUserProps {
			if r.propDropped {
				g.buf = nil // the value of a property not kept goes nowhere
				break
			}
			if len(r.props) == 0 {
				r.props = append(r.props, [2]*strbuf{newBuf(maxPropName), newBuf(maxPropValue)})
			}
			g.buf = r.props[len(r.props)-1][1]
		}
	case "template":
		b := newBuf(2048)
		g.buf, g.dest = b, dBody
		g.onClose = func() {
			s := strings.ToLower(b.String())
			if strings.Contains(s, "://") || strings.HasPrefix(s, `\\`) {
				r.external++
			}
		}

	// Paragraphs.
	case "pard":
		g.p = defaultPara()
	case "plain":
		g.c = defaultChr()
		g.c.font = r.deff
	case "par":
		r.par(g)
	case "facingp":
		g.facingp = on
	case "titlepg":
		g.titlepg = on
	case "sectd":
		g.titlepg = false
	case "sect", "page", "column":
		if g.flow != nil && g.buf == nil && g.dest == dBody {
			if g.flow.t.Len() > 0 {
				g.flow.endPara(g.para())
			}
		}
	case "s":
		g.p.style = v
		r.applyStyle(&g.c, v, false)
	case "cs":
		r.applyStyle(&g.c, v, true)
	case "lang", "langnp":
		g.c.setLang(v)
	case "outlinelevel":
		g.p.outline = v
	case "ls":
		g.p.ls = v
	case "ilvl":
		g.p.ilvl = v
	case "intbl":
		g.p.intbl = true
	case "itap":
		g.p.itap = max(v, 0)
	case "listtext", "pntext":
		if g.flow != nil {
			g.flow.marker = newBuf(256)
			g.buf, g.dest = g.flow.marker, dBody
		} else {
			g.buf = newBuf(0)
		}
	case "pn":
		g.dest = dWords
	case "pnlvlblt":
		if g.flow != nil {
			g.flow.pnOrdered, g.flow.pnLevel = -1, 1
		}
	case "pnlvlbody":
		if g.flow != nil {
			g.flow.pnLevel = 1
		}
	case "pnlvl":
		if g.flow != nil {
			g.flow.pnLevel = min(max(v, 1), 9)
		}
	case "pndec", "pnucltr", "pnlcltr", "pnucrm", "pnlcrm", "pnord", "pncard", "pnordt":
		if g.flow != nil {
			g.flow.pnOrdered = 1
		}

	// Tables.
	case "cell", "nestcell":
		if g.flow != nil && g.buf == nil {
			level := 1
			if name == "nestcell" {
				level = max(int(min(g.p.itap, 64)), 2)
			}
			g.flow.endCell(g.para(), level)
		}
	case "row", "nestrow":
		if g.flow != nil {
			level := 1
			if name == "nestrow" {
				level = max(int(min(g.p.itap, 64)), 2)
			}
			g.flow.endRow(level)
		}
	case "trowd", "cellx", "clmgf", "clmrg", "clvmgf", "clvmrg", "trhdr":
		r.rowWord(g, name)
	case "nesttableprops":
		g.dest, g.nest = dWords, true
	case "nonesttables", "shprslt", "nonshppict", "ftnsep", "ftnsepc", "aftnsep", "aftnsepc", "ftncn", "aftncn":
		r.skipGroup()

	// Characters.
	case "b":
		g.c.bold = on
	case "i":
		g.c.italic = on
	case "ul", "uld", "uldash", "uldashd", "uldashdd", "uldb", "ulhwave", "ulldash", "ulth", "ulthd", "ulthdash", "ulthdashd", "ulthdashdd", "ulthldash", "ululdbwave", "ulw", "ulwave":
		g.c.ul = on
	case "ulnone":
		g.c.ul = false
	case "strike", "striked":
		g.c.strike = on
	case "super":
		g.c.sup, g.c.sub = true, false
	case "sub":
		g.c.sub, g.c.sup = true, false
	case "nosupersub":
		g.c.sup, g.c.sub = false, false
	case "v":
		g.c.hidden = on
	case "f":
		g.c.font = v
	case "deleted":
		g.c.deleted = on
	case "revised":
		if on {
			r.inserted++
		}
	case "revauthdel":
		g.c.revDel = v
	case "revdttmdel":
		g.c.dttmDel = v
	case "xe", "tc", "tcn":
		r.openEntry(g, name)

	// Notes.
	case "footnote":
		r.noteFlow(g, flowFootnote)
	case "ftnalt":
		if g.flow != nil && g.flow.kind == flowFootnote {
			g.flow.endnote = true
		}
	case "chftn":
		if g.flow != nil && g.flow.kind == flowFootnote {
			g.flow.autoMark = true
		}
	case "annotation":
		r.noteFlow(g, flowNote)
	case "atnid", "atnauthor":
		b := newBuf(1024)
		g.buf, g.dest = b, dBody
		g.onClose = func() {
			if name == "atnid" {
				r.atnID = r.cleanText(b.String())
				r.atnIDCut = b
			} else {
				r.atnAuthor = r.cleanText(b.String())
				r.atnAuthorCut = b
			}
		}
	case "atndate":
		b := newBuf(32)
		g.buf, g.dest = b, dBody
		f := g.flow
		g.onClose = func() {
			if f != nil && f.kind == flowNote {
				r.given(b)
				f.date, f.dateKept = r.commentDate(b.String())
				r.cutBuf(atBody, "comment dates (\\atndate) are cut at", b)
			}
		}
	case "header", "headerl", "headerr", "headerf", "footer", "footerl", "footerr", "footerf":
		kind := flowHeader
		if strings.HasPrefix(name, "footer") {
			kind = flowFooter
		}
		f := &flow{r: r, kind: kind}
		// A header of left pages shows only with \facingp, one of the
		// first page only with \titlepg in its section: otherwise the
		// document's settings switch it off, as go-fast-ooxml and
		// go-fast-msbin read Word's.
		switch name[len(name)-1] {
		case 'l':
			f.off = !g.facingp
		case 'f':
			f.off = !g.titlepg
		}
		g.flow, g.buf, g.dest, g.p = f, nil, dBody, defaultPara()
		g.onClose = f.end
	case "bkmkstart":
		b := newBuf(256)
		g.buf, g.dest = b, dBody
		f := g.flow
		g.onClose = func() {
			if f != nil && f.t.Len() == 0 && f.anchor == "" {
				f.anchor = r.bufText(b)
				r.cutBuf(atBody, "bookmark names are cut at", b)
			}
		}

	// Fields.
	case "field":
		r.openField(g)
	case "fldinst":
		if n := len(r.fields); n > 0 {
			fl := r.fields[n-1]
			g.buf, g.dest = fl.instr, dBody
			g.onClose = func() { fl.href = r.fieldHref(fl.instr.String()) }
		} else {
			r.skipGroup()
		}
	case "fldrslt":
		if n := len(r.fields); n > 0 {
			fl := r.fields[n-1]
			fl.inResult = true
			before := r.puts
			g.onClose = func() {
				fl.inResult = false
				fl.resultText += r.puts - before
			}
			if fl.inInstr {
				g.buf = newBuf(0)
			} else if r.opts.Spans && fl.href != "" {
				g.href = fl.href
			}
		}

	// Shapes, pictures and objects.
	case "shp", "shpgrp":
		r.openShape(g)
	case "shpinst", "shppict", "ud", "result":
	case "shptxt", "dptxbxtext": // \dptxbxtext: the text box of a Word 6/95 drawing object
		f := &flow{r: r, kind: flowBox, parent: g.flow}
		if s := r.shape; s != nil && s.flow == g.flow {
			// The text box of the shape being read: it stands in the
			// shape, with no other flow between them. A text box inside
			// the shape's own text box (a drawing object's there, or one
			// in a footnote of it) is not the shape's: its text is that of
			// the flow it stands in, after the paragraph it stands in.
			// (Taken for the shape's, its blocks were kept until the
			// shape ended and then given to that flow, which had ended:
			// they were lost.)
			f.shape = s
			s.textBox = true
		}
		g.flow, g.buf, g.dest, g.p = f, nil, dBody, defaultPara()
		g.onClose = f.end
	case "sp":
		r.openSp(g)
	case "hl":
		if r.sp == nil {
			r.skipGroup()
			break
		}
		r.sp.hl = &hlink{src: newBuf(clean.MaxAddress), loc: newBuf(clean.MaxAddress)}
		g.dest, g.buf = dWords, nil
	case "hlsrc", "hlloc", "hlfr":
		g.buf, g.dest = newBuf(0), dBody
		if sp := r.sp; sp != nil && sp.hl != nil {
			switch name {
			case "hlsrc":
				g.buf = sp.hl.src
			case "hlloc":
				g.buf = sp.hl.loc
			}
		}
	case "sn", "sv":
		if r.sp != nil {
			g.buf = r.sp.name
			if name == "sv" {
				g.buf = r.sp.value
			}
		} else {
			g.buf = newBuf(0)
		}
		g.dest = dBody
	case "picprop":
		g.dest = dWords
	case "background":
		g.dest = dWords
	case "pict":
		r.openPict(g)
	case "object":
		r.openObject(g)
	case "objemb", "objlink", "objautlink", "objsub", "objpub", "objicemb", "objhtml", "objocx":
		if r.obj != nil {
			r.obj.kind = name
		}
	case "objclass", "objname":
		if r.obj != nil {
			g.buf = r.obj.class
			if name == "objname" {
				g.buf = r.obj.name
			}
			g.dest = dBody
		} else {
			r.skipGroup()
		}
	case "objdata":
		if r.obj != nil {
			g.dest = dObjData
			r.obj.start(r)
		} else {
			r.skipGroup()
		}
	case "upr":
		g.uprSkip = true
	case "formfield":
		r.openFormField(g)
	case "fftype", "ffres", "ffdefres":
		if ff := r.form; ff != nil && has {
			switch name {
			case "fftype":
				ff.typ = v
			case "ffres":
				ff.res, ff.hasRes = v, true
			default:
				ff.defRes = v
			}
		}
	case "ffname", "ffl", "ffentrymcr", "ffexitmcr":
		if ff := r.form; ff != nil {
			b := newBuf(4096)
			g.buf, g.dest = b, dBody
			g.onClose = func() {
				s := r.bufText(b)
				switch {
				case name == "ffname":
					ff.name = s
					r.cutBuf(atBody, "form field names are cut at", b)
				case name == "ffentrymcr" || name == "ffexitmcr":
					// The macro the field runs on entry or on exit: its
					// name; its code is not in the file.
					r.cutBuf(atBody, "form field macro names are cut at", b)
					if name == "ffentrymcr" {
						ff.entryMacro = s
					} else {
						ff.exitMacro = s
					}
				case len(ff.choices) < maxChoices:
					r.cutBuf(atBody, "form field choices are cut at", b)
					if s != "" {
						ff.choices = append(ff.choices, s)
					}
				case s == "":
				default:
					r.cutItems(atBody, "form field choices past %d in one field were not read", maxChoices)
				}
				if name == "ffl" && len(ff.entries) < maxChoices {
					// The entries are counted as the file lists them, one
					// with no text too: \ffres and \ffdefres count so.
					ff.entries = append(ff.entries, s)
				}
			}
		} else {
			r.skipGroup()
		}
	default:
		// The number format of footnotes (\ftnnar, \ftnnchi, ...) and of
		// endnotes (\aftnnrlc, ...).
		if format, endnote, ok := nfc.NoteFormat(name); ok {
			if endnote {
				r.endFmt = format
			} else {
				r.ftnFmt = format
			}
		}
	}
}

// apply gives c what style st sets.
func (c *chr) apply(st *style) {
	if st.lang != 0 {
		c.lang = st.lang
	}
	if st.has == 0 && st.vert == vertUnset {
		return
	}
	is := func(prop uint8) bool { return st.on&prop != 0 }
	if st.has&propHidden != 0 {
		c.hidden = is(propHidden)
	}
	if st.has&propBold != 0 {
		c.bold = is(propBold)
	}
	if st.has&propItalic != 0 {
		c.italic = is(propItalic)
	}
	if st.has&propUnderline != 0 {
		c.ul = is(propUnderline)
	}
	if st.has&propStrike != 0 {
		c.strike = is(propStrike)
	}
	switch st.vert {
	case vertBaseline:
		c.sup, c.sub = false, false
	case vertSuper:
		c.sup, c.sub = true, false
	case vertSub:
		c.sup, c.sub = false, true
	}
}

// maxChoices bounds the choices of one drop-down form field.
const maxChoices = 1024

// formField is the settings of a form field being read (\*\formfield).
type formField struct {
	name    string
	choices []string
	// typ is \fftype: 0 a text field, 1 a check box, 2 a drop-down list.
	typ int32
	// res is \ffres, the field's result (for a check box, 1 ticked and
	// 0 not; 25 says the default, \ffdefres, is the result); hasRes says
	// the file gives one.
	res    int32
	hasRes bool
	defRes int32
	// entries holds the entries of a drop-down list (\*\ffl) as the file
	// lists them, one with no text too (choices leaves those out), up to
	// maxChoices: \ffres and \ffdefres name one by its number, from 0.
	entries []string
	// entryMacro and exitMacro name the macros the field runs on entry
	// and on exit (\ffentrymcr, \ffexitmcr).
	entryMacro, exitMacro string
}

// Attributes of a form field's note that name the macros it runs.
const (
	attrEntryMacro = "entry_macro"
	attrExitMacro  = "exit_macro"
)

// macros counts the macros the field names.
func (ff *formField) macros() int {
	n := 0
	for _, m := range [...]string{ff.entryMacro, ff.exitMacro} {
		if m != "" {
			n++
		}
	}
	return n
}

// nameMacros gives the macros the field names on its note's attributes.
func (ff *formField) nameMacros(attrs map[string]string) {
	if ff.entryMacro != "" {
		attrs[attrEntryMacro] = ff.entryMacro
	}
	if ff.exitMacro != "" {
		attrs[attrExitMacro] = ff.exitMacro
	}
}

// checked reports whether the field is a ticked check box: its result,
// or its default where the result is 25 or not given.
func (ff *formField) checked() bool {
	if ff.typ != 1 {
		return false
	}
	if !ff.hasRes || ff.res == 25 {
		return ff.defRes == 1
	}
	return ff.res == 1
}

// noResult is the \ffres that says the field has no result of its own
// and shows its default, \ffdefres, as Word writes it for a field that was
// never changed: the value [MS-DOC] gives the same meaning in a .doc
// file's form field data (FFData, iRes 25).
const noResult = 25

// chosen is the entry a drop-down list (\fftype2) shows: the one \ffres
// names, counted from 0; else, where the file gives no \ffres or gives
// 25 for a list that has no entry 25 (noResult; Word's lists hold 25
// entries at most), the one \ffdefres names, which is the first where the
// file gives none. ok is false where it is no drop-down list, or the
// entry named is not among those kept of the list, or has no text:
// nothing is guessed.
func (ff *formField) chosen() (text string, ok bool) {
	if ff.typ != 2 {
		return "", false
	}
	n := ff.defRes
	if ff.hasRes && (ff.res != noResult || len(ff.entries) > noResult) {
		n = ff.res
	}
	if n < 0 || int(n) >= len(ff.entries) || ff.entries[n] == "" {
		return "", false
	}
	return ff.entries[n], true
}

// openFormField reads \*\formfield: a form field's name, the values a
// drop-down list offers and the state of a check box. They belong to the
// field whose instruction holds them, which gives them after its own note
// (formBlocks); outside a field they are given where they are read.
func (r *reader) openFormField(g *group) {
	ff := &formField{}
	r.form = ff
	g.dest, g.buf = dWords, nil
	var f *field
	if n := len(r.fields); n > 0 && !r.fields[n-1].inResult {
		f = r.fields[n-1]
		f.form = ff
	}
	at := g.at
	g.onClose = func() {
		r.form = nil
		// Counted as active content, once for the field, a field that
		// runs a macro; the macros are given on the field's note.
		if ff.macros() > 0 {
			r.formMacros++
		}
		if f == nil {
			for _, b := range r.formBlocks(ff, r.groupLoc(at)) {
				r.deliver(r.top().flow, b)
			}
			r.macrosNotGiven(ff)
		}
	}
}

// macrosNotGiven counts a form field whose macros no field note carries
// (a form field outside a field's instruction, or a field whose note is
// not made), once, in input.unread_content, worded as go-fast-msbin words
// a presentation's action whose target is not given.
func (r *reader) macrosNotGiven(ff *formField) {
	if ff.macros() > 0 {
		r.unread[[2]string{"field that runs a macro (what it runs)", "fields that run a macro (what they run)"}]++
	}
}

// formBlocks gives what a form field adds after its field's note, as
// go-fast-ooxml gives a Word form field's: a drop-down list's values as
// a note of type choices, and a ticked check box as a paragraph
// "checked" with Attrs["control"] "checkbox", each with the field's name
// in Attrs["field"] and at loc, the field's location.
func (r *reader) formBlocks(ff *formField, loc gofastcore.Location) []gofastcore.Block {
	var out []gofastcore.Block
	if len(ff.choices) > 0 {
		out = append(out, gofastcore.Block{Kind: gofastcore.KindNote, Text: strings.Join(ff.choices, "\n"), Loc: loc,
			Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteChoices}})
	}
	if ff.checked() {
		out = append(out, gofastcore.Block{Kind: gofastcore.KindParagraph, Text: "checked", Loc: loc,
			Attrs: map[string]string{"control": "checkbox"}})
	}
	if ff.name != "" {
		for i := range out {
			out[i].Attrs[gofastcore.AttrField] = ff.name
		}
	}
	return out
}

// par ends a paragraph, or in a plain-text destination begins a new line.
func (r *reader) par(g *group) {
	switch {
	case g.buf != nil:
		g.buf.addRune('\n')
	case g.flow != nil && g.dest == dBody:
		g.flow.endPara(g.para())
	}
}

func (r *reader) fontWord(name string, v int32) {
	switch name {
	case "f":
		r.fontNamed()
		r.curFont = v
		r.fontName = r.fontName[:0]
		if _, ok := r.fonts[v]; !ok {
			if len(r.fonts) < maxDefs {
				r.setFont(v, font{})
			} else {
				r.fontDropped = true // counted where its entry ends: ";" (text) or close
			}
		}
	case "fcharset":
		f, ok := r.fonts[r.curFont]
		if ok && f.cpg == 0 {
			f.cp = charset.ForCharset(int(v))
			r.setFont(r.curFont, f)
		}
	case "cpg":
		if f, ok := r.fonts[r.curFont]; ok && v > 0 {
			f.cp, f.cpg = int(v), int(v)
			r.setFont(r.curFont, f)
		}
	}
}

// styleWord reads a control word of a style definition.
func (r *reader) styleWord(g *group, name string, v int32, has bool) {
	st := g.style
	if st == nil {
		return
	}
	on := v != 0 || !has
	switch name {
	case "s":
		st.num = v
	case "cs", "ds", "ts":
		st.num, st.char, st.cs = v, true, name == "cs"
	case "outlinelevel":
		st.outline = v
	case "sbasedon":
		st.basedOn = v
	case "lang", "langnp":
		if statesLanguage(v) {
			st.lang = v
		}
	case "v":
		st.set(propHidden, on)
	case "b":
		st.set(propBold, on)
	case "i":
		st.set(propItalic, on)
	case "ul", "uld", "uldash", "uldashd", "uldashdd", "uldb", "ulhwave", "ulldash", "ulth", "ulthd", "ulthdash", "ulthdashd", "ulthdashdd", "ulthldash", "ululdbwave", "ulw", "ulwave":
		st.set(propUnderline, on)
	case "ulnone":
		st.set(propUnderline, false)
	case "strike", "striked":
		st.set(propStrike, on)
	case "super":
		st.vert = vertSuper
	case "sub":
		st.vert = vertSub
	case "nosupersub":
		st.vert = vertBaseline
	}
}

// The character properties a style may set.
const (
	propHidden uint8 = 1 << iota
	propBold
	propItalic
	propUnderline
	propStrike
)

// What a style sets of the vertical position of text.
const (
	vertUnset int8 = iota
	vertBaseline
	vertSuper
	vertSub
)

// set records that the style sets prop, and to what.
func (st *style) set(prop uint8, on bool) {
	st.has |= prop
	if on {
		st.on |= prop
	} else {
		st.on &^= prop
	}
}

// applyStyle gives c the character formatting that style num sets, or
// that a style it is based on sets, the base first. A character style
// (\csN) gives hidden text (\v), and bold, italic, underline,
// strikethrough and the vertical position, which are spans as if set on
// the run, as go-fast-ooxml gives a run's character style. A paragraph
// style (\sN) gives hidden text only: the rest of its formatting
// describes the whole paragraph and is not inline. The two kinds of
// style are in two tables.
func (r *reader) applyStyle(c *chr, num int32, char bool) {
	table := r.styles
	if char {
		table = r.cstyles
	}
	var chain [16]*style
	n := 0
	for s := num; n < len(chain); n++ {
		st, ok := table[s]
		if !ok || st.char != char {
			break
		}
		chain[n] = st
		if st.basedOn < 0 || st.basedOn == s {
			n++
			break
		}
		s = st.basedOn
	}
	for i := n - 1; i >= 0; i-- {
		st := chain[i]
		if st == nil {
			continue
		}
		if char {
			c.apply(st)
			continue
		}
		if st.has&propHidden != 0 {
			// A paragraph style's formatting describes the whole
			// paragraph and is not given as spans, as go-fast-ooxml and
			// go-fast-msbin give a Word style's; only what it declares
			// of the display, hidden text, applies to the run.
			c.hidden = st.on&propHidden != 0
		}
		if st.lang != 0 {
			// The language it states is the text's until a \lang of the
			// text's own: a list label is written in it (listLanguage).
			c.lang = st.lang
		}
	}
}

// maxCellDefs bounds the cell definitions of one row. The cells past them
// are read; only their merges are not known.
const maxCellDefs = 4096

// rowWord reads the control words that define a table row.
func (r *reader) rowWord(g *group, name string) {
	f := g.flow
	if f == nil {
		return
	}
	level := 1
	if g.nest {
		level = max(int(min(g.p.itap, 64)), 2)
	}
	d := f.def(level)
	switch name {
	case "trowd":
		*d = rowDef{cells: d.cells[:0]}
	case "cellx":
		if len(d.cells) < maxCellDefs {
			d.cells = append(d.cells, d.next)
		} else {
			r.cutItems(atBody, "cell definitions (\\cellx) past %d in one row were not read; the cells past them are given without merges", maxCellDefs)
		}
		d.next = cellDef{}
	case "clmgf":
		d.next.hm = 1
	case "clmrg":
		d.next.hm = 2
	case "clvmgf":
		d.next.vm = 1
	case "clvmrg":
		d.next.vm = 2
	case "trhdr":
		d.header = true
	}
}

// noteFlow makes the group a footnote or a comment.
func (r *reader) noteFlow(g *group, kind flowKind) {
	parent := g.flow
	f := &flow{r: r, kind: kind, parent: parent}
	if kind == flowNote {
		f.author = r.atnAuthor
		// The cut of the author is reported, also when only white space
		// was kept and the ID is used instead.
		cut := r.atnAuthorCut
		if f.author == "" && (cut == nil || !cut.full) {
			cut = r.atnIDCut
		}
		if f.author == "" {
			f.author = r.atnID
			r.given(r.atnIDCut)
		} else {
			r.given(r.atnAuthorCut)
		}
		r.cutBuf(atBody, "comment authors are cut at", cut)
		r.atnAuthor, r.atnID, r.atnAuthorCut, r.atnIDCut = "", "", nil, nil
	}
	g.flow, g.buf, g.dest, g.p = f, nil, dBody, defaultPara()
	g.onClose = func() { r.endNote(f, parent) }
}

func (r *reader) endNote(f *flow, parent *flow) {
	text, spans, hidden, loc, rest := f.merge()
	// The note and what follows it are kept as a shape keeps its blocks, and
	// handed on whole: notes in one another cost no more than their
	// blocks, however deep.
	k := &shape{note: true}
	var out []boxed
	if text != "" {
		b := gofastcore.Block{Text: text, Spans: spans, Display: hidden, Loc: loc}
		if f.kind == flowNote {
			b.Kind = gofastcore.KindNote
			b.Attrs = map[string]string{gofastcore.AttrNoteType: gofastcore.NoteComment}
			if f.author != "" {
				b.Attrs[gofastcore.AttrAuthor] = f.author
			}
			if f.date != "" {
				b.Attrs[gofastcore.AttrDate] = f.date
				if f.dateKept {
					r.keptDates++
				}
			}
		} else {
			b.Kind = gofastcore.KindFootnote
		}
		out = append(out, boxed{parent: parent, b: b})
	}
	if f.kind == flowFootnote && f.autoMark {
		if f.endnote {
			r.endNum++
			if len(out) > 0 {
				out[0].b.Marker = r.noteNumber(r.endNum, r.endFmt)
			}
		} else {
			r.ftnNum++
			if len(out) > 0 {
				out[0].b.Marker = r.noteNumber(r.ftnNum, r.ftnFmt)
			}
		}
	}
	k.own = out
	for i := range out {
		k.cost += heldCost(&out[i].b)
	}
	for i := range rest {
		l := &rest[i]
		if l.s != nil {
			k.cost += l.s.cost
			k.members = append(k.members, member{at: len(k.boxed), s: l.s})
			continue
		}
		k.cost += heldCost(&l.b)
		k.boxed = append(k.boxed, boxed{parent: parent, b: l.b})
	}
	switch {
	case len(k.own)+len(k.boxed)+len(k.members) == 0:
	case parent != nil:
		if k.cost > 0 {
			r.hold(int64(k.cost))
		}
		parent.after = append(parent.after, later{s: k})
	default:
		k.flatten(func(b *boxed) { r.add(b.b) })
	}
}

// noteNumber writes the number n of a footnote or an endnote in the
// document's format for them, by go-fast-core's numbering, as
// go-fast-ooxml writes a note's number. A format the numbering does not
// know is written in decimal, and counted
// (text.numbering_format_unknown).
func (r *reader) noteNumber(n int, format string) string {
	if !numbering.Known(format) {
		r.unknownFormats.Add(format, 1)
	}
	return numbering.FormatNumber(n, format)
}

func (r *reader) docVar(g *group) {
	name, value := newBuf(maxPropName), newBuf(maxPropValue)
	g.dest, g.buf = dDocVar, nil
	g.kids = []*strbuf{name, value}
	g.onClose = func() {
		n, v := r.bufText(name), r.bufText(value)
		kept := len(r.docvars) < maxStoredItems
		if kept {
			r.cutBuf(atStore, "document variable names are cut at", name)
			r.cutBuf(atStore, "document variable values are cut at", value)
		}
		text := n + ": " + v
		switch {
		case n == "" && v == "":
			return
		case v == "":
			text = n
		case n == "":
			text = v
		}
		if kept {
			r.docvars = append(r.docvars, [2]string{text, n})
		} else {
			r.cutItems(atStore, "document variables past %d were not read", maxStoredItems)
		}
	}
}

// maxStoredItems bounds the document variables, and the custom
// properties, that are kept.
const maxStoredItems = 1 << 14

// The bounds of the name and the value of a document variable or a
// custom property.
const (
	maxPropName  = 1 << 10
	maxPropValue = 1 << 16
)

func (r *reader) userProps(g *group) {
	g.dest, g.buf = dUserProps, nil
	r.props, r.propDropped = r.props[:0], false
	g.onClose = func() {
		for _, p := range r.props {
			n, v := r.bufText(p[0]), r.bufText(p[1])
			kept := len(r.userprops) < maxStoredItems
			if kept {
				r.cutBuf(atStore, "custom property names are cut at", p[0])
				r.cutBuf(atStore, "custom property values are cut at", p[1])
			}
			if n == "" && v == "" {
				continue
			}
			text := n + ": " + v
			if v == "" {
				text = n
			}
			if kept {
				r.userprops = append(r.userprops, [2]string{text, n})
			} else {
				r.cutItems(atStore, "custom properties past %d were not read", maxStoredItems)
			}
		}
		r.props = r.props[:0]
	}
}

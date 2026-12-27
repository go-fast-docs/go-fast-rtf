// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package reader

import (
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/langid"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-core/symbol"
)

// The definitions of lists: the list table (\listtable), each \list with
// up to nine \listlevel, and the list overrides (\listoverridetable),
// which paragraphs name by \ls and which say which list they use and what
// they change of it (\lfolevel). They are read into go-fast-core's
// numbering.Lists, which counts and writes the labels the same for
// go-fast-ooxml, go-fast-msbin and this library. What only RTF has, the
// raw \leveltext and the code page it is decoded in, stays here.

// maxLabelLen bounds the characters of a label's template, as
// go-fast-msbin bounds them.
const maxLabelLen = 64

// listDef is a list being read.
type listDef struct {
	id    int32
	hasID bool
	def   numbering.Definition
	raws  [numbering.MaxLevels]levelRaw
	n     int // levels read
}

// overrideDef is a list override being read.
type overrideDef struct {
	listID  int32
	hasList bool
	ls      int32
	inst    numbering.Instance
	raws    [numbering.MaxLevels]levelRaw
	k       int  // the \lfolevel being read, from 1; 0 before the first
	startAt bool // the \lfolevel being read overrides the start (\listoverridestartat)
}

// ltUnit is a character of \leveltext: a byte as the file writes it (\'hh
// or text), to be decoded in the level's code page, or a character of
// \uN.
type ltUnit struct {
	r      rune
	isByte bool
}

// levelRaw is what this library keeps of a level until its template is
// written: \leveltext as read, and the code page of the level's font (0
// for the document's); and the language the level states for its number
// (\lang, \langnp among its character properties; 0 for none), which is
// kept with the list (keepLangs).
type levelRaw struct {
	raw  []ltUnit
	cp   int
	lang int32
}

// listWord reads a control word of the list table or the list overrides.
func (r *reader) listWord(g *group, name string, v int32, has bool) {
	on := !has || v != 0
	switch name {
	case "list":
		if g.dest != dListTable {
			return
		}
		l := &listDef{}
		r.curList, r.curLevel, r.curRaw = l, nil, nil
		r.groupClose(g, func() {
			if r.curList == l {
				r.curList, r.curLevel, r.curRaw = nil, nil, nil
			}
			if !l.hasID {
				return
			}
			if _, ok := r.lists.Definitions[int(l.id)]; ok || len(r.lists.Definitions) < maxDefs {
				for i := range l.def.Levels {
					r.template(&l.def.Levels[i], &l.raws[i])
				}
				r.lists.Definitions[int(l.id)] = &l.def
				keepLangs(&r.listLang, int(l.id), &l.raws)
			} else {
				r.cutItems(atBody, "lists past %d in the list table were not read; whether their items are numbered is taken from their markers", maxDefs)
			}
		})
	case "listlevel":
		r.curLevel, r.curRaw = nil, nil
		switch o := r.curOverride; {
		case g.dest == dListTable && r.curList != nil && r.curList.n < numbering.MaxLevels:
			l := r.curList
			r.curLevel, r.curRaw = &l.def.Levels[l.n], &l.raws[l.n]
			l.n++
		case g.dest == dListOverrideTable && o != nil && o.k > 0 && o.k <= numbering.MaxLevels:
			lv := &numbering.Level{}
			o.inst.Override[o.k-1].Level = lv
			r.curLevel, r.curRaw = lv, &o.raws[o.k-1]
		}
		if r.curLevel != nil {
			*r.curLevel, *r.curRaw = numbering.NewLevel(), levelRaw{}
		}
	case "levelnfc", "levelnfcn":
		if lv := r.curLevel; lv != nil {
			lv.Format = numbering.FormatOfCode(int(v))
		}
	case "levelstartat":
		if lv := r.curLevel; lv != nil {
			lv.Start = int(v)
		}
		if o := r.curOverride; o != nil && o.startAt && o.k > 0 && o.k <= numbering.MaxLevels {
			ov := &o.inst.Override[o.k-1]
			ov.Start, ov.HasStart = int(v), true
		}
	case "levelnorestart":
		if lv := r.curLevel; lv != nil && on {
			lv.Restart = 0
		}
	case "levellegal":
		if lv := r.curLevel; lv != nil {
			lv.Legal = on
		}
	case "lang", "langnp":
		// The language of the number, among the level's character
		// properties: the label is written in it (listLanguage).
		if raw := r.curRaw; raw != nil && statesLanguage(v) {
			raw.lang = v
		}
	case "f":
		// The font of the label decides what a bullet is.
		if lv := r.curLevel; lv != nil {
			f := r.fonts[v]
			lv.Font, r.curRaw.cp = symbolName(f.sym), f.cp
		}
	case "leveltext":
		if raw := r.curRaw; raw != nil {
			g.dest = dLevelText
			raw.raw = raw.raw[:0]
			r.levelText = raw
			r.groupClose(g, func() {
				if r.levelText == raw {
					r.levelText = nil
				}
			})
		}
	case "listid":
		if g.dest == dListTable && r.curList != nil {
			r.curList.id, r.curList.hasID = v, true
		} else if g.dest == dListOverrideTable && r.curOverride != nil {
			r.curOverride.listID, r.curOverride.hasList = v, true
		}
	case "listoverride":
		if g.dest != dListOverrideTable {
			return
		}
		o := &overrideDef{}
		r.curOverride, r.curLevel, r.curRaw = o, nil, nil
		r.groupClose(g, func() {
			if r.curOverride == o {
				r.curOverride, r.curLevel, r.curRaw = nil, nil, nil
			}
			if !o.hasList || o.ls <= 0 {
				return
			}
			if _, ok := r.lists.Instances[int(o.ls)]; ok || len(r.lists.Instances) < maxDefs {
				o.inst.Definition = int(o.listID)
				for i := range o.inst.Override {
					if lv := o.inst.Override[i].Level; lv != nil {
						r.template(lv, &o.raws[i])
					}
				}
				r.lists.Instances[int(o.ls)] = &o.inst
				keepLangs(&r.lsLang, int(o.ls), &o.raws)
			} else {
				r.cutItems(atBody, "list overrides (\\ls) past %d were not read; whether their items are numbered is taken from their markers", maxDefs)
			}
		})
	case "ls":
		if r.curOverride != nil {
			r.curOverride.ls = v
		}
	case "lfolevel":
		if o := r.curOverride; o != nil {
			o.k++
			o.startAt = false
			r.curLevel, r.curRaw = nil, nil
		}
	case "listoverridestartat":
		if o := r.curOverride; o != nil {
			o.startAt = true
		}
	}
}

// groupClose runs f when the group a control word begins ends. A word that
// does not begin its group ends nothing.
func (r *reader) groupClose(g *group, f func()) {
	if r.firstWord && len(r.stack) > 1 {
		g.onClose = f
	}
}

// template writes the template of a level from its \leveltext, as
// go-fast-msbin writes Word's: the first character is the length, a
// character below 9 stands for the number of that level (%1 to %9),
// and a "%" of the text is left out, which would read as a number.
// Bytes are decoded in the code page of the level's font, or of the
// document; in a symbol font they are the font's codes, which
// label.Bullet translates.
func (r *reader) template(lv *numbering.Level, lr *levelRaw) {
	if !lv.Set || len(lr.raw) == 0 {
		return
	}
	units := lr.raw
	lr.raw = nil
	rest := units[1:]
	if n := int(units[0].r); n >= 0 && n <= len(rest) {
		rest = rest[:n]
	} else if k := len(rest); k > 0 && rest[k-1].r == ';' {
		rest = rest[:k-1]
	}
	bullet := lv.Format == "bullet"
	cp := lr.cp
	if cp == 0 {
		cp = r.ansicpg
	}
	var sb strings.Builder
	var pend []byte
	flush := func() {
		if len(pend) == 0 {
			return
		}
		if lv.Font != "" {
			for _, b := range pend {
				sb.WriteRune(rune(b))
			}
		} else {
			s, _ := charset.DecodeCodePage(cp, pend)
			sb.WriteString(s)
		}
		pend = pend[:0]
	}
	for i, u := range rest {
		if i >= maxLabelLen {
			break
		}
		switch {
		case u.r < 9 && !bullet:
			flush()
			sb.WriteString("%" + strconv.Itoa(int(u.r)+1))
		case u.r == '%' && !bullet:
		case u.isByte:
			pend = append(pend, byte(u.r))
		default:
			flush()
			sb.WriteRune(u.r)
		}
	}
	flush()
	lv.Text = sb.String()
}

// levelByte adds a byte of \leveltext.
func (r *reader) levelByte(b byte) {
	if lr := r.levelText; lr != nil && len(lr.raw) <= maxLabelLen {
		lr.raw = append(lr.raw, ltUnit{r: rune(b), isByte: true})
	}
}

// levelPage is the code page of the bytes of \leveltext, as far as the
// file has named it there.
func (r *reader) levelPage() int {
	if lr := r.levelText; lr != nil && lr.cp != 0 {
		return lr.cp
	}
	return r.ansicpg
}

// levelRune adds a character of \leveltext given by \uN.
func (r *reader) levelRune(c rune) {
	if lr := r.levelText; lr != nil && len(lr.raw) <= maxLabelLen {
		lr.raw = append(lr.raw, ltUnit{r: c})
	}
}

// symbolName is the name of a symbol font, which label.Bullet reads, or
// "" for an ordinary font.
func symbolName(f symbol.Font) string {
	switch f {
	case symbol.Symbol:
		return "Symbol"
	case symbol.Wingdings:
		return "Wingdings"
	case symbol.Wingdings2:
		return "Wingdings 2"
	case symbol.Wingdings3:
		return "Wingdings 3"
	case symbol.Webdings:
		return "Webdings"
	}
	return ""
}

// listLabel advances the list of a paragraph with properties p (\ls,
// \ilvl) and returns its label, as Word numbers it; ok is false where the
// list or the level is not defined. A number of the label whose format the
// numbering does not know is written in decimal and counted
// (reader.unknownFormats); labelNotGiven takes it back.
func (r *reader) listLabel(p para) (marker string, ok bool) {
	if p.ls <= 0 || p.ilvl < 0 || p.ilvl >= numbering.MaxLevels {
		return "", false
	}
	r.lists.Language = r.listLanguage(p)
	marker, _, ok = r.num.Next(r.lists, int(p.ls), int(p.ilvl))
	return marker, ok
}

// labelNotGiven takes back, from the numbers written in decimal for a
// format not known, those of the label listLabel returned last: the label
// is not given (the paragraph has a label of the file's, or no text), and
// only the numbers of labels given are counted.
func (r *reader) labelNotGiven() {
	for _, format := range r.num.LastUnknown() {
		r.unknownFormats.Add(format, -1)
	}
}

// keepLangs keeps, in m under id, the languages the levels of a list or
// of a list override state for their numbers, and nothing for one that
// states none: a definition read again replaces the one before it whole.
func keepLangs(m *map[int]*[numbering.MaxLevels]int32, id int, raws *[numbering.MaxLevels]levelRaw) {
	stated := false
	for i := range raws {
		stated = stated || raws[i].lang != 0
	}
	if !stated {
		delete(*m, id)
		return
	}
	if *m == nil {
		*m = map[int]*[numbering.MaxLevels]int32{}
	}
	langs := new([numbering.MaxLevels]int32)
	for i := range raws {
		langs[i] = raws[i].lang
	}
	(*m)[id] = langs
}

// statesLanguage reports whether the value of \lang or \langnp names a
// language. 1024 does not: it marks text that is not proofed (Word
// writes \lang1024 with \noproof, and the text's language in \langnp
// where it differs from what the text had), so it leaves the language as
// it was; nor does 0 or a negative value.
func statesLanguage(v int32) bool { return v > 0 && v != 1024 }

// setLang reads \lang or \langnp, which the specification gives as one
// property written twice (\langnp for the readers that know \noproof):
// the last one that states a language counts.
func (c *chr) setLang(v int32) {
	if statesLanguage(v) {
		c.lang = v
	}
}

// listLanguage is the language the label of a paragraph with properties
// p is written in (numbering.Lists.Language), which the formats made of
// a language's words write differently (\levelnfc 5, 6 and 7: ordinal,
// cardinal text, ordinal text): the language the file states for the
// number's text, as the first of
//
//   - the level's own, \lang among the character properties of its
//     \listlevel (of the list override's level, where it gives one), which
//     format the number;
//   - the paragraph's, the \lang in effect where the paragraph ends (its
//     mark, whose character properties a number takes where the level
//     states none), be it the text's own or that of its style (\s, \cs),
//     which applies until the text states another;
//   - the document's, \deflang, which is what \plain sets.
//
// What RTF forces to differ from a format that states a tag, as .docx
// does: a language is a Windows language identifier here, so it is given
// as the tag go-fast-core's langid has for it (the table of [MS-LCID]),
// as Metadata.Language is; an identifier langid names no tag gives none.
// Nothing is guessed from the text. With no language stated anywhere the
// label is English, as it was.
func (r *reader) listLanguage(p para) string {
	lang := p.lang
	if inst := r.lists.Instances[int(p.ls)]; inst != nil && p.ilvl >= 0 && p.ilvl < numbering.MaxLevels {
		var langs *[numbering.MaxLevels]int32
		if lv := inst.Override[p.ilvl].Level; lv != nil && lv.Set {
			langs = r.lsLang[int(p.ls)]
		} else {
			langs = r.listLang[inst.Definition]
		}
		if langs != nil && langs[p.ilvl] != 0 {
			lang = langs[p.ilvl]
		}
	}
	if lang == 0 {
		lang = r.lang
	}
	tag, _ := langid.Tag(uint32(lang))
	return tag
}

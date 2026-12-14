package reader

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/fieldcode"
	"github.com/go-fast-docs/go-fast-core/langid"
	"github.com/go-fast-docs/go-fast-core/symbol"
)

// displayOf returns what the file declares about the display of text with
// character properties c: DisplayHidden for hidden text (\v), set on the
// run or by a style. A picture standing in that text carries it too, on
// every block it gives (openPict, pict.mark), and so does what a shape
// anchored there itself gives (openShape): this function reads it for
// all three. The other declaration in RTF, a shape's fHidden, is
// applied to the shape's blocks when it ends (openShape). \webhidden hides text
// only in Web Layout and on web pages, a condition, so it is not reported.
func displayOf(c *chr) gofastcore.Display {
	if c.hidden {
		return gofastcore.DisplayHidden
	}
	return 0
}

// revAuthor names the author of a revision from the revision table.
func (r *reader) revAuthor(i int32) string {
	if i < 0 || int(i) >= len(r.revs) {
		return ""
	}
	return r.revs[i]
}

// dttm turns a date in the packed DTTM form RTF uses for revisions and
// comments into ISO 8601, as go-fast-msbin reads Word's. Zero is no date:
// "" and ok. A value that is not a date (a month 0 or 13, a day its month
// does not have, an hour past 23) gives "" and not ok: it is not made
// into another date.
func dttm(v int32) (iso string, ok bool) {
	if v == 0 {
		return "", true
	}
	u := uint32(v)
	minute, hour, day := int(u&0x3F), int((u>>6)&0x1F), int((u>>11)&0x1F)
	month, year := int((u>>16)&0xF), 1900+int((u>>20)&0x1FF)
	if !validDate(year, month, day) || hour > 23 || minute > 59 {
		return "", false
	}
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:00", year, month, day, hour, minute), true
}

// validDate reports whether the calendar has the day: a month of 1 to 12
// and a day that month has in that year.
func validDate(year, month, day int) bool {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Day() == day && int(t.Month()) == month
}

// noteDate reads the packed date of a tracked deletion (\revdttmdel) for
// its note's Attrs["date"]. One that is not a date is kept as written,
// the number in decimal, and kept says so: it is counted where the note
// is given (reader.keptDates).
func noteDate(v int32) (date string, kept bool) {
	iso, ok := dttm(v)
	if !ok {
		return strconv.Itoa(int(v)), true
	}
	return iso, false
}

// commentDate reads the date of a comment (\atndate), a packed date
// written in decimal, as noteDate reads a deletion's: text that is not a
// number of 32 bits, or whose number is not a date, is kept as written.
func (r *reader) commentDate(text string) (date string, kept bool) {
	text = r.cleanText(text)
	if text == "" {
		return "", false
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil || n < math.MinInt32 || n > math.MaxUint32 {
		return text, true
	}
	iso, ok := dttm(int32(uint32(n)))
	if !ok {
		return text, true
	}
	return iso, false
}

// formatNumber writes a note number in the document's numbering format.
func formatNumber(n int, format string) string {
	switch format {
	case "roman", "ROMAN":
		s := roman(n)
		if format == "ROMAN" {
			return strings.ToUpper(s)
		}
		return s
	case "alpha", "ALPHA":
		s := ""
		for m := n; m > 0; m = (m - 1) / 26 {
			s = string(rune('a'+(m-1)%26)) + s
		}
		if format == "ALPHA" {
			return strings.ToUpper(s)
		}
		return s
	}
	return strconv.Itoa(n)
}

func roman(n int) string {
	if n <= 0 || n >= 4000 {
		return strconv.Itoa(n)
	}
	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"m", "cm", "d", "cd", "c", "xc", "l", "xl", "x", "ix", "v", "iv", "i"}
	var b strings.Builder
	for i, v := range vals {
		for n >= v {
			b.WriteString(syms[i])
			n -= v
		}
	}
	return b.String()
}

// Metadata.

// dateBuf is a date of \info being read: the numbers of its control
// words, and the words as written.
type dateBuf struct {
	yr, mo, dy, hr, min, sec int32
	// raw holds the date as written: its control words (\yr, \mo, \dy,
	// \hr, \min, \sec) in the order of the file, each with its number as
	// the lexer reads it, "\yr2024\mo13\dy1". It is what a date that
	// cannot be read is kept as. store is its first store, which the
	// words of a date fit in.
	raw   strbuf
	store [64]byte
}

// newDate is a date to read the control words of.
func newDate() *dateBuf {
	d := &dateBuf{}
	d.raw = strbuf{b: d.store[:0], limit: maxDateWords}
	return d
}

// maxDateWords bounds a date of \info as written (dateBuf.raw); the six
// words of a date take 60 bytes at most.
const maxDateWords = 256

func (d *dateBuf) set(name string, v int32, has bool) {
	switch name {
	case "yr":
		d.yr = v
	case "mo":
		d.mo = v
	case "dy":
		d.dy = v
	case "hr":
		d.hr = v
	case "min":
		d.min = v
	case "sec":
		d.sec = v
	default:
		return
	}
	var store [48]byte
	word := append(append(store[:0], '\\'), name...)
	if has {
		word = strconv.AppendInt(word, int64(v), 10)
	}
	d.raw.addRun(word)
}

// What a date of \info is.
const (
	dateNone    = iota // not written, or all zero
	dateRead           // a date
	dateWritten        // written, and not a date that can be read
)

// time reads the date. A date whose numbers are all zero is no date, as
// Word writes \printim for a document never printed and as
// go-fast-msbin reads a FILETIME of zero: dateNone, and nothing is said.
// Any other that the calendar does not have (a month 13, a 31 February: it
// is not rolled over into March) or with a time of day there is not is
// dateWritten: it is kept as written (raw) and said.
func (d *dateBuf) time() (time.Time, int) {
	if d == nil || d.yr == 0 && d.mo == 0 && d.dy == 0 && d.hr == 0 && d.min == 0 && d.sec == 0 {
		return time.Time{}, dateNone
	}
	if d.yr < 1 || d.yr > 9999 || !validDate(int(d.yr), int(d.mo), int(d.dy)) ||
		d.hr < 0 || d.hr > 23 || d.min < 0 || d.min > 59 || d.sec < 0 || d.sec > 59 {
		return time.Time{}, dateWritten
	}
	return time.Date(int(d.yr), time.Month(d.mo), int(d.dy), int(d.hr), int(d.min), int(d.sec), 0, time.UTC), dateRead
}

func (r *reader) infoBuf(name string) *strbuf {
	b, ok := r.info[name]
	if !ok {
		b = newBuf(64 << 10)
		r.info[name] = b
	}
	return b
}

// metadata fills in the document's metadata from what \info held.
func (r *reader) metadata() {
	m := &r.doc.Metadata
	get := func(name string) string {
		if b, ok := r.info[name]; ok {
			r.cutBuf(atDoc, "metadata items (\\info) are cut at", b)
			return strings.ReplaceAll(r.cleanText(b.String()), "\n", " ")
		}
		return ""
	}
	m.Title, m.Subject = get("title"), get("subject")
	if a := get("author"); a != "" {
		m.Authors = []string{a}
	}
	if k := get("keywords"); k != "" {
		m.Keywords = []string{k}
	}
	if lang, ok := langid.Tag(uint32(r.lang)); ok {
		m.Language = lang
	}
	extra := map[string]string{}
	for _, k := range []string{"operator", "company", "manager", "category", "comment", "doccomm", "hlinkbase"} {
		if v := get(k); v != "" {
			extra[k] = v
		}
	}
	// The dates, in a fixed order. One that is not a date that can be
	// read fills nothing: it is kept as written under its control word,
	// and said in the words go-fast-ooxml, go-fast-odf and go-fast-pdf say
	// it in.
	for _, word := range [...]string{"creatim", "revtim", "printim", "buptim"} {
		d := r.dates[word]
		switch t, what := d.time(); what {
		case dateRead:
			switch word {
			case "creatim":
				m.Created = t
			case "revtim":
				m.Modified = t
			case "printim":
				extra["printed"] = t.Format("2006-01-02T15:04:05")
			case "buptim":
				extra["backed_up"] = t.Format("2006-01-02T15:04:05")
			}
		case dateWritten:
			extra[word] = d.raw.String()
			r.cutBuf(atDoc, "dates of \\info kept as written are cut at", &d.raw)
			r.doc.Warn(gofastcore.SeverityInfo, gofastcore.WarnInputRepaired,
				fmt.Sprintf("%s is not a date that can be read; it is kept as written in Metadata.Extra[%q]", "the \\"+word+" of the document information", word))
		}
	}
	if r.generator != nil {
		gen := strings.TrimSpace(strings.TrimSuffix(r.cleanText(r.generator.String()), ";"))
		// The program that wrote the file is metadata only (core's
		// README, the stored kinds), as every go-fast library gives it.
		m.Application = gen
		r.cutBuf(atDoc, "the generator (\\*\\generator) is cut at", r.generator)
	}
	for _, dv := range r.docvars {
		r.addStored(dv[0], gofastcore.StoredDocumentVariable, dv[1])
	}
	for _, p := range r.userprops {
		r.addStored(p[0], gofastcore.StoredCustomProperty, p[1])
	}
	if len(extra) > 0 {
		m.Extra = extra
	}
}

// Fields.

type field struct {
	instr    *strbuf
	href     string
	inInstr  bool // the field is inside another field's instruction
	inResult bool // its result (\fldrslt) is being read
	linked   bool // its result holds a linked object (\objlink, \objautlink)
	pictured bool // its result holds a picture linked to a file (pibFlags)
	parent   *field
	form     *formField // the form field its instruction holds (\*\formfield)
	// resultText counts the characters its result gave (reader.puts): a
	// SYMBOL field whose result gave none gives its character itself
	// (symbolField).
	resultText int
}

// linkHref is where what is being read links to when it is in the result
// of a HYPERLINK field: the innermost field whose result is being read
// that has an address. A field whose instruction is being read is not a
// link there.
func (r *reader) linkHref() string {
	for i := len(r.fields) - 1; i >= 0; i-- {
		f := r.fields[i]
		if !f.inResult {
			return ""
		}
		if f.href != "" {
			return f.href
		}
	}
	return ""
}

// maxFieldCode bounds the instruction of one field.
const maxFieldCode = 32 << 10

// maxFieldDepth bounds how deeply fields may nest.
const maxFieldDepth = 256

func (r *reader) openField(g *group) {
	f := &field{instr: newBuf(maxFieldCode)}
	for i := len(r.fields) - 1; i >= 0; i-- {
		if r.fields[i].instr == g.buf && g.buf != nil {
			f.inInstr, f.parent = true, r.fields[i]
			break
		}
	}
	if len(r.fields) >= maxFieldDepth {
		r.skipGroup()
		r.cutItems(atBody, "fields nested deeper than %d were not read", maxFieldDepth)
		return
	}
	r.fields = append(r.fields, f)
	at := g.at
	g.onClose = func() {
		r.fields = r.fields[:len(r.fields)-1]
		code := strings.ReplaceAll(r.cleanText(f.instr.String()), "\n", " ")
		r.cutBuf(atBody, "field instructions are cut at", f.instr)
		nested := f.inInstr && f.parent != nil
		if nested && f.form != nil && f.parent.form == nil {
			f.parent.form, f.form = f.form, nil // given with the field it is written into
		}
		top := r.top()
		noted := false
		if !nested && f.resultText == 0 && fieldcode.Type(code) == "SYMBOL" {
			r.symbolField(top, code, at)
		}
		if !nested && f.resultText == 0 && f.form != nil {
			// A drop-down form field whose result holds no text: the
			// entry chosen is in its data, and is the text the document
			// shows where the field stands, as go-fast-ooxml reads a
			// FORMDROPDOWN field's.
			if text, ok := f.form.chosen(); ok {
				r.fieldText(top, text, at)
			}
		}
		if code != "" {
			// Every field is counted by its own instruction, a field
			// nested in another's instruction too, as go-fast-msbin and
			// go-fast-ooxml count it. The parent's type is its own first
			// word, so the nested field written into it is not counted
			// again.
			r.fieldWarnings(code, f.linked, f.pictured)
			if nested {
				for _, c := range "{ " + code + " }" {
					f.parent.instr.addRune(c)
				}
			} else if top.flow != nil {
				b := r.fieldNote(code, r.groupLoc(at))
				if f.form != nil && f.form.name != "" {
					// A form field's note names it (\*\ffname), as
					// go-fast-ooxml names a Word form field's.
					b.Attrs[gofastcore.AttrField] = f.form.name
				}
				if f.form != nil {
					// And the macros it runs on entry and on exit.
					f.form.nameMacros(b.Attrs)
				}
				top.flow.after = append(top.flow.after, later{b: b})
				noted = true
			}
		}
		if f.form != nil && !noted {
			r.macrosNotGiven(f.form)
		}
		if f.form != nil {
			for _, b := range r.formBlocks(f.form, r.groupLoc(at)) {
				r.deliver(top.flow, b)
			}
		}
	}
}

// symbolField puts the character of a SYMBOL field whose result holds no
// text in the text where the field stands: Word writes such a field with
// an empty result ({\field{\*\fldinst SYMBOL 168 \\f "Wingdings" \\s 12}
// {\fldrslt\f10\fs24}}), so the character is in the instruction alone.
// g is the field's group, whose character properties are those of the
// field's place: the character takes its formatting, its display reasons
// and its link from them, as a character typed there would, and a
// paragraph it begins begins at the field's group (at).
func (r *reader) symbolField(g *group, code string, at int64) {
	text, cp, missed, ok := r.symbolFieldText(code)
	if !ok {
		return
	}
	for range missed {
		r.miss(cp)
	}
	r.fieldText(g, text, at)
}

// fieldText puts text that a field's data gives, its result holding none,
// in the text where the field stands. g is the field's group, whose
// character properties are those of the field's place: the text takes its
// formatting, its display reasons and its link from them, as text typed
// there would, and a paragraph it begins begins at the field's group (at).
func (r *reader) fieldText(g *group, text string, at int64) {
	if f := g.flow; f != nil && g.buf == nil && g.dest == dBody && !r.cfg.DropBody && !g.c.deleted && !f.hasFrom {
		f.from, f.hasFrom = at, true
	}
	for _, c := range text {
		r.put(c)
	}
}

// symbolFieldText reads the instruction of a SYMBOL field ([ECMA-376]
// part 1, 17.16.5, SYMBOL): the character's code, in decimal or in hexadecimal
// after "0x", and its switches. It gives the character the field shows:
//
//   - with \f naming a font core's symbol knows (Symbol, Wingdings,
//     Wingdings 2, Wingdings 3, Webdings), the character the font draws
//     for the code, a code of 0x20 to 0xFF or of 0xF020 to 0xF0FF by its
//     low byte (symbol.Code), as text typed in the font is read; a code
//     the font gives no character for is U+FFFD, counted in
//     text.unmapped_glyphs;
//   - else with \u, the Unicode character of that code point;
//   - else with \j, the character the code is in code page 932
//     (Shift-JIS), one byte or two;
//   - else (\a, or no switch), the character the code, a byte, is in the
//     document's code page.
//
// \h (the line's height) and \s (the size) say nothing of the character.
// ok is false where the instruction gives no character: no code that can
// be read, or one that is not a byte where a byte is asked for. missed
// characters of text are U+FFFD, to be counted in code page cp (miss).
func (r *reader) symbolFieldText(code string) (text string, cp, missed int, ok bool) {
	words := fieldWords(code)
	var (
		font                    string
		num                     int64 = -1
		unicode, ansi, shiftJIS bool
	)
	for i := 1; i < len(words); i++ {
		w := words[i]
		if len(w) == 2 && w[0] == '\\' {
			switch w[1] | 0x20 {
			case 'f':
				if i+1 < len(words) {
					font = words[i+1]
					i++
				}
			case 's':
				i++
			case 'u':
				unicode = true
			case 'a':
				ansi = true
			case 'j':
				shiftJIS = true
			}
			continue
		}
		if num < 0 {
			base, digits := 10, w
			if len(w) > 2 && w[0] == '0' && w[1]|0x20 == 'x' {
				base, digits = 16, w[2:]
			}
			n, err := strconv.ParseUint(digits, base, 32)
			if err != nil {
				return "", 0, 0, false
			}
			num = int64(n)
		}
	}
	if num < 0 {
		return "", 0, 0, false
	}
	if sym := symbol.ByName(font); sym != symbol.None && num <= 0xFFFF {
		if b, isCode := symbol.Code(rune(num)); isCode {
			if c, mapped := sym.Rune(b); mapped {
				return string(c), 0, 0, true
			}
			return string(rune(unmapped)), charset.Symbol, 1, true
		}
	}
	switch {
	case unicode:
		switch {
		case num >= 0xD800 && num < 0xE000:
			return string(rune(unmapped)), -1, 1, true // half of a pair alone, as \uN gives it
		case num > 0x10FFFF:
			return string(rune(unmapped)), 0, 0, true
		}
		return string(rune(num)), 0, 0, true
	case shiftJIS && !ansi:
		cp = 932
	default:
		cp = r.ansicpg
	}
	var raw []byte
	switch {
	case num <= 0xFF:
		raw = []byte{byte(num)}
	case cp == 932 && num <= 0xFFFF:
		raw = []byte{byte(num >> 8), byte(num)}
	default:
		return "", 0, 0, false
	}
	text, missed = charset.DecodeCodePage(cp, raw)
	return text, cp, missed, true
}

// fieldNote makes the note of a field instruction or an index or
// table-of-contents entry. It carries no display reason: the file keeps
// such text without showing it, and says nothing more about it. It is
// stored data of kind field_code, so Markdown and text leave it out unless
// asked for, as for a Word document read from .docx.
func (r *reader) fieldNote(text string, loc gofastcore.Location) gofastcore.Block {
	b := gofastcore.Block{Kind: gofastcore.KindNote, Text: text, Loc: loc,
		Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteField,
			gofastcore.AttrStored: gofastcore.StoredFieldCode}}
	r.holdBlock(&b) // it waits for its paragraph to end
	return b
}

// entryWords are the destinations of index and table-of-contents entries,
// with the name of the Word field each stands for.
var entryWords = map[string]string{"xe": "XE", "tc": "TC", "tcn": "TC"}

// openEntry reads an index or table-of-contents entry, which is not shown
// where it stands. Its text becomes a field note after the paragraph, as
// Word writes it, "XE entry".
func (r *reader) openEntry(g *group, name string) {
	if g.buf != nil {
		return // an entry inside another destination's text
	}
	b := newBuf(maxFieldCode)
	f := g.flow
	g.buf = b
	at := g.at
	g.onClose = func() {
		if f == nil {
			return
		}
		r.cutBuf(atBody, "index and table-of-contents entries are cut at", b)
		text := strings.ReplaceAll(r.cleanText(b.String()), "\n", " ")
		if text == "" {
			return
		}
		f.after = append(f.after, later{b: r.fieldNote(entryWords[name]+" "+text, r.groupLoc(at))})
	}
}

// fieldWarnings counts a field that refers outside the file, asks
// another program for data, runs a macro when clicked (MACROBUTTON),
// sends code to the printer (PRINT) or
// is a link whose address runs a script (a HYPERLINK field to a
// javascript: or vbscript: address, fieldcode.ScriptLink), by its type
// and instruction as core's fieldcode reads them, the same in .doc,
// .docx and .rtf. A LINK field whose result is a linked
// object (linked), or an INCLUDEPICTURE field whose result is a picture
// linked to a file (pictured), is one place with what it shows, which is
// counted (core's README, input.external_reference), as go-fast-msbin and
// go-fast-ooxml count them.
func (r *reader) fieldWarnings(code string, linked, pictured bool) {
	typ := fieldcode.Type(code)
	switch fieldcode.KindOf(typ) {
	case fieldcode.External:
		if typ == "LINK" && linked || typ == "INCLUDEPICTURE" && pictured {
			return
		}
		r.external++
	case fieldcode.Active:
		r.dde++
	case fieldcode.Macro:
		r.macroButtons++
	case fieldcode.Print:
		r.printFields++
	}
	if fieldcode.ScriptLink(code) {
		r.scriptLinks++
	}
}

// fieldWords splits a field instruction into its words; a quoted string
// is one word, without its quotes, and a doubled backslash in it is one.
func fieldWords(code string) []string {
	var out []string
	var cur strings.Builder
	in, any := false, false
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case c == '"':
			in, any = !in, true
		case c == '\\' && in && i+1 < len(code) && code[i+1] == '\\':
			cur.WriteByte('\\')
			i++
		case (c == ' ' || c == '\t' || c == '\n') && !in:
			if any {
				out = append(out, cur.String())
				cur.Reset()
				any = false
			}
		default:
			cur.WriteByte(c)
			any = true
		}
		if len(out) > 64 {
			break
		}
	}
	if any {
		out = append(out, cur.String())
	}
	return out
}

// fieldHref is where a HYPERLINK field links to.
func (r *reader) fieldHref(code string) string {
	words := fieldWords(code)
	if len(words) == 0 || !strings.EqualFold(words[0], "HYPERLINK") {
		return ""
	}
	url, anchor := "", ""
	for i := 1; i < len(words); i++ {
		w := words[i]
		switch {
		case w == `\l`:
			if i+1 < len(words) {
				anchor = words[i+1]
				i++
			}
		case w == `\o` || w == `\t`:
			i++
		case strings.HasPrefix(w, `\`) && len(w) == 2:
		case url == "":
			url = w
		}
	}
	// Word writes \l "#" for no place at all.
	if anchor = strings.TrimPrefix(anchor, "#"); anchor != "" {
		url += "#" + anchor
	}
	return r.cleanText(url)
}

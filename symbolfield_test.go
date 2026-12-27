// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/symbol"
)

// TestSymbolFieldCharacter checks that a SYMBOL field whose result holds
// no text gives its character in the text where the field stands, as Word
// writes one ({\field{\*\fldinst SYMBOL 168 \\f "Wingdings" \\s 12}
// {\fldrslt\f10\fs24}}): the character a symbol font draws for the code,
// by core's symbol; with \u the code point; with \a or no switch the byte
// in the document's code page; with \j in code page 932. A result that
// has text stays as written, and the field's note stays.
func TestSymbolFieldCharacter(t *testing.T) {
	sym := func(f symbol.Font, code byte) string {
		c, ok := f.Rune(code)
		if !ok {
			t.Fatalf("core's symbol has no character for %#x", code)
		}
		return string(c)
	}
	field := func(instr, result string) string {
		return `{\field{\*\fldinst ` + instr + `}{\fldrslt` + result + `}}`
	}
	for _, c := range []struct {
		name, body, want string
	}{
		{"Wingdings, as Word writes it", `a ` + field(`SYMBOL 168 \\f "Wingdings" \\s 12`, `\f2\fs24`) + ` b`, "a " + sym(symbol.Wingdings, 168) + " b"},
		{"Symbol, hexadecimal", field(`SYMBOL 0xB1 \\f "Symbol"`, `\f1`) + `2`, sym(symbol.Symbol, 0xB1) + "2"},
		{"Symbol, a code of the private range", field(`SYMBOL 61617 \\f "Symbol" \\h`, ``) + `2`, sym(symbol.Symbol, 0xB1) + "2"},
		{"Wingdings 2, the name in another case", field(`symbol 163 \\F "wingdings 2"`, ``) + ` x`, sym(symbol.Wingdings2, 163) + " x"},
		{"a code point", `5 ` + field(`SYMBOL 8364 \\u`, ``), "5 \u20ac"},
		{"a code point in hexadecimal", field(`SYMBOL 0x20AC \\u`, ``) + ` 5`, "\u20ac 5"},
		{"a code point of a symbol font", field(`SYMBOL 61617 \\u \\f "Symbol"`, ``) + `2`, sym(symbol.Symbol, 0xB1) + "2"},
		{"a byte of the document's code page", field(`SYMBOL 233 \\a`, ``) + `t`, "\u00e9t"},
		{"no switch", field(`SYMBOL 167`, ``) + ` 2`, "\u00a7 2"},
		{"an ordinary font", field(`SYMBOL 167 \\f "Times New Roman" \\s 10`, `\f0`) + ` 2`, "\u00a7 2"},
		{"code page 932, one byte", field(`SYMBOL 177 \\j`, ``) + `.`, "\uff71."},
		{"code page 932, two bytes", field(`SYMBOL 0x82A0 \\j`, ``) + `.`, "\u3042."},
		{"no result group", `{\field{\*\fldinst SYMBOL 168 \\f "Wingdings"}} b`, sym(symbol.Wingdings, 168) + " b"},
		{"a result with text stays as written", field(`SYMBOL 168 \\f "Wingdings"`, `\f2\'a8`) + ` b`, sym(symbol.Wingdings, 168) + " b"},
		{"a result with other text stays as written", field(`SYMBOL 168 \\f "Wingdings"`, ` shown`) + ` b`, "shown b"},
		{"no code", `a` + field(`SYMBOL \\f "Wingdings"`, ``) + `b`, "ab"},
		{"a code that is not a byte", `a` + field(`SYMBOL 300`, ``) + `b`, "ab"},
		{"another field", `a` + field(`PAGE`, ``) + `b`, "ab"},
	} {
		src := `{\rtf1\ansi\ansicpg1252\deff0{\fonttbl{\f0 Times New Roman;}{\f1\fcharset2 Symbol;}{\f2\fcharset2 Wingdings;}}` +
			`\pard ` + c.body + `\par}`
		doc := extract(t, src, nil)
		var texts, notes []string
		for _, b := range blocks(doc) {
			if b.Kind == gofastcore.KindNote {
				notes = append(notes, b.Text)
			} else {
				texts = append(texts, b.Text)
			}
		}
		if len(texts) != 1 || texts[0] != c.want {
			t.Errorf("%s: text %q, want %q", c.name, texts, c.want)
		}
		if len(notes) != 1 || !strings.Contains(src, strings.ReplaceAll(notes[0], `\`, `\\`)) {
			t.Errorf("%s: field notes %q, want the instruction", c.name, notes)
		}
		if w := doc.Parts[0].Warnings; len(w) != 0 {
			t.Errorf("%s: warnings %+v", c.name, w)
		}
	}
}

// TestSymbolFieldPlace checks that the character of a SYMBOL field takes
// what is declared of text where the field stands: the formatting and the
// display reasons of its place, and the link of a HYPERLINK field's
// result it stands in; that a paragraph it begins is traced to the
// field's group; and that a code its font gives no character for is
// U+FFFD, counted in text.unmapped_glyphs as text in the font is.
func TestSymbolFieldPlace(t *testing.T) {
	box, _ := symbol.Wingdings.Rune(168)
	field := `{\field{\*\fldinst SYMBOL 168 \\f "Wingdings" \\s 12}{\fldrslt\f2\fs24}}`
	src := `{\rtf1\ansi\deff0{\fonttbl{\f0 Times;}{\f2\fcharset2 Wingdings;}}` +
		`\pard ` + field + ` Yes\par` +
		`\pard a {\b ` + field + `} b\par` +
		`\pard a {\v ` + field + `} b\par` +
		`\pard {\field{\*\fldinst HYPERLINK "https://example.org/"}{\fldrslt ` + field + `}}\par` +
		`\pard x {\field{\*\fldinst SYMBOL 128 \\f "Symbol"}{\fldrslt}}\par}`
	doc := extract(t, src, &gofastcore.Options{Spans: true})
	var bs []gofastcore.Block
	for _, b := range blocks(doc) {
		if b.Kind != gofastcore.KindNote {
			bs = append(bs, b)
		}
	}
	if len(bs) != 5 {
		t.Fatalf("%d paragraphs, want 5:\n%s", len(bs), dump(doc))
	}
	if want := string(box) + " Yes"; bs[0].Text != want {
		t.Errorf("paragraph 0: %q, want %q", bs[0].Text, want)
	}
	// The paragraph runs from the field's group to the end of its \par.
	from := int64(strings.Index(src, `{\field`))
	to := int64(strings.Index(src, ` Yes\par`) + len(` Yes\par`))
	if want := (gofastcore.Location{Offset: from, Length: to - from}); bs[0].Loc != want {
		t.Errorf("paragraph 0: %+v, want %+v", bs[0].Loc, want)
	}
	n := len(string(box))
	if s := bs[1].Spans; bs[1].Text != "a "+string(box)+" b" || len(s) != 1 || s[0].Style != gofastcore.StyleBold || s[0].Start != 2 || s[0].End != 2+n {
		t.Errorf("paragraph 1: %q %+v", bs[1].Text, s)
	}
	if s := bs[2].Spans; bs[2].Text != "a "+string(box)+" b" || len(s) != 1 || s[0].Display != gofastcore.DisplayHidden || s[0].Start != 2 || s[0].End != 2+n {
		t.Errorf("paragraph 2: %q %+v", bs[2].Text, s)
	}
	if s := bs[3].Spans; bs[3].Text != string(box) || len(s) != 1 || s[0].Href != "https://example.org/" {
		t.Errorf("paragraph 3: %q %+v", bs[3].Text, s)
	}
	if bs[4].Text != "x \ufffd" {
		t.Errorf("paragraph 4: %q", bs[4].Text)
	}
	if w, ok := warningOf(doc.Parts[0].Warnings, gofastcore.WarnTextUnmappedGlyphs); !ok ||
		w != `1 characters in symbol fonts (Symbol, Wingdings, Webdings, or with \fcharset2) are U+FFFD` {
		t.Errorf("unmapped: %q", w)
	}
}

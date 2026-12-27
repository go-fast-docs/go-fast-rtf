// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package nfc names the number formats of footnotes and endnotes of an
// RTF file as go-fast-core's numbering takes them: by the control words
// \ftnn... and \aftnn..., each the code of the same format among those
// of \levelnfc, which go-fast-core names once for every library
// (numbering.FormatOfCode, the names of ST_NumberFormat by the table of
// [MS-OSHARED] 2.2.1.3). The numbering writes a format it does not know
// in decimal, and the library says so (text.numbering_format_unknown)
// under the format's name.
//
// The words are kept apart from the reader, whose every string that could
// be a control word's name is one the lexer gives (token.TestNamesKnown).
package nfc

import "github.com/go-fast-docs/go-fast-core/numbering"

// noteWords are the control words of the number formats of footnotes
// (\ftnn...) and of endnotes (\aftnn...) by what follows "ftnn" in them,
// each as the code of the same format: the RTF specification names the
// format of each word by the name [MS-OSHARED] gives the code
// (\ftnndbnum is "Kanji numbering without the digit character
// (*dbnum1)", msonfcDbNum1).
var noteWords = map[string]int{
	"ar": 0x00, "ruc": 0x01, "rlc": 0x02, "auc": 0x03, "alc": 0x04, "chi": 0x09,
	"dbnum": 0x0A, "dbnumd": 0x0B, "dbar": 0x0E, "dbnumt": 0x10, "dbnumk": 0x11,
	"cnum": 0x12, "ganada": 0x18, "chosung": 0x19,
	"gbnum": 0x1A, "gbnumd": 0x1B, "gbnuml": 0x1C, "gbnumk": 0x1D,
	"zodiac": 0x1E, "zodiacd": 0x1F, "zodiacl": 0x20,
}

// NoteFormat names the number format a control word sets for the
// footnotes of the document (\ftnnar, \ftnnchi, ...) or for its endnotes
// (\aftnnrlc, ...): ok is false for any other word.
func NoteFormat(word string) (format string, endnote, ok bool) {
	if len(word) > 0 && word[0] == 'a' {
		word, endnote = word[1:], true
	}
	if len(word) < 4 || word[:4] != "ftnn" {
		return "", false, false
	}
	code, ok := noteWords[word[4:]]
	if !ok {
		return "", false, false
	}
	return numbering.FormatOfCode(code), endnote, true
}

// NoteWords returns every control word NoteFormat knows, for the test
// that the lexer gives them all.
func NoteWords() []string {
	out := make([]string, 0, 2*len(noteWords))
	for end := range noteWords {
		out = append(out, "ftnn"+end, "aftnn"+end)
	}
	return out
}

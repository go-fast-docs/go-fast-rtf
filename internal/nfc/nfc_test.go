// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package nfc

import "testing"

// TestNoteFormat checks the words of the formats of footnotes and of
// endnotes: each of the 21 by the name go-fast-core gives the code of the
// same format (numbering.FormatOfCode, whose own test has the codes).
func TestNoteFormat(t *testing.T) {
	for word, want := range map[string]string{
		"ftnnar": "decimal", "ftnnalc": "lowerLetter", "ftnnauc": "upperLetter", "ftnnrlc": "lowerRoman",
		"ftnnruc": "upperRoman", "ftnnchi": "chicago", "ftnncnum": "decimalEnclosedCircle",
		"ftnndbnum": "ideographDigital", "ftnndbnumd": "japaneseCounting", "ftnndbnumt": "japaneseLegal",
		"ftnndbnumk": "japaneseDigitalTenThousand", "ftnndbar": "decimalFullWidth", "ftnnganada": "ganada",
		"ftnnchosung": "chosung", "ftnngbnum": "decimalEnclosedFullstop", "ftnngbnumd": "decimalEnclosedParen",
		"ftnngbnuml": "decimalEnclosedCircleChinese", "ftnngbnumk": "ideographEnclosedCircle",
		"ftnnzodiac": "ideographTraditional", "ftnnzodiacd": "ideographZodiac", "ftnnzodiacl": "ideographZodiacTraditional",
	} {
		if got, endnote, ok := NoteFormat(word); got != want || endnote || !ok {
			t.Errorf("%s: %q, %v, %v; want %q", word, got, endnote, ok, want)
		}
		if got, endnote, ok := NoteFormat("a" + word); got != want || !endnote || !ok {
			t.Errorf("a%s: %q, %v, %v; want %q", word, got, endnote, ok, want)
		}
	}
	for _, word := range []string{"", "a", "ftnn", "aftnn", "ftnnxx", "ftnalt", "aaftnnar", "sftnnar", "par"} {
		if _, _, ok := NoteFormat(word); ok {
			t.Errorf("%q is read as a format of notes", word)
		}
	}
}

// Package nfc names the number formats of an RTF file as go-fast-core's
// numbering takes them: the codes of \levelnfc and the control words of
// the formats of footnotes and endnotes.
//
// The names are those of ST_NumberFormat ([ECMA-376] Part 1), which a
// .docx file writes in w:numFmt and go-fast-ooxml hands to the numbering
// as they are; go-fast-msbin gives the same codes of a .doc file the same
// names. The numbering writes a format it does not know in decimal, and a
// library says so (text.numbering_format_unknown) under the format's name:
// so no code is named decimal here but those the specification names so.
//
// The names are kept apart from the reader, whose every string that could
// be a control word's name is one the lexer gives (token.TestNamesKnown).
package nfc

import "strconv"

// Format names a number format code (\levelnfc, \levelnfcn; Word's
// MSONFC) by the name of ST_NumberFormat that [MS-OSHARED] 2.2.1.3 gives
// the code. A code the table does not have (0x3C to 0xFE, among them 60
// to 68, which the RTF specification gives Greek, Turkish and Bulgarian
// letters and numbers with leading zeros, and any number that is no code
// at all) is "nfc" and the number in decimal: "nfc60".
func Format(code int32) string {
	if code >= 0 && int(code) < len(names) {
		return names[code]
	}
	if code == 0xFF {
		return "none"
	}
	return "nfc" + strconv.Itoa(int(code))
}

// names are the names of the codes 0x00 to 0x3B, in the order of the
// table of [MS-OSHARED] 2.2.1.3 (MSONFC) and in the spelling of
// ST_NumberFormat (the table writes "Aiueo" and "Iroha" for aiueo and
// iroha). 0x28 (msonfcChnDbNum4) is decimal in that table.
var names = [...]string{
	0x00: "decimal",
	0x01: "upperRoman",
	0x02: "lowerRoman",
	0x03: "upperLetter",
	0x04: "lowerLetter",
	0x05: "ordinal",
	0x06: "cardinalText",
	0x07: "ordinalText",
	0x08: "hex",
	0x09: "chicago",
	0x0A: "ideographDigital",
	0x0B: "japaneseCounting",
	0x0C: "aiueo",
	0x0D: "iroha",
	0x0E: "decimalFullWidth",
	0x0F: "decimalHalfWidth",
	0x10: "japaneseLegal",
	0x11: "japaneseDigitalTenThousand",
	0x12: "decimalEnclosedCircle",
	0x13: "decimalFullWidth2",
	0x14: "aiueoFullWidth",
	0x15: "irohaFullWidth",
	0x16: "decimalZero",
	0x17: "bullet",
	0x18: "ganada",
	0x19: "chosung",
	0x1A: "decimalEnclosedFullstop",
	0x1B: "decimalEnclosedParen",
	0x1C: "decimalEnclosedCircleChinese",
	0x1D: "ideographEnclosedCircle",
	0x1E: "ideographTraditional",
	0x1F: "ideographZodiac",
	0x20: "ideographZodiacTraditional",
	0x21: "taiwaneseCounting",
	0x22: "ideographLegalTraditional",
	0x23: "taiwaneseCountingThousand",
	0x24: "taiwaneseDigital",
	0x25: "chineseCounting",
	0x26: "chineseLegalSimplified",
	0x27: "chineseCountingThousand",
	0x28: "decimal",
	0x29: "koreanDigital",
	0x2A: "koreanCounting",
	0x2B: "koreanLegal",
	0x2C: "koreanDigital2",
	0x2D: "hebrew1",
	0x2E: "arabicAlpha",
	0x2F: "hebrew2",
	0x30: "arabicAbjad",
	0x31: "hindiVowels",
	0x32: "hindiConsonants",
	0x33: "hindiNumbers",
	0x34: "hindiCounting",
	0x35: "thaiLetters",
	0x36: "thaiNumbers",
	0x37: "thaiCounting",
	0x38: "vietnameseCounting",
	0x39: "numberInDash",
	0x3A: "russianLower",
	0x3B: "russianUpper",
}

// noteWords are the control words of the number formats of footnotes
// (\ftnn...) and of endnotes (\aftnn...) by what follows "ftnn" in them,
// each as the code of the same format: the RTF specification names the
// format of each word by the name [MS-OSHARED] gives the code
// (\ftnndbnum is "Kanji numbering without the digit character
// (*dbnum1)", msonfcDbNum1).
var noteWords = map[string]int32{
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
	return Format(code), endnote, true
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

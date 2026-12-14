package nfc

import (
	"strconv"
	"testing"

	"github.com/go-fast-docs/go-fast-core/numbering"
)

// TestFormat checks the names of the codes: each code of the table of
// [MS-OSHARED] 2.2.1.3 has a name, a code it does not have is "nfc" and
// the number, and the only codes whose name the numbering writes as the
// format asks (numbering.Known) are those it wrote so before the others
// were named: no other code is written in decimal without the numbering
// saying its format is not known, but 0x28, which the table names decimal.
func TestFormat(t *testing.T) {
	known := map[int32]string{
		0: "decimal", 1: "upperRoman", 2: "lowerRoman", 3: "upperLetter", 4: "lowerLetter",
		5: "ordinal", 6: "cardinalText", 7: "ordinalText", 9: "chicago", 18: "decimalEnclosedCircle",
		22: "decimalZero", 23: "bullet", 0x28: "decimal", 255: "none",
	}
	seen := map[string]int32{}
	for code := int32(-2); code <= 300; code++ {
		name := Format(code)
		if want, ok := known[code]; ok {
			if name != want {
				t.Errorf("code %d is %q, want %q", code, name, want)
			}
			continue
		}
		if numbering.Known(name) {
			t.Errorf("code %d is %q, a format the numbering knows", code, name)
		}
		if code < 0 || code > 0x3B {
			if name != "nfc"+strconv.Itoa(int(code)) {
				t.Errorf("code %d is %q", code, name)
			}
			continue
		}
		if name == "" || name[0] < 'a' || name[0] > 'z' {
			t.Errorf("code %d is %q", code, name)
		}
		if other, ok := seen[name]; ok {
			t.Errorf("codes %d and %d are both %q", other, code, name)
		}
		seen[name] = code
	}
	// Some of the table, written out.
	for code, want := range map[int32]string{
		8: "hex", 10: "ideographDigital", 12: "aiueo", 13: "iroha", 30: "ideographTraditional",
		35: "taiwaneseCountingThousand", 45: "hebrew1", 46: "arabicAlpha", 53: "thaiLetters",
		58: "russianLower", 59: "russianUpper", 60: "nfc60", 68: "nfc68", 254: "nfc254", 256: "nfc256", -1: "nfc-1",
	} {
		if got := Format(code); got != want {
			t.Errorf("code %d is %q, want %q", code, got, want)
		}
	}
}

// TestNoteFormat checks the words of the formats of footnotes and of
// endnotes.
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

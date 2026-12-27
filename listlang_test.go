// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// langLists is a list table of three lists of one level each, whose
// numbers are written in a language's words: an ordinal (\levelnfc5,
// \ls1), a number in words (\levelnfc6, \ls2) and an ordinal in words
// (\levelnfc7, \ls3); level is put among the character properties of
// each level, and overrides after the three overrides.
func langLists(level, overrides string) string {
	var sb strings.Builder
	sb.WriteString(`{\*\listtable`)
	for i, nfc := range []string{"5", "6", "7"} {
		sb.WriteString(`{\list{\listlevel\levelnfc` + nfc + `\levelstartat1{\leveltext\'01\'00;}{\levelnumbers\'01;}` + level + `}\listid` + string(rune('1'+i)) + `0}`)
	}
	sb.WriteString(`}{\*\listoverridetable{\listoverride\listid10\ls1}{\listoverride\listid20\ls2}{\listoverride\listid30\ls3}` + overrides + `}`)
	return sb.String()
}

// TestListLabelLanguage checks that the labels made of a language's
// words (\levelnfc 5, 6 and 7) are written in the language the file
// states for the number: the level's \lang, else the one in effect where
// the paragraph ends (the text's own, or its style's), else \deflang;
// in French for any French identifier, and in English for any other
// language and for none, as before.
func TestListLabelLanguage(t *testing.T) {
	const items = `\pard\ls1 a\par\pard\ls1 b\par\pard\ls2 c\par\pard\ls3 d\par\pard\ls3 e\par`
	french := []string{"1er", "2e", "Un", "Premier", "Deuxième"}
	english := []string{"1st", "2nd", "One", "First", "Second"}
	styles := `{\stylesheet{\s1\lang1036 Liste;}{\s2\sbasedon1 Suite;}{\s3\sbasedon1\lang2057 List;}{\*\cs4\lang3084 Mot;}}`
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		// The document's language.
		{"deflang French", `{\rtf1\ansi\deflang1036` + langLists("", "") + items + `}`, french},
		{"deflang German", `{\rtf1\ansi\deflang1031` + langLists("", "") + items + `}`, english},
		{"deflang English", `{\rtf1\ansi\deflang1033` + langLists("", "") + items + `}`, english},
		{"no language", `{\rtf1\ansi` + langLists("", "") + items + `}`, english},
		{"deflang Canadian French", `{\rtf1\ansi\deflang3084` + langLists("", "") + items + `}`, french},
		{"deflang Belgian French", `{\rtf1\ansi\deflang2060` + langLists("", "") + items + `}`, french},
		{"deflang not proofed", `{\rtf1\ansi\deflang1024` + langLists("", "") + items + `}`, english},
		// The paragraph's: the \lang in effect at its end.
		{"text French", `{\rtf1\ansi\deflang1033` + langLists("", "") + `\lang1036 ` + items + `}`, french},
		{"text French in a group", `{\rtf1\ansi\deflang1033` + langLists("", "") +
			`\pard\ls1{\lang1036 a\par}\pard\ls1{\langnp1036 b\par}\pard\ls2{\lang1036 c\par}\pard\ls3{\lang1036 d\par}\pard\ls3{\lang1036 e\par}}`, french},
		{"text German in a French document", `{\rtf1\ansi\deflang1036` + langLists("", "") + `\lang1031 ` + items + `}`, english},
		{"plain sets the document's", `{\rtf1\ansi\deflang1033` + langLists("", "") + `\lang1036\plain ` + items + `}`, english},
		{"plain sets the document's French", `{\rtf1\ansi\deflang1036` + langLists("", "") + `\lang1033\plain ` + items + `}`, french},
		// \lang1024 with \noproof says the text is not proofed, not what
		// its language is.
		{"not proofed keeps the language", `{\rtf1\ansi\deflang1033` + langLists("", "") + `\lang1036\lang1024\noproof ` + items + `}`, french},
		{"langnp after lang1024", `{\rtf1\ansi\deflang1033` + langLists("", "") + `\lang1024\noproof\langnp1036 ` + items + `}`, french},
		// The style's, until the text states another.
		{"style French", `{\rtf1\ansi\deflang1033` + styles + langLists("", "") + strings.ReplaceAll(items, `\pard`, `\pard\plain\s1`) + `}`, french},
		{"style based on a French style", `{\rtf1\ansi\deflang1033` + styles + langLists("", "") + strings.ReplaceAll(items, `\pard`, `\pard\plain\s2`) + `}`, french},
		{"style English on a French base", `{\rtf1\ansi\deflang1036` + styles + langLists("", "") + strings.ReplaceAll(items, `\pard`, `\pard\plain\s3`) + `}`, english},
		{"text English in a French style", `{\rtf1\ansi\deflang1033` + styles + langLists("", "") + strings.ReplaceAll(items, `\pard`, `\pard\plain\s1\lang1033`) + `}`, english},
		{"character style French", `{\rtf1\ansi\deflang1033` + styles + langLists("", "") + strings.ReplaceAll(items, `\pard`, `\pard\plain\cs4`) + `}`, french},
		// The level's own, before the paragraph's.
		{"level French", `{\rtf1\ansi\deflang1033` + langLists(`\lang1036`, "") + `\lang1033 ` + items + `}`, french},
		{"level English in a French document", `{\rtf1\ansi\deflang1036` + langLists(`\lang1033\langnp1033`, "") + `\lang1036 ` + items + `}`, english},
		{"level not proofed", `{\rtf1\ansi\deflang1036` + langLists(`\lang1024\noproof`, "") + items + `}`, french},
	} {
		doc := extract(t, c.src, nil)
		var got []string
		for _, b := range blocks(doc) {
			if b.Kind != gofastcore.KindListItem || !b.Ordered {
				t.Errorf("%s: %s", c.name, dump(doc))
			}
			got = append(got, b.Marker)
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s: labels %q, want %q", c.name, got, c.want)
		}
	}
}

// TestListLabelLanguageOfOverride checks that a level a list override
// gives (\lfolevel with \listoverrideformat) states the language of its
// own numbers, and that one that states none leaves it to the paragraph,
// not to the level of the list it replaces.
func TestListLabelLanguageOfOverride(t *testing.T) {
	override := func(ls, level string) string {
		return `{\listoverride\listid10\listoverridecount1{\lfolevel\listoverrideformat{\listlevel\levelnfc7\levelstartat1{\leveltext\'01\'00;}{\levelnumbers\'01;}` + level + `}}\ls` + ls + `}`
	}
	src := `{\rtf1\ansi\deflang1033` + langLists(`\lang1033`, override("4", `\lang1036`)+override("5", "")) +
		`\pard\ls3 a\par\pard\ls4 b\par\pard\ls5 c\par{\lang1036\pard\ls5 d\par}}`
	doc := extract(t, src, nil)
	var got []string
	for _, b := range blocks(doc) {
		got = append(got, b.Marker)
	}
	// \ls4 and \ls5 are of list 10, whose counter they share.
	if want := "First|Premier|Second|Troisième"; strings.Join(got, "|") != want {
		t.Errorf("labels %q, want %q: %s", got, want, dump(doc))
	}
}

// TestListLabelLanguageElsewhere checks the language of a label where
// the paragraph is ended by something other than \par: in a table cell,
// and at the end of the text; and that a label the file writes
// (\listtext) is kept as it is written.
func TestListLabelLanguageElsewhere(t *testing.T) {
	src := `{\rtf1\ansi\deflang1033` + langLists("", "") +
		`\pard\ls3{\listtext First\tab}\lang1036 a\par` +
		`\trowd\cellx3000\pard\intbl\ls3\lang1036 b\cell\row` +
		`\pard\ls3\lang1036 c}`
	doc := extract(t, src, nil)
	bs := blocks(doc)
	if len(bs) != 3 || bs[0].Marker != "First" || bs[1].Table == nil || bs[1].Table.Rows[0][0] != "Deuxième b" || bs[2].Marker != "Troisième" {
		t.Errorf("%s", dump(doc))
	}
}

// TestMetadataLanguage checks Metadata.Language: the tag go-fast-core's
// langid has for the identifier \deflang states, and none for 1024, for
// an identifier langid names no tag, and where \deflang is not stated.
func TestMetadataLanguage(t *testing.T) {
	for _, c := range []struct{ deflang, want string }{
		{`\deflang1033`, "en-US"},
		{`\deflang1036`, "fr-FR"},
		{`\deflang2060`, "fr-BE"},
		{`\deflang5132`, "fr-LU"},
		{`\deflang1034`, "es-ES"},
		{`\deflang1024`, ""},
		{`\deflang15380`, ""}, // 0x3C14
		{`\deflang0`, ""},
		{``, ""},
	} {
		doc := extract(t, `{\rtf1\ansi`+c.deflang+` a\par}`, nil)
		if got := doc.Metadata.Language; got != c.want {
			t.Errorf("%s: Metadata.Language %q, want %q", c.deflang, got, c.want)
		}
	}
}

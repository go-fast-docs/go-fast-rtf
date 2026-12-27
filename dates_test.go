// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf

import (
	"strconv"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core"
)

// repaired returns the messages of the input.repaired warnings in ws.
func repaired(ws []gofastcore.Warning) []string {
	var out []string
	for _, w := range ws {
		if w.Code == gofastcore.WarnInputRepaired {
			if w.Severity != gofastcore.SeverityInfo {
				panic("input.repaired with severity " + w.Severity.String())
			}
			out = append(out, w.Message)
		}
	}
	return out
}

// TestInfoDates checks the dates of \info. A date whose numbers are all
// zero is no date, and nothing is said, as Word writes \printim for a
// document never printed. Any other that is not a date (a month 13, a day
// its month does not have, an hour 24) fills no field and is not made
// into another date: it is kept as written in Metadata.Extra under its
// control word, and said in input.repaired in the words go-fast-ooxml,
// go-fast-odf and go-fast-pdf say it in. The dates were dropped with
// nothing said, and 31 February was given as 2 March.
func TestInfoDates(t *testing.T) {
	info := func(dates string) *gofastcore.Document {
		return extract(t, `{\rtf1\ansi{\info{\title T}`+dates+`}\pard x\par}`, nil)
	}
	said := func(word string) string {
		return `the \` + word + ` of the document information is not a date that can be read; it is kept as written in Metadata.Extra["` + word + `"]`
	}

	doc := info(`{\creatim\yr2024\mo2\dy29\hr23\min59\sec58}{\revtim\yr2025\mo12\dy31}{\printim\yr2025\mo1\dy2\hr3\min4}{\buptim\yr2025\mo6\dy30}`)
	m := doc.Metadata
	if !m.Created.Equal(time.Date(2024, 2, 29, 23, 59, 58, 0, time.UTC)) || !m.Modified.Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)) ||
		len(m.Extra) != 2 || m.Extra["printed"] != "2025-01-02T03:04:00" || m.Extra["backed_up"] != "2025-06-30T00:00:00" || repaired(doc.Warnings) != nil {
		t.Errorf("dates that can be read: %+v, %q", m, repaired(doc.Warnings))
	}

	// All zero, written out or not: no date, and nothing said.
	doc = info(`{\creatim\yr0\mo0\dy0\hr0\min0}{\revtim\yr0\mo0\dy0}{\printim\yr0\mo0\dy0\hr0\min0\sec0}{\buptim}`)
	if m := doc.Metadata; !m.Created.IsZero() || !m.Modified.IsZero() || m.Extra != nil || len(doc.Warnings) != 0 {
		t.Errorf("all zero: %+v, warnings %+v", m, doc.Warnings)
	}

	doc = info(`{\creatim\yr2024\mo13\dy1\hr0\min0}{\revtim\yr2024\mo2\dy31}{\printim\dy5\mo4\yr2023\hr24}{\buptim\yr2023}`)
	m = doc.Metadata
	if !m.Created.IsZero() || !m.Modified.IsZero() {
		t.Errorf("not dates: created %v, modified %v", m.Created, m.Modified)
	}
	for word, want := range map[string]string{
		"creatim": `\yr2024\mo13\dy1\hr0\min0`,
		"revtim":  `\yr2024\mo2\dy31`,
		"printim": `\dy5\mo4\yr2023\hr24`,
		"buptim":  `\yr2023`,
	} {
		if got := m.Extra[word]; got != want {
			t.Errorf(`Extra[%q]: %q, want %q`, word, got, want)
		}
	}
	if len(m.Extra) != 4 {
		t.Errorf("Extra: %v", m.Extra)
	}
	got := repaired(doc.Warnings)
	want := []string{said("creatim"), said("revtim"), said("printim"), said("buptim")}
	if len(got) != len(want) {
		t.Fatalf("input.repaired: %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("input.repaired %d: %q, want %q", i, got[i], want[i])
		}
	}

	// One date that is not a date leaves the others as they are.
	doc = info(`{\creatim\yr2024\mo3\dy4}{\revtim\yr2023\mo2\dy29}`)
	if m := doc.Metadata; m.Created.Year() != 2024 || !m.Modified.IsZero() || m.Extra["revtim"] != `\yr2023\mo2\dy29` || len(repaired(doc.Warnings)) != 1 {
		t.Errorf("29 February 2023: %+v, %q", m, repaired(doc.Warnings))
	}
}

// packed is a date and time as RTF packs one in 32 bits (\revdttmdel,
// \atndate), in decimal.
func packed(year, month, day, hour, minute int) string {
	return strconv.Itoa(minute | hour<<6 | day<<11 | month<<16 | (year-1900)<<20)
}

// TestNoteDates checks the packed dates of comments (\atndate) and of
// tracked deletions (\revdttmdel). Zero is no date, and nothing is said.
// One that is not a date is not made into another, and not dropped: the
// note carries it as written, the number, in Attrs["date"], and
// input.repaired on the body gives the number of such notes.
func TestNoteDates(t *testing.T) {
	note := func(body string) (*gofastcore.Document, map[string]string) {
		doc := extract(t, wrap(`{\*\revtbl{Unknown;}{Alice;}}`+body), nil)
		for _, b := range blocks(doc) {
			if b.Kind == gofastcore.KindNote {
				return doc, b.Attrs
			}
		}
		t.Fatalf("no note:\n%s", dump(doc))
		return nil, nil
	}
	deletion := func(date string) string {
		return `\pard Keep {\deleted\revauthdel1\revdttmdel` + date + ` removed }this.\par`
	}
	comment := func(date string) string {
		return `\pard Text{\*\atnid AB}\chatn{\*\annotation{\*\atndate ` + date + `}\pard A comment.} end.\par`
	}
	one := `1 date of a comment or of a tracked deletion is not a date that can be read; it is kept as written in the note's Attrs["date"]`
	feb31, month13, hour24 := packed(2024, 2, 31, 10, 0), packed(2024, 13, 1, 10, 0), packed(2024, 3, 4, 24, 0)
	for _, c := range []struct {
		name, body, date string
		said             []string
	}{
		{"deletion", deletion(packed(2024, 2, 29, 14, 30)), "2024-02-29T14:30:00", nil},
		{"deletion, zero", deletion("0"), "", nil},
		{"deletion, 31 February", deletion(feb31), feb31, []string{one}},
		{"deletion, month 13", deletion(month13), month13, []string{one}},
		{"comment", comment(packed(2025, 12, 31, 23, 59)), "2025-12-31T23:59:00", nil},
		{"comment, zero", comment("0"), "", nil},
		{"comment, no number", comment(""), "", nil},
		{"comment, 31 February", comment(feb31), feb31, []string{one}},
		{"comment, hour 24", comment(hour24), hour24, []string{one}},
		{"comment, not a number", comment("yesterday"), "yesterday", []string{one}},
	} {
		doc, attrs := note(c.body)
		if got, has := attrs[gofastcore.AttrDate]; got != c.date || has != (c.date != "") {
			t.Errorf("%s: date %q (%v), want %q", c.name, got, has, c.date)
		}
		got := repaired(doc.Parts[0].Warnings)
		if len(got) != len(c.said) || len(got) == 1 && got[0] != c.said[0] {
			t.Errorf("%s: input.repaired %q, want %q", c.name, got, c.said)
		}
	}
	doc := extract(t, wrap(`{\*\revtbl{Unknown;}{Alice;}}`+deletion(feb31)+comment(month13)+deletion(packed(2024, 1, 2, 3, 4))), nil)
	if got := repaired(doc.Parts[0].Warnings); len(got) != 1 ||
		got[0] != `2 dates of comments or of tracked deletions are not dates that can be read; they are kept as written in the notes' Attrs["date"]` {
		t.Errorf("two notes: %q", got)
	}
}

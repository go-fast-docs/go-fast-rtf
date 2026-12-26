# go-fast-rtf

Extracts RTF documents (Microsoft's Rich Text Format, specification 1.9.1)
into the shared go-fast document model,
[`gofastcore.Document`](https://github.com/go-fast-docs/go-fast-core). Standard
library and go-fast modules only.

**Status: v0.16.2 (2026-12-26), on go-fast-core v0.15.3 (schema 0.5).** See [CHANGELOG.md](CHANGELOG.md). Changes not yet released are in [`changelog.d`](changelog.d), one file for each.

**Speed and memory.** Against the Python and Rust tools in use, on 1,250 RTF files from Common Crawl, see [`bench/`](bench/README.md). Go's garbage collector can be given more memory for less work with `GOGC` in the environment (or `debug.SetGCPercent` in a program); the library and its command keep Go's default, 100. Measured on 2026-12-05 with v0.10.1, go-fast-rtf was the fastest of those tools with one worker and level with the `rtf-parser` crate with 24 (0.17 s against 0.16 s; `rtf-parser` fails on 45 files), with the highest accuracy. The 1,000 RTF files of [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-25/REPORT.md) (251 MB), each read from disk and written as Markdown by one process (its wall time and peak memory, the median of 5 runs; measured with v0.16.1, in gofast v0.15.0, on 2026-12-25):

| `GOGC` | One worker | Peak | 24 workers | Peak |
|---|---|---|---|---|
| 100 (default) | 1.04 s | 186 MB | 0.23 s | 246 MB |
| 200 | 0.97 s | 188 MB | 0.22 s | 368 MB |
| 400 | 0.93 s | 312 MB | 0.20 s | 529 MB |

## Using it

```go
import (
	"github.com/go-fast-docs/go-fast-core" // package gofastcore
	"github.com/go-fast-docs/go-fast-rtf"  // package gofastrtf
)

doc, err := gofastrtf.ExtractFile(ctx, "letter.rtf", nil)
if err != nil {
	return err // wraps gofastcore.ErrMalformed, ErrLimitExceeded, ...
}
fmt.Println(doc.Markdown())
```

`gofastrtf.Extract(ctx, r, size, opts)` reads from an `io.ReaderAt`.
`gofastrtf.Extractor` implements `gofastcore.Extractor`; its one field,
`MaxGroupDepth`, bounds how deeply groups may nest. The file is read as a
stream, through a window of 32 KiB that the lexers share from a pool:
only the document being built, and the picture or object being read, are
held in memory. The exception is a document that declares
`\fromhtml1`: its encapsulated HTML is held in memory whole, up to
`Limits.MaxDecodedBytes`, to be handed to `Options.Child`. The input is
read twice: a first pass looks for `\fromhtml1` and de-encapsulates the
HTML (it stops at the first content of a document that does not declare
it), then the RTF is read from the start.

The format is decided from the content: the file must begin, after white
space or a byte order mark, with `{\rtf`. Anything else is `ErrMalformed`.
A read that fails (an error of the `io.ReaderAt` other than `io.EOF`),
at the first byte or anywhere after it, is an error too; a file that
ends early is not (`input.repaired`). When `Extract` fails because its
input could not be read, `errors.Is` finds both `ErrMalformed` and the
reader's own error; when the context is done, the error is the
context's.

The library sets no limit of time of its own: a program sets one by
giving `Extract` a context with a deadline (`context.WithTimeout`), and
a service that reads untrusted files must.

## How it maps

A document has one part of kind `body`, part 1. When the file stores data it
never shows, a second part of kind `stored` follows it (see below);
`Options.Parts` selects it only with the whole document.

| RTF | Block |
|---|---|
| `\par` | ends a `paragraph`; `\line` is `\n`, `\tab` a tab, both kept in the text |
| `\b`, `\i`, `\ul` (and its kinds), `\strike`, `\super`, `\sub`, on the run or set by a character style (`\csN`, and the group `{\*\csN ...}` OpenOffice.org writes a run in a character style as, whose text is read as the paragraph's), followed through `\sbasedon` | with `Options.Spans`, spans with `Style`. A character style's formatting applies where `\cs` stands, what is written after it wins, and `\plain` ends it, as go-fast-ooxml gives a run's character style. A paragraph style's (`\sN`) is not given as spans: it describes the whole paragraph, as go-fast-ooxml and go-fast-msbin have it; of a paragraph style, only hidden text (`\v`) applies to the text (below) |
| `\outlinelevelN`, a paragraph style named `heading N` or with an outline level (followed through `\sbasedon`) | `heading`, level N+1 for `\outlinelevelN`; levels 7 to 10 are clamped to 6 with `Attrs["level"]` and `structure.heading_level_clamped`. A style's own `\outlinelevel` says more than its name |
| a paragraph style whose name declares a kind (go-fast-core's `KindOfStyle`, the table go-fast-ooxml, go-fast-msbin and go-fast-odf use), its own or that of the style it is based on (`\sbasedon`); the name is what comes before a comma (Word writes aliases after it) | `Title`: `heading` level 1 with `Attrs["style"]` `title`; `Subtitle`: level 2, `subtitle` (both before an outline level, as for .docx and .doc); `Quote`, `Intense Quote`, `Quotations`, `Block Text`: `quote`; `Preformatted Text`, `HTML Preformatted`, `Plain Text`, `Source Code`, `Code`, `Macro Text`: `code`, after a heading's outline level or a list's marker, consecutive paragraphs of code (with no display reason) joined into one block, a line each; `Horizontal Line`: an empty paragraph is a `thematic_break` (`Origin` `native`). Code in the body is kept as written, its indentation and ligatures included, as go-fast-ooxml keeps it; in a table cell, a header or a note it is text like any other |
| `\listtext`, `\pntext` | the `Marker` of a `list_item` (or of a numbered heading); level from `\ilvl`, or `\pnlvlN`; `Ordered` from the list table's `\levelnfc` for `\ls`, from `\pn` settings, or from the marker. A paragraph with no text but its label gives no block, as go-fast-ooxml and go-fast-msbin give none for an empty numbered paragraph; in a table cell the label stays the cell's text (a numbered column) |
| `\ls` without `\listtext` | `list_item` (or numbered heading) whose `Marker` is the label Word shows, computed from the list table and the list overrides (`\levelnfc`, `\levelstartat`, `\leveltext`, `\levelnorestart`, `\levellegal`, the level's font for a bullet, `\lfolevel` with `\listoverridestartat` or `\listoverrideformat`) by go-fast-core's `numbering`, which go-fast-ooxml and go-fast-msbin use for Word's lists too: counters belong to the list, deeper levels start again, every paragraph of a list counts, `\listtext` or not, and an empty one counts and gives no block. `Ordered` is the level's format, an override's included. A level's format is named for the numbering as [MS-OSHARED] 2.2.1.3 (MSONFC) names its code, by the name of ST_NumberFormat a .docx file writes for the same format (`\levelnfc45` is `hebrew1`), as go-fast-msbin names the codes of a .doc file; a code that table does not have is `nfc` and the code (`nfc60`). A number whose format the numbering does not write (it writes `decimal`, `decimalZero`, `upperRoman`, `lowerRoman`, `upperLetter`, `lowerLetter`, `ordinal`, `cardinalText`, `ordinalText`, `decimalEnclosedCircle` and `chicago`) is written in decimal, which keeps the number if not its look, and the document says so (`text.numbering_format_unknown`). The labels made of a language's words (`\levelnfc` 5, 6 and 7: `1st`, `One`, `First`) are written in the language the file states for the number (`numbering.Lists.Language`), in French for a French one (`1er`, `Un`, `Premier`) and in English for any other and for none, as go-fast-core writes them: the `\lang` (or `\langnp`) among the character properties of the level (`\listlevel`, an override's own level included), else the one in effect where the paragraph ends, which is the text's own or that of its paragraph or character style (`\sN`, `\csN`, followed through `\sbasedon`) until the text states another, else `\deflang`, which is what `\plain` sets. `\lang1024`, which Word writes with `\noproof`, says the text is not proofed and leaves its language as it was. RTF states a language as a Windows language identifier, not as a tag as .docx does, which is where this library has to differ from one that reads tags: it is given to go-fast-core as the tag go-fast-core's `langid` has for it, from the table of [MS-LCID] (`fr-BE` for Belgium's 2060), as `Metadata.Language` is; an identifier `langid` names no tag states no language. Nothing is guessed from the text. A label the file writes itself (`\listtext`) is kept as written |
| `\trowd`, `\cellx`, `\cell`, `\row` | `table`; `\clmgf`/`\clmrg` and `\clvmgf`/`\clvmrg` become `Merges`; leading `\trhdr` rows are `HeaderRows`; several paragraphs in a cell are joined by `\n` |
| `\itapN`, `\nestcell`, `\nestrow` | a nested table is written into the cell that holds it, a line per row, cells separated by tabs |
| `\footnote` | `footnote` after its paragraph, paragraphs joined by `\n`; `Marker` is its number (`\chftn`) in the document's format (`\ftnnar`, `\aftnnrlc`, ...): arabic for footnotes, lower-case roman for endnotes (`\ftnalt`) unless the document says otherwise. The number is written by go-fast-core's `numbering`, as go-fast-ooxml writes a note's: the 21 formats the RTF specification has for footnotes and for endnotes are read, each named as the list format of the same name (`\ftnnchi` is `chicago`, the marks `*`, `†`, `‡`, `§`; `\ftnncnum` is `decimalEnclosedCircle`; `\ftnndbnum` is `ideographDigital`); letters past the 26th note repeat (`aa`, `bb`), as Word numbers. A format the numbering does not write is written in decimal and counted in `text.numbering_format_unknown`. The formats a section states for its own notes (`\sftnn...`, `\saftnn...`) are not read: the document's are used |
| `\annotation` with `\atnauthor`/`\atnid`, `\atndate` | `note` of type `comment`, with `author` and `date` (the packed date, in ISO 8601 with no zone; see `\deleted` for one that is not a date) |
| `\deleted` | left out of the text and kept as a `note` of type `deletion` with `author` (`\revauthdel` and the revision table) and `date` (`\revdttmdel`, a date and time packed in 32 bits, given in ISO 8601 with no zone, `2024-03-04T14:30:00`); `text.tracked_changes`. A packed date of zero is no date. One that is not a date (a month 0 or 13, a day its month does not have, an hour past 23), of a deletion or of a comment, is not made into another date and not dropped: `date` is then the number as written (`130218624`; for `\atndate`, its text as written, a number or not), and `input.repaired` (info) on the body gives the number of such notes. There is no key of `Metadata.Extra` for the date of a note, so it stays on the note |
| `\field` | the result (`\fldrslt`) is in the text; the instruction (`\fldinst`) is a `note` of type `field`, with no display reason and `Attrs["stored"] = "field_code"` (Markdown, HTML and text leave it out unless `-stored` or `-stored=field_code`, as for .docx); `\xe`, `\tc` and `\tcn` entries are such notes too (`XE entry`, `TC entry`); a field nested in an instruction is written into it as `{ ... }`, and counted in warnings by its own instruction. A `SYMBOL` field whose result holds no text, as Word writes one (`{\field{\*\fldinst SYMBOL 168 \\f "Wingdings" \\s 12}{\fldrslt\f10\fs24}}`), gives its character in the text where the field stands, with the formatting, the display reasons and the link of text there; a paragraph it begins is traced from the field's group. The code is decimal, or hexadecimal after `0x`. With `\f "font"` naming Symbol, Wingdings, Wingdings 2, Wingdings 3 or Webdings, the character is the one the font draws for the code (go-fast-core's `symbol`; a code of 0x20 to 0xFF, or of 0xF020 to 0xF0FF by its low byte), U+FFFD with `text.unmapped_glyphs` where the font has none; otherwise with `\u` it is the Unicode character of that code point, with `\j` the character of the code in code page 932 (one byte or two), and with `\a` or none of these the character of the byte in the document's code page (a font `\f` names that is not one of the five is not looked at). `\h` and `\s` say nothing of the character. A field with no code that can be read, or with a code that is not a byte where a byte is asked for, gives no character; a result that has text is read as written, and nothing is added. The note of the instruction is given in every case |
| `HYPERLINK` field | with `Options.Spans`, a span with `Href` over the result (`\l` gives `#anchor`); in a table cell, `Table.Cells[].Href`. A picture in the result (`\pict`, `\shppict`, a shape's picture), which is itself the link, carries the address as `Image.Href`, with or without `Options.Spans`; it counts against the text budget as other link targets do. A shape's or a picture's own hyperlink (the property `pihlShape`, `{\*\hl{\hlsrc ...}{\hlloc ...}}`) gives its picture's `Image.Href` where no field does, as go-fast-msbin reads it; `\l "#"`, which Word writes for no place, adds nothing |
| `\pict` | `image` after its paragraph: `Image.ID` `pict-N`, MIME from `\pngblip`, `\jpegblip`, `\emfblip`, `\wmetafile`, `\macpict`, `\dibitmap`, `\wbitmap`; pixel size from the PNG or JPEG header, or `\picw`/`\pich` for bitmaps; alt text from `wzDescription` of `\picprop` or of the shape. With `ImagesNone` there is no `image` block, and the alternative text is kept: a `note` with `type` `attribute` and `attribute` `wzDescription`, the format's own name for it, with that text, where the `image` block would stand and with its `Loc` (the `{\pict ...}` group) and the display reason the `image` block carries with images on (`hidden` where the picture stands in hidden text, where its shape or the group it is in declares it with `fHidden`, or in a header or footer that is switched off; see "What the file declares"); nothing else of the image is on the note (no link address, no size); a picture with no alternative text or only white space, its own or its shape's, gives nothing, and a shape with a description and no picture gives none with images on or off. The text that a drawing of Windows draws is a `note` too ("Drawings of Windows"). `\nonshppict` and `\shprslt` (copies for old readers) are skipped |
| the shape property `gtextUNICODE` (WordArt), of a shape or of an inline picture's `\picprop` | the WordArt's text, a `paragraph` for each of its lines, where a text box's text would be (after the picture, which comes first; with `ImagesNone` after the note of the picture's alternative text, or alone where it has none); in a header a `header` block (a watermark), as go-fast-msbin reads WordArt in slides and sheets |
| `\shptxt`, `\dptxbxtext` | the text of a text box (of a shape, or of a Word 6/95 drawing object `\do`): its blocks follow the paragraph the shape is in, after the shape's own picture (go-fast-core's rule for authors 10); a picture or a shape in the text box follows the box's paragraph it stands in. A text box is its shape's own where it stands in the shape with nothing between them; a text box inside another's text (a drawing object's in a shape's `\shptxt`, or a `\shptxt` there) is text of the flow it stands in, and its blocks, those of the shapes in it and its pictures follow the paragraph of that text it stands in, in the order they read, as in the body. A shape in a footnote, a comment or a header that stands in a text box is read as one in a footnote, comment or header of the body: its paragraphs are the note's, after the paragraph of the note it stands in, and its picture follows the note, as a picture in the note does. A group that begins several destinations (`{\shp\shpinst\shptxt ...}`) is read as if each stood in a group of its own in the one before it |
| `\object` | the object's `\result` is read as content. The embedded data (`\objdata`, an OLE 1.0 object) is taken out of its OLE wrapping by go-fast-core's `oleobject`, as go-fast-msbin and go-fast-ooxml take theirs, and handed to `Options.Child`: the file a `Package` object wraps, under its own label; the file in the `Package` (an Office Open XML file), `CONTENTS` (a PDF, for one) or `\x01Ole10Native` stream of an OLE2 object; a Word, Excel or PowerPoint 97-2003 document as the compound file it is, named with its extension. The media type is the one the object's class gives (`Excel.Sheet.12` an .xlsx file, `AcroExch.Document` a PDF), with the format's extension added to the name (`Excel.Sheet.12.xlsx`), or, where the class gives none, the file's first bytes (a PDF, an RTF file, a compound file); otherwise it is empty. An equation (an object of class `Equation.N`, Equation Editor's and MathType's, or one holding an `Equation Native` stream) is counted as an equation in `input.unread_content` and not handed on; its `\result`, the picture of it, is read. Linked objects, and embedded objects that say they are links, are listed, not read, and counted in `input.external_reference` |
| paragraph borders (`\brdrb`, `\box`, ...) | not read. An empty paragraph with only a bottom border gives no block, as any empty paragraph: a border is not a declared break, and no `thematic_break` is inferred from it. A bordered paragraph with text, and a `* * *` paragraph, stay paragraphs. RTF has no paragraph-level horizontal-rule control word; a `thematic_break` is emitted only where the file itself declares one: Word's horizontal line, a shape or inline picture with the property `fHorizRule` (`Origin` `native`, in place of the line's picture) |
| `\fromhtml1` (HTML encapsulated by Outlook, [MS-OXRTFEX]) | the HTML is de-encapsulated (the `\*\htmltag` groups and the text outside `\htmlrtf` runs; `\par` and `\line` as CRLF, `\tab` as a tab, `\'hh` as that byte, `\uN` as UTF-8 under `\ansicpg65001` and as `&#N;` otherwise) and handed to `Options.Child` as `body.html`, `text/html; charset=` the WHATWG label of `\ansicpg` (no charset for a code page with none); it is the first of `Children`. When the child comes back extracted with blocks, the body gives no blocks (the HTML is the message; the RTF only repeats it); otherwise the RTF is read as usual. This library does not read HTML: the caller's `Options.Child` must, as go-fast-email's command does; `gofastrtf` does not, so it shows the RTF reading. `\fromtext` is read as RTF |
| `\header*`, `\footer*` | `header`, `footer` blocks, a block for each paragraph: all the headers before the body's blocks and all the footers after them, each text once however many sections repeat it, as go-fast-ooxml, go-fast-msbin and go-fast-odf give them. A header or footer the document's settings switch off (`\headerl`/`\footerl` without `\facingp`, `\headerf`/`\footerf` without `\titlepg` in its section) is declared hidden, all its blocks, unless one that is shown has the same text, as go-fast-ooxml and go-fast-msbin declare Word's. A table in a header or footer is one `header` or `footer` block, its rows on lines and its cells separated by tabs, a hidden cell a span of it (go-fast-core's rule for authors 6, `blocktext.Lines.AddTable`), as go-fast-ooxml and go-fast-msbin write one. A picture or a note (a field's code) in a header is given each time a header has it |
| `\*\formfield` | after the paragraph, as go-fast-ooxml gives a Word form field: the field's `note` of type `field` carries the field's name (`\*\ffname`) in `Attrs["field"]`; a drop-down list's values (`\*\ffl`) follow as a `note` of type `choices`, one value per line, and a ticked check box (`\fftype1`) as a `paragraph` `checked` with `Attrs["control"]` `checkbox`, each with the name in `Attrs["field"]`. What is chosen, or typed, is the text of the field's result (`\fldrslt`): a drop-down list (`\fftype2`) whose result holds no text gives where the field stands the entry its data says is chosen, as go-fast-ooxml reads a `FORMDROPDOWN` field: the entry `\ffres` names, counted from 0 among the `\*\ffl` entries as the file lists them, else the one it starts with (`\ffdefres`), else its first; an entry the list does not have, or one with no text, gives nothing, a field whose result does have text keeps that, and the `choices` note is given in every case. RTF has one value .docx has not: `\ffres25` is what Word writes for a field with no result of its own, which shows its default (a check box reads it so, below), and Word's lists hold 25 entries at most, so `\ffres25` names an entry only in a list that has an entry 25 and otherwise says the default, `\ffdefres`, is chosen. The entry is text of the paragraph, with the formatting, the display reasons and the link of text where the field stands; a paragraph it begins is traced from the field's group. A drop-down list outside a field (`\*\formfield` alone) has no result to stand in for and gives its `choices` note only. The macros the field runs on entry and on exit (`\*\ffentrymcr`, `\*\ffexitmcr`) are named on its note, in `Attrs["entry_macro"]` and `Attrs["exit_macro"]`, and the field is counted in `input.active_content` as a "field that runs a macro", once however many it names: RTF holds their names, not their code. A form field outside a field has no note: it is counted in `input.unread_content` too, "field that runs a macro (what it runs)". A box is ticked when `\ffres` is 1, or when `\ffres` is 25 or absent and its default, `\ffdefres`, is 1; an unticked box gives nothing more than its note |
| `\*\bkmkstart` at the start of a paragraph | `Loc.Anchor` |
| the bytes of the file a block comes from | `Loc.Offset` and `Loc.Length`: a paragraph (heading, list item, quote, code) from the token that gives it its first character to the end of the one that ends it (`\par`, `\cell`, `\page`...), line ends before a token not counted, and a `code` block of several paragraphs of code joined into one from the first paragraph's first character to the end of the last one's; a table over its paragraphs, each row in `Table.RowLocs`; a footnote or comment over its paragraphs; a tracked deletion's note over the deleted run, from the token of its first character to the end of the token of its last (the characters deleted one after another in a paragraph are one run and one note); a field's instruction note and a picture over their groups (`{\field ...}`, `{\pict ...}`), and so a form field's `choices` note and `checked` paragraph over their field's; the paragraphs of WordArt text over the group of the shape or picture that draws it (`{\shp ...}`, `{\pict ...}`); a thematic break at the `\par` that ends it, or by the group of Word's horizontal-line shape; a cell with no text at the token that ends it. Offsets count from the first byte of the file, a byte-order mark included. Text read from the HTML an RTF file encapsulates (`\fromhtml`) is a child document, placed in the HTML's bytes |
| `\info` | `Metadata`: `title`, `subject`, `author` (one entry), `keywords` (one entry), `creatim`, `revtim`; `operator`, `company`, `manager`, `category`, `comment`, `doccomm`, `hlinkbase`, `printim` (`printed`), `buptim` (`backed_up`) in `Extra`. A date whose numbers are all zero (`{\printim\yr0\mo0\dy0\hr0\min0}`, as Word writes for a document never printed) is no date, and nothing is said, as go-fast-msbin reads a zero date of a .doc file. Any other that is not a date that can be read (a year outside 1 to 9999, a month 13, a day its month does not have, such as 31 February, which is not rolled over into March, an hour past 23) fills no field: it is kept as written in `Extra` under its control word (`creatim`, `revtim`, `printim`, `buptim`), and said in `input.repaired` (info) in the words of go-fast-ooxml, go-fast-odf and go-fast-pdf ("the \creatim of the document information is not a date that can be read; it is kept as written in Metadata.Extra["creatim"]"). As written, for a date made of control words, is those words in the order of the file, each with its number in decimal as it is read (`\yr2024\mo13\dy1`): the words `\yr`, `\mo`, `\dy`, `\hr`, `\min` and `\sec`, nothing else of the group, a number with the sign and the value the reader takes it for (32 bits; leading zeros are not kept); `\deflang` gives `Language`, as the tag go-fast-core's `langid` has for the identifier (the table of [MS-LCID]); none for 1024 and for an identifier it names no tag |
| `\*\generator` | `Metadata.Application` only: the program that wrote the file is metadata, as in every go-fast library (go-fast-core v0.2.0 removed the stored kind `generator`) |

Text is decoded through `\uN` (with the `\ucN` fallback bytes skipped,
surrogate pairs joined) and `\'hh` through the code page of the current font
(`\cpgN`, else `\fcharsetN`) or of the document (`\ansicpgN`, `\ansi`,
`\mac`, `\pc`, `\pca`), decoded by go-fast-core's `charset`, the series' shared decoder.
Single-byte code pages 874, 1250 to 1258, the DOS code pages 437
(`\pc`, `\fcharset254`) and 850 (`\pca`, `\fcharset255`) and
Mac Roman (10000) are decoded, UTF-8 (65001), and the double-byte code
pages 932 (Japanese), 936 (Simplified Chinese), 949 (Korean) and 950
(Traditional Chinese, with the HKSCS pairs 950 leaves undefined), in `\'hh`
escapes and in raw 8-bit bytes alike; a lead byte and its trail byte may
come in two escapes. Where a code page leaves a byte or a pair undefined,
the decoding is the WHATWG Encoding Standard's: a byte 0x80 to 0x9F a
single-byte code page leaves undefined is the C1 control of the same
value, which the text conventions then read as the windows-1252 character
of that value, or as U+FFFD where windows-1252 has none
(`text.c1_read_as_windows_1252`, below);
in 932, lead bytes 0xF0 to 0xF9 are U+E000 to U+E757 and byte 0x80 alone
is U+0080, read the same way as the euro sign; in 936, 0xAAA1 to 0xAFFE, 0xF8A1 to 0xFEFE and 0xA140 to 0xA7A0
are U+E000 to U+E765, and 0x80 is the euro sign. Any other byte or pair the
table does not map, and a lead byte with no trail byte, are one U+FFFD each
(a lead byte followed by an ASCII byte that makes no character with it is
U+FFFD, and the ASCII byte is read again), and `text.unmapped_glyphs`
names the code page. Text in a font named Symbol, Wingdings, Wingdings 2,
Wingdings 3 or Webdings (the font table's names) is translated to the
characters the font draws by go-fast-core's `symbol`, as go-fast-ooxml
and go-fast-msbin translate it: typed bytes, `\'hh` escapes, and `\uN`
of 0x20 to 0xFF or in the private range U+F020 to U+F0FF where Word puts
the fonts' codes; so `{\f3\'b7}` in Symbol is a bullet, `a` in Symbol
is alpha, and a Wingdings `\listtext` bullet, or text in Wingdings in a
`SYMBOL` field's result, reads as the character shown (a `SYMBOL` field
whose result holds no text gives its character from its instruction: see
`\field` above). A code the font gives no character for is
U+FFFD with `text.unmapped_glyphs`. Other code pages (Johab 1361, ...) are not
decoded.

Some programs write characters that are not escaped as UTF-8, whatever code
page the file names, if any. Where every such byte in the file, outside
`\binN` data and what follows the document's end, is part of a character of
UTF-8, they are read as UTF-8, with `text.encoding_detected`; this is so for
metadata, list labels and the HTML of a `\fromhtml1` document too. `\'hh`
escapes stay in their code page, text in a double-byte code page is read in
that, and typed bytes in a symbol font stay codes of the font. One such byte
that is not UTF-8, and all of them are read in their code page. The file is
read a second time to decide this, and only where it has such a byte. The ligatures
U+FB00 to U+FB06 (Mac Roman has two) are written as their letters.

Destinations marked `\*` that this library does not know are skipped, as the
specification asks. So are theme data, the colour scheme map, the data
store, latent styles, rsid tables and the like, which hold no text.

## What the file declares

Everything the file contains is extracted. A block, span or table region
carries a display reason (`Block.Display`, JSON `display`) only where the
file states outright that its text is not shown. RTF declares this:

| Reason | Declared by |
|---|---|
| `hidden` | A header or footer the document's settings switch off (see `\header*` above). `\v` (hidden text) on the run, or set by a paragraph style (`\sN`) or a character style (`\csN`) of the `\stylesheet`, followed through `\sbasedon`. The style's `\v` applies where `\s` or `\cs` stands; `\v0` written after it wins, and `\plain` ends it. A picture (`\pict`) stands in the text as a character does, and what is declared of text where it stands is declared of it: its `image` block carries `hidden` on the whole block where text there would (read by the same code as the text's, from the character properties in effect where `\pict` stands, a shape's picture from those where its shape stands in the text), and so do the other blocks the picture gives, the WordArt text it draws, the break of a horizontal line and, with `ImagesNone`, the note of its alternative text. A shape (`\shp`, `\shpgrp`) stands in the text where it is anchored, and is read the same way, with a picture or without one: what the shape itself gives carries `hidden` where text at its anchor would (the character properties in effect where `\shp` stands): its pictures, its own WordArt text, the break of a horizontal line; the shapes of a group anchored in hidden text too, each having the group's properties in effect. The text of a shape's text box (`\shptxt`) is text of its own and goes by its own character properties, which are the anchor's until the box changes them: in a shape anchored in hidden text it is hidden as well, unless the box says otherwise (`\plain`, which Word writes at the start of a text box, or `\v0`), and then the shape's picture is hidden and its text is not; a box whose text sets `\v` is hidden in a shape that is not. A picture or a shape in text a tracked change removed (`\deleted`) has no reason, as that text has none (it is a `deletion` note). Also the shape property `fHidden` set to true (`{\sp{\sn fHidden}{\sv 1}}`, wherever it stands in the shape): every block of the shape's text box (`\shptxt`) and its pictures carry `hidden` on the whole block, and so do those of the shapes in a hidden group (`\shpgrp`). `{\sv 0}` gives nothing |
| `no_ink` | none. RTF has no control that draws text with no paint: character colour (`\cf`) is a colour-table entry with no transparency, and outline, emboss and shadow effects still draw the letters |

A hidden passage of a paragraph is a span with `display` set; a paragraph
hidden throughout carries the reason on the block. The span covers what the
group hides, white space included, so that taking it out gives the text
Word shows: `Closing{\v  hidden}.` gives "Closing.", and `Visible {\v
secret} text.` gives "Visible  text.", with the two spaces the file keeps
outside the group (go-fast-core v0.1.26). In a table, a cell that
holds hidden text is a `Table.Display` region. A comment's or footnote's
hidden passages are spans like a paragraph's. `RenderOptions.ExcludeDisplay`
(the command's `-exclude-display`) leaves such text out of Markdown and
plain text.

Not reported, because the file does not declare them: the colour of text
against what is behind it, the size of text (`\fs0` included), where a
shape is placed and what it covers. Colour, size, position and overlap are
not judged. Nor is `\webhidden`, which hides text only in Word's Web Layout
and on web pages, a condition: Word puts it on the page numbers of every
table of contents, which the document shows.

Data the file keeps without showing it has no reason either, and stays
where its provenance puts it: field instructions, and index and
table-of-contents entries (`\xe`, `\tc`, `\tcn`), are `note` blocks of type
`field` after their paragraph, written as Word writes the field
(`XE entry`, `TC entry`), each with `Attrs["stored"] = "field_code"`, so
that Markdown, HTML and text leave them out unless stored data of that kind is
asked for, as go-fast-ooxml does for .docx; tracked deletions are `note` blocks of type
`deletion`, the text being given as if the changes were accepted; document
properties are metadata; the rest is in the stored part.

Characters that display as nothing (zero-width characters, Unicode tag
characters, bidirectional controls, variation selectors) are kept in the
text as the file has them.

The library reports what the file declares about its content; it does not
judge whether text is visible or harmful, and the absence of a reason says
nothing about either. Threat detection is outside this library.

### The stored part

What belongs to the file and is shown on no page goes to the `stored` part,
which carries no reason (the renderers leave it out unless
`RenderOptions.Stored` or `RenderOptions.StoredKinds`, the command's
`-stored[=kinds]`), each block with `Attrs["stored"]`. Field notes in the
body carry `Attrs["stored"] = "field_code"` and are left out the same way.
In the stored part:

| `stored` | What |
|---|---|
| `document_variable` | `\*\docvar {name}{value}`, as `name: value`, with `Attrs["name"]` |
| `custom_property` | `\*\userprops`: `\propname` and `\staticval`, as `name: value` |
| `after_end` | text after the closing brace of the document. The part carries `input.trailing_data`, whose message gives the number of bytes after the brace. White space, NUL bytes and `0x1A` (Ctrl-Z, the DOS end-of-file mark) alone there are not data: they give neither a block nor the warning. Any other byte counts, however few |

## Warnings

Besides the shared codes (`limit.exceeded`, `part.no_text`,
`part.image_only`, `child.*`). `part.image_only` is for a body of
pictures alone, whether they have alternative text or not and whatever
`Options.Images` is: with `ImagesNone` the notes of their alternative
text, the library's only notes of type `attribute`, do not make the body
one with text, nor does the text drawn in a picture:

| Code | Severity | What happened |
|---|---|---|
| `input.repaired` | info | the file ends inside open groups; it was read as far as it goes ("the file ends inside 2 groups; it was read as far as it goes"); a date of `\info` that is not a date that can be read, kept as written in `Metadata.Extra` (one warning for each, on the document); dates of comments or of tracked deletions that are not dates, kept as written on their notes (one warning on the body, with their number: "2 dates of comments or of tracked deletions are not dates that can be read; they are kept as written in the notes' Attrs["date"]") |
| `input.external_reference` | warning | a linked object, a picture linked to a file or address (the shape property `pibFlags` with `msoblipflagLinkToFile`, of a shape or of a picture's `\picprop`, as go-fast-msbin reads it; one with the `INCLUDEPICTURE` field that shows it), an `INCLUDEPICTURE`, `INCLUDETEXT`, `INCLUDE`, `LINK` or `IMPORT` field, a `DATABASE` field (the result of a query of a database or another data source), an `RD` field (a file a table of contents or an index takes in), a remote `\*\template`; nothing was fetched. A field's type is the first word of its instruction as go-fast-core's `fieldcode` reads it, as for .doc and .docx; a field nested in another's instruction counts too. A `LINK` field together with the linked object it shows (`\objlink`, `\objautlink` in its result) is one place, as go-fast-core counts places and go-fast-msbin and go-fast-ooxml count them. The message gives the number of places, worded by go-fast-core's `ExternalReferenceMessage`, as in every go-fast library: "2 references to files or addresses outside the document; nothing was fetched" |
| `input.active_content` | info | a `DDE` or `DDEAUTO` field (its instruction is the field's note), a `MACROBUTTON` field, which runs a macro when clicked (its instruction, which names the macro, is the field's note; counted as a "field that runs a macro", as go-fast-msbin and go-fast-ooxml count it and as go-fast-odf counts a `text:execute-macro` field), a `HYPERLINK` field whose address is `javascript:` or `vbscript:`, which runs a script when followed (read by go-fast-core's `fieldcode.ScriptLink`; its instruction is the field's note and its address the link's; counted as an "address that runs a script (javascript:, vbscript:)", as go-fast-html counts such a link), an ActiveX control (`\objocx`; its data is handed to `Options.Child`), a `PRINT` field, which sends its instruction's text to the printer when the document is printed (its instruction is the field's note; "field that sends code to the printer"), a form field that runs a macro on entry or exit (the macros named on the field's note; a "field that runs a macro", as a `MACROBUTTON` field is, once for the field); nothing was run. A `CONTROL` or `HTMLCONTROL` field is not counted by its instruction: the `\objocx` object of its result is the control, counted once. The message, worded by go-fast-core's `ActiveContentMessage` as in every go-fast library, names each kind with its number: "2 DDE fields, 1 ActiveX control; none of it is run" |
| `text.tracked_changes` | info | the document has insertions (`\revised`) or deletions (`\deleted`) |
| `text.unmapped_glyphs` | warning | bytes in a code page that is not decoded, bytes above 0x9F (pairs, in a double-byte code page) their code page leaves undefined, codes a symbol font gives no character for, bytes above 0x7F in another font with `\fcharset2` other than 0xB7, unpaired surrogates. One warning for the body: with more than one code page it gives the total, says what happened in each of the first eight (in the order of their numbers) and counts the rest. The first 64 code pages met are counted one by one; past them the rest are counted together, and the message says "at least" so many more |
| `image.as_stored` | warning | with `ImagesData`, a JPEG of four inks, or the bitmap of a drawing, that cannot be made is given as it is stored, as it is damaged, or a limit leaves no room for it ("Cropped pictures", "Drawings of Windows") |
| `image.unsupported_encoding` | warning | with `ImagesData`, a picture in a format whose bytes cannot be given as a file (device-dependent bitmap, OS/2 metafile, no format named) |
| `input.trailing_data` | info | data follows the document's closing brace; the message gives how many bytes. Its text is in the stored part as `after_end`. On the document when there is no stored part to carry it |
| `input.unread_content` | warning | content this version does not read: equations (`\mmath`, and equation objects); a form field outside a field, whose macros no note names ("field that runs a macro (what it runs)"); the message, worded by go-fast-core's `UnreadContentMessage` as in every go-fast library, names it with the count: "2 equations" |
| `input.stream_damaged` | warning | an embedded object's compound file could not be read to its end; what was read of its file is handed on. The message gives the number of objects |
| `text.control_characters_removed` | info | control characters with no meaning as text (in `\'xx`, `\uN` or the bytes of the text) were removed, in the body or the metadata; the message gives the count. One in a level's `\leveltext` is left out of each label the library writes from it and counted for each. Raw line breaks in the source are not text and are not counted. Those in the bytes after the end of the document, which the stored part gives, are left out and not counted. A code point from U+0080 to U+009F is not removed and not counted here (`text.c1_read_as_windows_1252`) |
| `text.encoding_detected` | warning | characters that are not escaped are all valid UTF-8 and were read as UTF-8; the message gives the code page the file names, or says that it names none. Once, on the document |
| `text.c1_read_as_windows_1252` | warning | code points from U+0080 to U+009F were read as the windows-1252 characters of their values (U+0080 as the euro sign, U+0092 as the right single quotation mark; U+0085 is the ellipsis, not a line end and not white space), and those of the five values windows-1252 leaves undefined (U+0081, U+008D, U+008F, U+0090, U+009D) were replaced by U+FFFD: the rule of the series (go-fast-core's README, Text conventions), by go-fast-core's `clean` and `blocktext`. None is removed. Such a code point is one written as `\uN` (`\u146?` for an apostrophe), or the one a byte 0x80 to 0x9F stands for where the code page of the text gives the byte no character (in windows-1252 the five above; `\'98` in 1251; `\'80` alone in 932) or, in ISO 8859-2 to 8859-8, 8859-10 and 8859-13 to 8859-15 (code pages 28592 to 28598, 28600 and 28603 to 28605), is a control of that standard, all 32 of them. A byte its code page gives a character (`\'80` to `\'9f` in windows-1252 but the five) is that character, as it always was, and is not counted. The same in every text the library gives: the body, table cells, labels (one in a level's `\leveltext` is counted for each label written from it), headers, notes, names, the metadata and the stored text. Those of text that is read and given nowhere (the name of a style) are not counted. Two strings are cleaned by go-fast-core with no count, which it gives none of for a bounded name: the label of a file embedded as a Package (`oleobject.Unpackage`), and a link's address once its parts are put together (`clean.Address`; each part is counted before). One warning on the body; the message, worded by go-fast-core as in every library, gives both counts |
| `text.numbering_format_unknown` | warning | label numbers were written in decimal because go-fast-core's `numbering` does not write their format: the label of a list item the library writes from the list table (a `\levelnfc` such as 45, `hebrew1`), and the number of a footnote or an endnote (`\ftnndbnum`). Each number has its value; the label is not the one the document shows. Only the numbers of labels given are counted: not those of an item whose label the file writes (`\listtext`), of an empty item, or of a note with no text. One warning on the body; the message, worded by go-fast-core's `numbering.UnknownFormats` as in every library, gives the count for each format by its name: "3 label numbers in the numbering format "hebrew1" were written in decimal, as the format is not known" |

This library has no codes of its own. `rtf.unread_content` and `rtf.control_characters_removed`, before v0.2.0, are the two shared codes above; the Go names `WarnUnreadContent` and `WarnControlCharsRemoved`, deprecated since then, were removed after v0.4.3: use `gofastcore.WarnInputUnreadContent` and `gofastcore.WarnTextControlCharactersRemoved`.

## Limits

| Limit | Default | What it bounds |
|---|---|---|
| `Limits.MaxInputBytes` | 1 GiB | the file; larger is `ErrLimitExceeded` |
| `Limits.MaxTextBytes` | 256 MiB and 8 times the size of the file (core) | text of blocks, cells, markers and link targets, with go-fast-core's costs (`BlockCost` for a block; for a table `RowCost` for each row, `CellCost` for each cell, the empty cells that make its rows a grid included, and `DetailCost` for each cell that has a link with `Options.Spans`), shared with embedded documents; the body is cut off at the limit with `limit.exceeded`, worded by core's `TextLimitMessage`: "the limit on text (Limits.MaxTextBytes) was reached; the document is cut off there" |
| `Limits.MaxDecodedBytes` | 1 GiB | picture bytes kept with `ImagesData`, WMF and EMF drawings whatever `Options.Images` is, embedded object data and encapsulated HTML handed to `Options.Child`, shared with embedded documents; past it, pictures have no data, the text drawn in them is not read, and objects are listed, not read, with `limit.exceeded` worded by core's `DecodeLimitMessage`; encapsulated HTML past it is listed and not handed on (the RTF is read), with `limit.exceeded` on the document |
| `Extractor.MaxGroupDepth` | 1024 | nesting of groups, each further destination that a group begins counted as a group; deeper groups are not read, with `limit.exceeded`; the text of a destination past it is read as text of what it stands in |
| `Limits.MaxDepth` | 4 (core) | nesting of embedded documents; an object past it is listed with `limit.exceeded` (core's `ExtractChild`) |

Smaller fixed bounds: a field instruction or index entry holds 32 KiB, a
metadata item 64 KiB, the generator (`\*\generator`) 4 KiB, a document
variable's or custom property's name 1 KiB and value 64 KiB, a tracked
deletion 1 MiB, a comment author 1 KiB, a form field's name, choice or macro name
4 KiB, a picture's or shape's description and WordArt's text 64 KiB, a bookmark name and a
list marker 256 bytes, an embedded object's name 1 KiB and class 256
bytes, a packaged file's label (which names the child) 4 KiB, a comment
date (`\atndate`) 32 bytes, a date of `\info` kept as written 256 bytes, a revision author 512 bytes; 16,384 document variables, as many
custom properties and as many revision authors are kept, 4,096 embedded
documents are listed (the objects past them are neither handed to
`Options.Child` nor listed, as go-fast-odf, go-fast-msbin and go-fast-pdf
bound theirs: "embedded objects past 4096 were not listed", with their
number; such an object's `\result` is still read, and its picture carries
no `child`; the HTML a `\fromhtml1` document encapsulates is one of the
4,096), 65,536 fonts,
paragraph styles, character styles, lists and list overrides each, and
1,024 choices of one form field; fields nest at most 256 deep; the text after
the document's end holds 1 MiB; a table has at most 1,048,576 rows, and a
row definition gives the merges of at most 4,096 cells (`\cellx`; the
text of the cells past them is read). A bound that cuts or leaves out
content gives one `limit.exceeded` warning (severity `error`) for each
bound, saying how many items it cut or left out and, for text, how many
bytes: on the body for what goes to the body, on the stored part for
stored data (on the document when there is no stored part), and on the
document for metadata, the names of embedded objects and the objects
not listed. Without
`ImagesData`, at most 64 KiB of a picture is decoded, to read its size, but
for a WMF or EMF drawing, which is decoded whole for its text.

Other bounds apply to data that is only used inside the library, never
given, and say nothing: a style name is read up to 512 bytes, only to
find what it declares (no name core's `KindOfStyle` knows is longer); a shape property's name up to 256 bytes, and the values
of `fHidden` and `fHorizRule`, to match and read them; `\*\template` up to
2 KiB, only to see whether it is remote; the first 64 words of a field
instruction, to find a `HYPERLINK` target, and its first word up to 64
bytes, to find the fields counted in warnings; nine levels of a list
definition, and 64 characters of a level's template (`\leveltext`); a control word's name up to 32 letters and its number up to
10 digits, a longer number being taken
as the largest 32-bit one (the specification bounds both more tightly);
a font's name up to 64 bytes, only to know a symbol font.
Table nesting deeper than 64 is taken as 64.

## Cropped pictures

A picture that the document crops is given whole, as the file holds it,
also what the document does not show, so that a program sees all that is in
its documents. `Image.Crop` says what `\piccropl`, `\piccropr`, `\piccropt`
and `\piccropb` cut off, as parts of `\picwgoal` and `\pichgoal`, and the
size of the picture whole, with `ImagesMeta` too, so that a program can cut
the part shown itself; it is absent for a picture that is not cropped.
`Image.ID` and the size are those of the whole picture. A side below zero,
which adds a border, is not added and not said; a crop of less than half a
pixel is none. The picture of a shape has these words as that of the text
does; the shape's own `cropFromLeft`, `cropFromRight`, `cropFromTop` and
`cropFromBottom`, which say the same, are not read. A shape that is turned
or mirrored, or that is not a rectangle, gives its picture upright and as
a rectangle.

**A JPEG of four inks (CMYK) is given as an RGB JPEG**, as go-fast-core's
README has it (Images): few programs show the colours of inks, and some
show them inverted. Its `Image.ID` does not say so. It is decoded by Go's
`image/jpeg` and written again at quality 92. Its header says before that
what it takes: no more than 268,435,456 pixels, 100 scans and 1 GiB of
memory, and for all the pictures of a document and those embedded in it 8
times `MaxDecodedBytes`, counted apart from it as go-fast-core reckons it
(`picture.Floor`). Past that it is given as it is stored, with
`image.as_stored` and `limit.exceeded`. The data made may be as much as
`MaxDecodedBytes`; past that too a picture is given as it is stored. Each
stored picture is given once. Pictures are made several at a time, with
`Options.Workers` as many at most (all the CPUs by default) and with up to
256 MiB for all that are made at once, and the document is the same with
any number of workers. One that cannot be decoded is given as it is
stored, with the warning `image.as_stored`.

## Drawings of Windows

A picture that the file says is a WMF or EMF (`\wmetafile`, `\emfblip`) is
read for two things, by go-fast-core's `metafile` and as its README has them
(Images). One that paints one bitmap and nothing else that is seen is given
as that bitmap: a PNG, with `-bitmap` in its `Image.ID` (`pict-2-bitmap`).
Any other is given as it is stored; it is never drawn. The text that it draws
is a `note` of type `picture_text` after it, before that of WordArt, with the
same place, and with `ImagesNone` too: the labels of a diagram, or the cells
of an embedded worksheet. RTF holds a picture again at every place that shows
it, such as the header of every section; the text of equal ones is given
once, and `Attrs["picture"]` is the ID of the first of them. What cannot be
read of these drawings (records of EMF+, damage, text whose characters the
file does not give) is counted in `input.unread_content`.

The picture of an embedded object has the number of its file in
`Document.Children` as `Attrs["child"]`. Where `Options.Child` can be expected
to read the file (`Options.ReadsChild`), the text drawn in the picture is left
out, as the file itself has it, but for the label of an icon, which the file
does not have. The command says so (`Options.ChildReads`) of
every embedded file that begins as an RTF file does, but not where
`-children=false` leaves the embedded files out of Markdown, HTML and text.

Other drawings (`\macpict`, `\pmmetafile`) are given as they are stored, or
with no data, and their text is not read and not counted.

## What is not read

- Code pages other than those listed above (Johab 1361, ...).
- Symbol fonts other than Symbol, Wingdings, Wingdings 2, Wingdings 3
  and Webdings (a font with `\fcharset2` and another name, such as
  Marlett) are not mapped to the characters they draw: bytes below 0x80
  are given as ASCII, and bytes above 0x7F are U+FFFD with
  `text.unmapped_glyphs`, except 0xB7, a bullet (U+2022).
- Old-style numbering (`\pn`, Word 6 and 95) without `\pntext`: the
  number is not computed.
- Equations (`\mmath`), the default text and help text of form fields,
  drawing objects other than text boxes and pictures, `\pmmetafile` data.

## The command

```
go install github.com/go-fast-docs/go-fast-rtf/cmd/gofastrtf@latest
gofastrtf report.rtf                       # JSON
gofastrtf -format markdown -exclude-display docs/
```

`-format` (`json`, the default, `markdown`, `html` or `text`), `-images`,
`-images-dir`, `-spans`, `-max-group-depth`, `-max-decoded-bytes`, `-max-text-bytes`,
`-timeout`, `-quiet`, `-o`, `-version`; `gofastrtf -h` lists them. An object
embedded in a document is read if it is an RTF file; anything else is
listed only (`child.unsupported`): the umbrella command `gofast` of [go-fast](https://github.com/go-fast-docs/go-fast) reads documents with files of other formats in them. The render
flags are the same in every go-fast command and affect Markdown, HTML and text
only; JSON always has everything:

| Flag | Effect |
|---|---|
| `-furniture` | in Markdown, HTML and text, include running headers and footers |
| `-stored[=kinds]` | in Markdown, HTML and text, include stored data (data the file keeps but shows nowhere): all of it (`-stored`, `=true`, `=all`), or with =kinds only those kinds, comma- or `+`-separated (core's `StoredKindNames()`; those RTF writes are `field_code`, `document_variable`, `after_end` and `custom_property`). `=false` or `=` turn it off; an unknown kind is an error listing the kinds, exit status 2 |
| `-part-markers` | in Markdown, HTML and text, put a line before each part saying which part it is |
| `-loc-markers` | in Markdown, HTML and text, put a line before each block with its place, its part and its location as the JSON gives it (`<!-- loc body 1 offset=1234 length=310 -->` in Markdown, `[loc ...]` in text), so that a chunk keeps its citation; in HTML these are data attributes of the block's element |
| `-fragment` | in HTML, write one `<article>` to put into another page, not a page of its own |
| `-children` (default true) | in Markdown, HTML and text, include embedded documents (here, objects the command reads: embedded RTF files), each after a line naming it (`[child 1: name]` in text, `<!-- child 1: name -->` in Markdown); a child that was not read gives only that line; `-children=false` leaves them out; `-children=separate` writes each embedded document, in every format, as a document of its own after its file, with its `source.origin` (in JSON a line each, also for one input) |
| `-emphasis` (default true) | in Markdown and HTML, write bold, italic, struck out, code, superscript and subscript text as such, and in Markdown escape the characters of the text that would be read as markup within a line; `-emphasis=false` leaves both out and keeps the links |
| `-exclude-display[=reasons]` | in Markdown, HTML and text, leave out what the file declares not displayed: all of it (alone, `=true` or `=all`), or with `=reasons` only those reasons (`hidden`, `no_ink`, joined by `,` or `+`); `=false` or `=` turns it off, and any other value, `unknown` included, is an error |

`-spans` reports bold, italic and the like, and links, as spans; it is on for
Markdown and HTML, which write them, unless `-spans=false` is given. `-images files`
saves the pictures to files, which Markdown, HTML and JSON (`src`) link to: in the
folder `-images-dir` names, which stands for `-images files`, or beside the
output, `report.images` for `-o report.md`. A picture has one file, named
after its bytes, and nothing in the folder is ever replaced (go-fast-core's
README, Images). A picture with no file and no address of the web is the
comment `<!-- image -->` in Markdown, with its alternative text on the next
line, as a link where the picture stands in one.

Messages go to standard error; the exit status is 1 if a file could not be
read.

`-timeout` is the longest one file may take, with the files embedded in
it (a duration such as `10s`; 30s by default, `0` for no limit): one
that takes longer fails with a line that names it and the limit, nothing
of it is written, and the next is read.
The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest
legitimate file that fitted in its memory took 23.8 s beside other work; a PDF
report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs
a longer `-timeout` on such a board.

## Layout

| Path | What |
|---|---|
| `extract.go` | `Extractor`, `Extract`, `ExtractFile`, the stored kind `StoredCustomProperty`, limits |
| `internal/token` | the tokenizer |
| `internal/htmlrtf` | de-encapsulation of HTML (`\fromhtml1`) |
| `internal/reader` | groups, destinations and the blocks they become |
| `cmd/gofastrtf` | the command |

## Running the tests

```
go test -short ./...
go test -run XXX -fuzz FuzzExtract -fuzztime=20s .
go test -run XXX -fuzz FuzzLexer -fuzztime=20s ./internal/token
go test -run TestCorpus -v .                  # with the public corpus
go test -run XXX -bench BenchmarkExtract .    # with the public corpus
```

Every fuzz target in `.github/fuzz-targets.txt` is fuzzed for 20 seconds on every change of code, and for 10 minutes on Mondays while the code changed since the last such run that passed (on the first Monday of the month otherwise), each run going on from what the earlier runs found.

Every fixture is written by the tests themselves. `TestCorpus` and
`BenchmarkExtract` read the series' public corpus (`GOFAST_CORPUS`, or
`../.testdata/corpus`) and are skipped without it; no corpus file is in
this repository.

## Licence

MIT. The code pages are decoded by go-fast-core's `charset`, whose tables
and their sources are in go-fast-core's NOTICE; see [`NOTICE`](NOTICE).

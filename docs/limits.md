# Limits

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

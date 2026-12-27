# The command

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
| `-exclude-notes[=kinds]` | in Markdown, HTML and text, leave out notes: comments, text that tracked changes removed, speaker's notes and the rest, or only the kinds named (`=comment,deletion`); JSON always has everything |

`-spans` reports bold, italic and the like, and links, as spans; it is on for
Markdown and HTML, which write them, unless `-spans=false` is given. `-images files`
saves the pictures to files, which Markdown, HTML and JSON (`src`) link to: in the
folder `-images-dir` names, which stands for `-images files`, or beside the
output, `report.images` for `-o report.md`. A picture has one file, named
after its bytes, and nothing in the folder is ever replaced (go-fast-core's
documentation, Images). A picture with no file and no address of the web is the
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

# go-fast-rtf

Reads RTF files (Rich Text Format, up to its last version, 1.9.1) into structured documents: headings, paragraphs, lists, tables, notes and pictures, each block traced to its source. The library uses the standard library and go-fast-core only.

**Status: v0.18.0 (2026-12-27), on go-fast-core v0.19.0 (schema 0.5).** The module is before v1.0: a minor version may change the Go API. What changed in each release is in [CHANGELOG.md](CHANGELOG.md), and what is not yet released in [`changelog.d`](changelog.d).

## What it reads

`.rtf` files in Unicode or in the code pages of Windows, DOS and the Macintosh. HTML that Outlook keeps inside RTF is taken out and handed on as a document of its own. [How it maps](docs/mapping.md) says what each part of a file becomes, and what is not read.

To read files of every format, archives among them, use [gofast](https://github.com/go-fast-docs/go-fast), the command and package that bring the libraries of the series together.

## Use it from Go

```sh
go get github.com/go-fast-docs/go-fast-rtf
```

```go
import (
	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-rtf"
)

doc, err := gofastrtf.ExtractFile(ctx, "letter.rtf", nil)
if err != nil {
	return err // wraps gofastcore.ErrMalformed, ErrLimitExceeded, ...
}
fmt.Println(doc.Markdown())
```

It needs Go 1.26 or later. The document is the same for every library of the series; [go-fast-core](https://github.com/go-fast-docs/go-fast-core) says what it holds.

## Use the command

```sh
go install github.com/go-fast-docs/go-fast-rtf/cmd/gofastrtf@latest

gofastrtf report.rtf                          # JSON
gofastrtf -format markdown -o report.md report.rtf
gofastrtf letters/ > letters.jsonl             # every .rtf file below a folder, one line each
```

| Option | |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o FILE` | write to a file |
| `-images` | `meta` (the default): a block for each picture. `data`: the bytes too, in JSON. `files`: pictures saved to files that the output links to. `none`: no pictures |
| `-spans` | bold, italic and links as spans in JSON; Markdown and HTML have them anyway |
| `-exclude-display` | leave out what the file declares hidden or drawn with no ink |
| `-exclude-notes` | leave out comments, deleted text and other notes |
| `-stored` | include what the file keeps but shows nowhere (field codes, document properties) |
| `-children=separate` | write each embedded file as a document of its own |
| `-timeout 10s` | the longest one file may take (30 s by default) |

`gofastrtf -h` lists every option, and [The command](docs/command.md) explains them.

## What to know first

- **A document has one part**, its body: RTF does not say where its pages end.
- **List numbers are counted as Word counts them**, and are in `Marker`, not in the text.
- **Every block can be cited** by its bytes in the file (`Loc.Offset`, `Loc.Length`).
- **Damage is a warning, not an error.** What can be read is returned, and `Warnings` say what could not.
- **Hidden content is given, and marked.** What the file declares not shown carries `Display`, and can be left out. Nothing is judged from how it looks.
- **Nothing is run and nothing is fetched**, and there is no OCR.

## Limits

What a file may cost is bounded, and a document that reaches a limit is cut there, with the warning `limit.exceeded`. By default a file may hold 256 MiB of text and 8 times its own size (`Limits.MaxTextBytes`), and be 1 GiB large (`Limits.MaxInputBytes`). [Limits](docs/limits.md) lists the others. The library sets no limit of time: give `Extract` a context with a deadline where strangers send the files. [SECURITY.md](SECURITY.md) says what is promised about such files.

## Speed

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26), reading the text of the RTF files took 0.47 s with one worker and 0.12 s with 24. striprtf took 9.69 and 1.12 s, pandoc 59.57 and 8.94 s. [Speed and memory](docs/speed.md) has more, and how to trade memory for time.

## Documentation

- [Using the library](docs/library.md)
- [The command](docs/command.md)
- [How it maps](docs/mapping.md): text, lists, tables, fields, notes, pictures
- [What the file declares](docs/display.md) about what is shown, and the stored part
- [Warnings](docs/warnings.md): every code and what it means
- [Limits](docs/limits.md)
- [Development](docs/development.md): the packages and the tests

The documentation of each function is on [pkg.go.dev](https://pkg.go.dev/github.com/go-fast-docs/go-fast-rtf).

## Licence

Apache License 2.0, see [LICENSE](LICENSE), with the credits to keep in [NOTICE](NOTICE). Releases up to v0.17.0 were published under the MIT License and stay under it. The licence does not cover the go-fast name and logo: [TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md) says what they may be used for. The code pages are go-fast-core's, whose NOTICE has their terms.

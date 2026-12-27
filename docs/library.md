# Using the library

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

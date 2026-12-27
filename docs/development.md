# Development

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

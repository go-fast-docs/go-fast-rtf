// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Command gofastrtf extracts RTF files into the shared document model of
// the go-fast libraries and prints them as JSON, Markdown or plain text.
//
//	gofastrtf [flags] file-or-directory...
//
// A directory stands for the .rtf files in it and below it. With one input
// the JSON is indented; with several, each document is one line. Only the
// documents go to standard output: everything said about them goes to
// standard error, and the exit status is 1 if any input could not be read.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/imagefile"
	"github.com/go-fast-docs/go-fast-rtf"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// reads reports whether the command reads an embedded file
// (Options.ChildReads): whether it begins as an RTF file does, as Extract
// tells them.
func reads(_, _ string, r io.ReaderAt, size int64) bool {
	if r == nil {
		return false
	}
	head := make([]byte, min(size, 64))
	n, _ := r.ReadAt(head, 0)
	start := strings.TrimLeft(strings.TrimPrefix(string(head[:n]), "\xEF\xBB\xBF"), " \t\r\n")
	return strings.HasPrefix(start, `{\rtf`)
}

// run is the command: it reads args and writes documents to stdout and
// messages to stderr, and returns the exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gofastrtf", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var (
		format   = flags.String("format", "json", "what to print: json, markdown, html or text")
		output   = flags.String("o", "", "write to this file instead of standard output")
		maxDepth = flags.Int("max-group-depth", 0, "how deeply groups may nest (0: the default, 1024; -1: no limit)")
		maxBytes = flags.Int64("max-decoded-bytes", 0, "bytes of picture and object data kept, and of encapsulated HTML, from a file and the files embedded in it (0: the default, 1 GiB; -1: no limit)")
		maxText  = flags.Int64("max-text-bytes", 0, "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB and 8 times the size of the file; -1: no limit)")
		timeout  = gofastcore.AddTimeoutFlag(flags, "")
		quiet    = flags.Bool("quiet", false, "say nothing about files that were read; failures are still reported")
		version  = flags.Bool("version", false, "print the version and exit")
	)
	// The flags shared by every go-fast command (go-fast-core's documentation, "Commands").
	gofastcore.AddSpansFlag(flags, "")
	pictures := imagefile.AddFlags(flags, "")
	renderFlags := gofastcore.AddRenderFlags(flags)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gofastrtf [flags] file-or-directory...")
		fmt.Fprintln(stderr, "Extracts RTF files. A directory stands for the .rtf files in it and below it.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(stdout, "gofastrtf", moduleVersion())
		return 0
	}
	fail := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "gofastrtf: "+format+"\n", args...)
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}
	if *format != "json" && *format != "markdown" && *format != "html" && *format != "text" {
		return fail("unknown format %q: json, markdown, html or text", *format)
	}
	if *timeout < 0 {
		return fail("-timeout wants 0 (no limit) or more, not %v", *timeout)
	}
	opts := gofastcore.Options{Spans: renderFlags.Spans(*format)}
	opts.Limits.MaxDecodedBytes, opts.Limits.MaxTextBytes = *maxBytes, *maxText
	mode, saver, err := pictures.Output(imagefile.Target{Format: *format, File: *output}, renderFlags)
	if err != nil {
		return fail("%v", err)
	}
	opts.Images = mode
	extractor := &gofastrtf.Extractor{MaxGroupDepth: *maxDepth}
	// An object embedded in a document is read too if it is an RTF file.
	// Anything else is listed only: the command gofast of
	// github.com/go-fast-docs/go-fast reads documents with files of other
	// formats in them.
	opts.Child = func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		doc, err := extractor.Extract(ctx, r, size, o)
		if errors.Is(err, gofastcore.ErrMalformed) {
			return nil, fmt.Errorf("%w: not an RTF file", gofastcore.ErrUnsupported)
		}
		return doc, err
	}
	opts.Child = gofastcore.PointToGofast(opts.Child)
	render := &gofastcore.RenderOptions{}
	renderFlags.Apply(render)
	if *format == "json" || render.Children || renderFlags.Separate() {
		// Where -children=false leaves the embedded documents out, the text
		// drawn in the pictures that stand for them is given.
		opts.ChildReads = reads
	}

	var inputs []string
	status := 0
	for _, arg := range flags.Args() {
		info, err := os.Stat(arg)
		if err != nil {
			fmt.Fprintf(stderr, "gofastrtf: %v\n", err)
			status = 1
			continue
		}
		if !info.IsDir() {
			inputs = append(inputs, arg)
			continue
		}
		var found []string
		err = filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Fprintf(stderr, "gofastrtf: %v\n", err)
				status = 1
				return nil
			}
			if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".rtf") {
				found = append(found, path)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(stderr, "gofastrtf: %v\n", err)
			status = 1
		}
		sort.Strings(found)
		inputs = append(inputs, found...)
	}

	out := stdout
	if *output != "" {
		file, err := os.Create(*output)
		if err != nil {
			fmt.Fprintf(stderr, "gofastrtf: %v\n", err)
			return 1
		}
		defer file.Close()
		out = file
	}
	w := bufio.NewWriter(out)
	defer w.Flush()

	// JSON: indented for one input, one line per document for several.
	var jsonOpts *gofastcore.JSONOptions
	if len(inputs) == 1 {
		jsonOpts = &gofastcore.JSONOptions{Indent: "  "}
	}
	// HTML: a page for one document, one page of all for several.
	page := gofastcore.NewHTMLStream(w, render, len(inputs) == 1 && !renderFlags.Separate())

	written := 0
	for _, path := range inputs {
		if ctx.Err() != nil {
			fmt.Fprintln(stderr, "gofastrtf: interrupted")
			return 1
		}
		o := opts
		o.Name = filepath.Base(path)
		fctx, timed := gofastcore.StartFile(ctx, *timeout, 0)
		doc, err := extractor.ExtractFile(fctx, path, &o)
		err = timed(err)
		if err == nil {
			err = saver.Save(doc, "")
		}
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)
			status = 1
			continue
		}
		if !*quiet {
			if note := doc.Remarks("-max-decoded-bytes", "-max-text-bytes", "-max-group-depth=Extractor.MaxGroupDepth"); note != "" {
				fmt.Fprintf(stderr, "%s: %s\n", path, note)
			}
		}
		// With -children=separate, each embedded document is a document of
		// its own after its parent, traced to where it stands.
		docs := []*gofastcore.Document{doc}
		if renderFlags.Separate() {
			docs = doc.Separate()
		}
		for i, d := range docs {
			if err != nil {
				break
			}
			switch *format {
			case "json":
				o := jsonOpts
				if len(docs) > 1 {
					o = nil // one line per document
				}
				if err = d.WriteJSON(w, o); err == nil {
					err = w.WriteByte('\n')
				}
			case "html":
				name := ""
				if i == 0 {
					name = path // an embedded document begins with the line that names it
				}
				err = page.Write(d, name)
			case "markdown":
				if i > 0 {
					fmt.Fprintln(w)
				}
				if len(inputs) > 1 && i == 0 {
					if written > 0 {
						fmt.Fprintln(w)
					}
					fmt.Fprintf(w, "<!-- %s -->\n\n", strings.ReplaceAll(path, "--", "- -"))
				}
				if err = d.WriteMarkdown(w, render); err == nil {
					_, err = fmt.Fprintln(w)
				}
			default:
				if i > 0 {
					fmt.Fprintln(w)
				}
				if len(inputs) > 1 && i == 0 {
					if written > 0 {
						fmt.Fprintln(w)
					}
					fmt.Fprintf(w, "==> %s <==\n", path)
				}
				if err = d.WriteText(w, render); err == nil {
					_, err = fmt.Fprintln(w)
				}
			}
		}
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gofastrtf: writing %s: %v\n", path, err)
			return 1
		}
		written++
	}
	if *format == "html" {
		err := page.Close()
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gofastrtf: %v\n", err)
			return 1
		}
	}
	return status
}

// moduleVersion is the version this command was built from.
func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

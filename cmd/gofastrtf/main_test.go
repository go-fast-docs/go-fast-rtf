// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.rtf")
	src := `{\rtf1\ansi{\info{\title T}}\pard\outlinelevel0 Head\par\pard Body {\v hidden}\par}`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var doc gofastcore.Document
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Metadata.Title != "T" || len(doc.Parts) != 1 || doc.Source.Name != "a.rtf" {
		t.Fatalf("doc %+v", doc)
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr %q", errOut.String())
	}
	if b := doc.Parts[0].Blocks[1]; b.Display != gofastcore.DisplayHidden {
		t.Errorf("block %+v", b)
	}

	out.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"-format", "markdown", dir}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if got := out.String(); !strings.Contains(got, "Body hidden") {
		t.Errorf("markdown %q", got)
	}
	out.Reset()
	if code := run(context.Background(), []string{"-format", "markdown", "-exclude-display", dir}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if got := out.String(); !strings.Contains(got, "# Head") || strings.Contains(got, "hidden") {
		t.Errorf("markdown %q", got)
	}

	out.Reset()
	if code := run(context.Background(), []string{"-format", "text", "-part-markers", path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var plain bytes.Buffer
	if code := run(context.Background(), []string{"-format", "text", path}, &plain, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if out.String() == plain.String() || !strings.Contains(out.String(), "Body hidden") {
		t.Errorf("-part-markers gave %q, without %q", out.String(), plain.String())
	}

	if code := run(context.Background(), []string{filepath.Join(dir, "missing.rtf")}, &out, &errOut); code != 1 {
		t.Errorf("missing file: exit %d", code)
	}
	if code := run(context.Background(), []string{"-format", "xml", path}, &out, &errOut); code != 2 {
		t.Errorf("bad format: exit %d", code)
	}
}

// TestChildrenFlag checks that an embedded RTF file, read by the command's
// dispatcher, is printed after its line in text unless -children=false.
func TestChildrenFlag(t *testing.T) {
	inner := `{\rtf1\ansi\pard Inner words\par}`
	var b []byte
	le32 := func(v uint32) { b = append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)) }
	var pkg []byte
	pkg = append(pkg, 2, 0)
	pkg = append(pkg, "inner.rtf\x00C:\\inner.rtf\x00"...)
	pkg = append(pkg, 0, 0, 3, 0)
	pkg = append(pkg, 12, 0, 0, 0)
	pkg = append(pkg, `C:\inner.rtf`...)
	pkg = append(pkg, byte(len(inner)), 0, 0, 0)
	pkg = append(pkg, inner...)
	le32(0x0501)
	le32(2)
	le32(8)
	b = append(b, "Package\x00"...)
	le32(0)
	le32(0)
	le32(uint32(len(pkg)))
	b = append(b, pkg...)
	src := `{\rtf1\ansi\pard Outer {\object\objemb{\*\objclass Package}{\*\objdata ` +
		hex.EncodeToString(b) + `}{\result shown}}\par}`
	path := filepath.Join(t.TempDir(), "outer.rtf")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"-format", "text", path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "Outer shown") || !strings.Contains(got, "[child 1: inner.rtf]") || !strings.Contains(got, "Inner words") {
		t.Errorf("default: %q", got)
	}
	out.Reset()
	if code := run(context.Background(), []string{"-format", "text", "-children=false", path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got = out.String()
	if !strings.Contains(got, "Outer shown") || strings.Contains(got, "[child 1") || strings.Contains(got, "Inner words") {
		t.Errorf("-children=false: %q", got)
	}
	// -children=separate: the inner file is a document of its own, after
	// the outer one, naming itself and its parent; in JSON its origin is
	// the \object group.
	out.Reset()
	if code := run(context.Background(), []string{"-format", "text", "-children=separate", path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if got = out.String(); !strings.Contains(got, "[child 1: inner.rtf in outer.rtf]") || !strings.Contains(got, "Inner words") {
		t.Errorf("-children=separate: %q", got)
	}
	out.Reset()
	if code := run(context.Background(), []string{"-children=separate", path}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var child gofastcore.Document
	if len(lines) != 2 || json.Unmarshal([]byte(lines[1]), &child) != nil {
		t.Fatalf("separate JSON: %q", out.String())
	}
	if o := child.Source.Origin; o == nil || o.Path != "1" || o.Part != 1 || !strings.HasPrefix(src[o.Loc.Offset:], `{\object`) {
		t.Errorf("child origin %+v", o)
	}
}

func TestExcludeDisplayFlag(t *testing.T) {
	cases := []struct {
		args []string
		want gofastcore.Display
		err  bool
	}{
		{[]string{"-exclude-display"}, gofastcore.DisplayAny, false},
		{[]string{"-exclude-display=true"}, gofastcore.DisplayAny, false},
		{[]string{"-exclude-display=all"}, gofastcore.DisplayAny, false},
		{[]string{"-exclude-display=hidden"}, gofastcore.DisplayHidden, false},
		{[]string{"-exclude-display=no_ink"}, gofastcore.DisplayNoInk, false},
		{[]string{"-exclude-display=hidden,no_ink"}, gofastcore.DisplayHidden | gofastcore.DisplayNoInk, false},
		{[]string{"-exclude-display=hidden+no_ink"}, gofastcore.DisplayHidden | gofastcore.DisplayNoInk, false},
		{[]string{"-exclude-display="}, 0, false},
		{[]string{"-exclude-display=false"}, 0, false},
		{[]string{"-exclude-display=unknown"}, 0, true},
		{[]string{"-exclude-display=hidden,unknown"}, 0, true},
		{[]string{"-exclude-display=bogus"}, 0, true},
	}
	for _, c := range cases {
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		rf := gofastcore.AddRenderFlags(fs)
		err := fs.Parse(c.args)
		var ro gofastcore.RenderOptions
		rf.Apply(&ro)
		if (err != nil) != c.err {
			t.Errorf("%v: err %v", c.args, err)
			continue
		}
		if err == nil && ro.ExcludeDisplay != c.want {
			t.Errorf("%v: got %v, want %v", c.args, ro.ExcludeDisplay, c.want)
		}
	}
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"-exclude-display=unknown", "x.rtf"}, &out, &errOut); code != 2 {
		t.Errorf("=unknown: exit %d", code)
	}
	if !strings.Contains(errOut.String(), "the reasons are hidden, no_ink\n") {
		t.Errorf("=unknown: stderr %q does not list the reasons", errOut.String())
	}
}

// The help of a flag the go-fast commands share is the same sentence in
// each of them, but for what is the format's own. These are the
// sentences of the flags this command shares; a change here is a change
// to make in the other commands. -max-decoded-bytes is this format's own
// in what it counts: an RTF file is not compressed, and the bytes the
// limit bounds are those of pictures, objects and encapsulated HTML.
func TestSharedFlagHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"-h"}, &out, &errOut); code != 0 {
		t.Fatalf("status %d: %s", code, errOut.String())
	}
	help := strings.Join(strings.Fields(errOut.String()), " ")
	for _, want := range []string{
		"-format string what to print: json, markdown, html or text (default \"json\")",
		"-o string write to this file instead of standard output",
		"-images string pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too, in JSON), files (saved to files, which Markdown, HTML and JSON link to) or none (no block for a picture; its alternative text is kept as a note) (default \"meta\")",
		"-images-dir string the folder pictures are saved to, which stands for -images files; without it, one beside the output: report.images for -o report.md. A picture has one file, named after its content, and no file there is ever replaced",
		"-spans report bold, italic and the like, and links, as spans (in Markdown and HTML, which write them, on unless -spans=false is given)",
		"-emphasis in Markdown and HTML, write what is bold, italic, struck out, code, superscript or subscript as such, and in Markdown escape the characters of the text that would be read as markup within a line; -emphasis=false leaves both out and keeps the links (default true)",
		"-max-decoded-bytes int bytes of picture and object data kept, and of encapsulated HTML, from a file and the files embedded in it (0: the default, 1 GiB; -1: no limit)",
		"-max-text-bytes int bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB and 8 times the size of the file; -1: no limit)",
		"-timeout duration the longest one file may take, with the files embedded in it; one that takes longer fails, and the next is read (0: no limit) (default 30s)",
		"-quiet say nothing about files that were read; failures are still reported",
		"-version print the version and exit",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("the help has no %q", want)
		}
	}
}

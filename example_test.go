// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastrtf_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/go-fast-docs/go-fast-rtf"
)

// A document held in memory, written as Markdown.
func ExampleExtract() {
	const file = `{\rtf1\ansi{\stylesheet{\s1\outlinelevel0 heading 1;}}` +
		`{\pard\s1\outlinelevel0 Report\par}` +
		`{\pard Sales rose by 12 %.\par}}`
	doc, err := gofastrtf.Extract(context.Background(), strings.NewReader(file), int64(len(file)), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(doc.Markdown())
	// Output:
	// # Report
	//
	// Sales rose by 12 %.
}

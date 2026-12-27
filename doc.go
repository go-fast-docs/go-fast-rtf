// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package gofastrtf extracts RTF documents into the shared document model
// of the go-fast libraries (github.com/go-fast-docs/go-fast-core).
//
// A document has one part, the body (part 1), and after it, when the file
// stores data it never shows (document variables, custom properties, text
// after the document's closing brace, as after_end), a stored part. The
// name of the program that wrote it is Metadata.Application. Stored data carries no display
// reason.
//
//	doc, err := gofastrtf.Extract(ctx, f, size, nil)
//	if err != nil {
//		return err
//	}
//	fmt.Println(doc.Markdown())
//
// Paragraph styles whose names declare a kind (core's KindOfStyle: Title,
// Subtitle, Quote, code styles such as Plain Text) give headings, quotes
// and code, as for .docx and .doc. Headings come from \outlinelevel and
// from styles named "heading N" or with an outline level; list items from
// \listtext and \pntext, whose text is the marker, and \ls; tables from \trowd, \cell and \row, with merges; footnotes
// and endnotes are footnote blocks after their paragraph; comments, tracked
// deletions and field instructions are note blocks; Word's horizontal line
// (the shape property fHorizRule) is a thematic_break with Origin native.
//
// Everything the file contains is extracted. RTF's display declarations,
// hidden text (\v, on the run or through a style), a shape's fHidden and
// a header or footer the document's settings switch off, are reported as
// gofastcore.DisplayHidden; nothing else about visibility is judged.
// Headers come before the body's blocks and footers after them, each text
// once.
//
// A document that declares \fromhtml1 (HTML mail as Outlook stores it,
// [MS-OXRTFEX]) has its HTML de-encapsulated and handed to Options.Child
// as HTMLName (body.html), with the MIME type text/html and, as its
// charset, the WHATWG label of the document's code page (\ansicpg, or
// 1252 when none is named) when that code page has one. It is the first
// of the document's children. When the child comes back with blocks, the
// body gives none; otherwise the RTF is read as usual. This library does
// not read HTML itself.
//
// This library raises only the warning codes shared by all go-fast
// libraries (gofastcore); besides the ones about parts, limits and
// embedded documents, these:
//
//	text.control_characters_removed  control characters with no meaning as
//	                          text were removed; the message gives the count
//	text.c1_read_as_windows_1252  code points from U+0080 to U+009F were
//	                          read as the windows-1252 characters of their
//	                          values, or replaced by U+FFFD where
//	                          windows-1252 has none; the message gives
//	                          both counts
//	text.numbering_format_unknown  label numbers of list items or of
//	                          notes were written in decimal, as their
//	                          numbering format is not known; the message
//	                          gives the count for each format
//	input.unread_content      content this version does not read (an
//	                          equation; the macros of a form field outside
//	                          a field, which no note names); the message
//	                          names it
//	input.active_content      a DDE or DDEAUTO field, an ActiveX control,
//	                          or a macro a form field runs on entry or
//	                          exit (named on the field's note)
//	input.external_reference  a linked object, an INCLUDEPICTURE,
//	                          INCLUDETEXT, INCLUDE, LINK or IMPORT field, a
//	                          remote template
//	input.repaired            the file ends before its groups are closed
//	                          (read as far as it goes), or a date is not a
//	                          date that can be read (kept as written)
//	text.tracked_changes      the document has tracked changes
//	text.encoding_detected    characters that are not escaped are all
//	                          UTF-8 and were read as UTF-8, whatever code
//	                          page the document names
//	text.unmapped_glyphs      bytes in a code page that is not decoded, or
//	                          with no character in their code page
//	input.trailing_data       data follows the document's closing brace; its
//	                          text is in the stored part as after_end
//	input.stream_damaged      an embedded object's compound file could not be
//	                          read to its end; what was read is handed on
//	image.unsupported_encoding
//	structure.heading_level_clamped
package gofastrtf

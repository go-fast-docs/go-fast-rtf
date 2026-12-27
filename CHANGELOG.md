# Changelog

## v0.18.0 (2026-12-27)

- **The licence is the Apache License 2.0**, where it was MIT. Commercial use, changes and forks are free as before, and nothing you build with it has to be opened. New are a grant of patent rights, credits in `NOTICE` that stay with every copy, a note in files that somebody changed, and the plain statement that the licence gives no right to the go-fast name and logo ([TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md)). Releases up to v0.17.0 stay under MIT.
- **On go-fast-core v0.19.0** (was v0.18.0), under the same licence. The code is the same.

## v0.17.0 (2026-12-27)

- **A paragraph in the style Caption, or in one based on it, is a `caption`**, where it was a `paragraph`. The text, and the Markdown written of it, are the same; in HTML it is `<p class="caption">`. In a list, a table cell, a header or a note it is what it was. The four word-processing libraries change together, by the one table of style names in go-fast-core (`KindOfStyle`).
  - New cases in `TestStyleKinds`, and `TestCaptionElsewhere` for headers and notes; they failed before the change.
- **Text that a tracked change removed is struck out in Markdown** (`~~March~~`), where it stood as an ordinary paragraph; HTML had it in `<del>` already.
- **`-exclude-notes[=kinds]`** (`RenderOptions.ExcludeNotes`, `ExcludeNoteKinds`) leaves notes out of Markdown, HTML and text: comments, deleted text, speaker's notes, or only the kinds named, as in `-exclude-notes=comment,deletion`.
- **On go-fast-core v0.18.0** (was v0.16.0).

## v0.16.3 (2026-12-27)

- **The comparison with other tools is the one of the series.** The older one of this repository (`bench/`) is removed; the README links to the figures measured with gofast v0.16.0.
- **`SECURITY.md`** says what the library promises about files from strangers, what it leaves to the caller, and how to report a problem.
- **The package documentation has an example that runs** (`ExampleExtract`).
- **Comments and names say what is so now.** Comments that named phases of the work, tests that no longer exist or people are corrected, and parameters, results and functions nothing used are gone.
- **The code is written as Go 1.26 has it.** `go fix` was run over it (`min` and `max`, ranges over numbers and the like). Nothing it gives changes.
- **The workflow that fuzzes is named Weekly.** It was still named Nightly, and has run once a week since 2026-12-24.
- **The words and characters of fields come from go-fast-core** (`fieldcode`), and the command's `-timeout` too. What the library gives is the same.
- **On go-fast-core v0.16.0** (was v0.15.3), which counts a reference to white space outside the root element of an XML file (`&#32;`) as text outside it.
- **The README is short, and what it said in detail is in `docs`**, in a file for each subject: the command, the library, how each kind of file maps, the warnings, the limits, speed. The detailed text is what it was, but for its references to other sections, which are links now.

## v0.16.2 (2026-12-26)

- Built on go-fast-core v0.15.3 (from v0.15.0): a compound file whose container of short streams ends inside its last 64-byte sector is read; an embedded object of this kind was not (go-fast-core #194). The text of blocks is built faster. The output for the 1,000 files of the series' comparison is the same.

## v0.16.1 (2026-12-23)

- **A group that begins several destinations keeps the text of each.** In
  `{\shp\shpinst\shptxt text}`, with no group of its own for the text box,
  the second destination took the place of the first at the group's end: the
  text was lost, without a warning. Each is now read as if it stood in a
  group of its own in the one before it, and counts as one against
  `MaxGroupDepth`.
  - New `TestDestinationsOfOneGroup` and `TestDestinationsOfOneGroupBounded`;
    they failed before the change.
- **A picture in a footnote or a comment that stands in a text box follows
  the note.** It was taken for the shape's own picture and stood before the
  text of the box.
  - New `TestPictureInNoteInTextBox`; it failed before the change.
- **What was read of a footnote, a comment or a text box that is open where
  `MaxTextBytes` stops the reading is given**, as far as the limit goes. It
  was left out whole. `limit.exceeded` says, as before, that the document is
  cut.
  - New `TestOpenAtTextLimit`; it failed before the change.
- **Notes in one another cost no more than their blocks.** Each note copied
  the tables, pictures and notes of the notes in it: 200 tables in 100 notes
  in one another took 46 MB, and take as much as in 10 notes now.
  - New `TestNestedNotesCost`; it failed before the change.

## v0.16.0 (2026-12-23)

- **Text that is not escaped is read as UTF-8 where all of it in the file is UTF-8**, whatever code page the file names, with the warning `text.encoding_detected`. It was read in the code page: `it’s` was `itâ€™s`, and `Graubünden` `GraubÃ¼nden`.
  - `\'hh` escapes stay in their code page, and so does text in a double-byte one. If one byte that is not escaped is not UTF-8, nothing changes.
  - The file is read a second time to decide this, only where it has such a byte, and up to the first that is not UTF-8.
  - New `TestRawUTF8`, `TestRawUTF8Elsewhere` and `TestRawUTF8Reads`.

## v0.15.1 (2026-12-23)

- **On go-fast-core v0.15.0.** What the library reads and writes is
  unchanged. `Options.Rounded`, new in core, is passed on to embedded
  documents: spreadsheets now have every digit their files store, and the
  option gives the numbers as the cells show them.

## v0.15.0 (2026-12-22)

- **The command writes HTML**: `-format html`, a page for one document and one page of all for several. It has what the Markdown has,
  and merged cells, underlining, the numbers of a list and the places that links lead to (go-fast-core's README, HTML).
  `-fragment` writes an `<article>` in place of a page, and with `-images files` or `data` drawings of Windows (WMF, EMF) are SVG.
- go-fast-core is v0.14.0. Its room for making pictures as the document shows them is 16 times `MaxDecodedBytes`, from 8.

## v0.14.0 (2026-12-20)

- **Pins go-fast-core v0.12.1 (from v0.10.0)**: `gofastrtf` takes its shared flags for formatting and pictures (README; go-fast-core's README, Inline Markdown, Images and Commands).
  - **Markdown has the formatting and the links of the document: `-spans` is on for it, and `-emphasis` with it.** `-emphasis=false` leaves out bold, italic and the like and keeps the links; `-spans=false` leaves out the links of text too, and gives the text as it was but for pictures and the end of a heading like `Code #`, now `Code \#`. No option brings back two things: the line of a picture with no address was `![](its ID)`, a link that led nowhere, and is `<!-- image -->` with the alternative text on the next line, as a link where the picture stands in one; and a link to a script (`javascript:`, `vbscript:`, `data:`), which `-spans` wrote, is its text alone. The Markdown a Go program gets has the formatting when it sets `Options.Spans`, and the escapes in any case; `RenderOptions.NoEmphasis` leaves both out.
  - The Markdown of the 1,320 development files grows by 1.1%. In JSON only pictures change, as the next entries say.
  - **`-images files` and `-images-dir` save pictures to files, which Markdown and JSON link to.** A picture has one file, named after its bytes; nothing in the folder is ever replaced or removed; a document whose picture cannot be saved fails and is not written.
  - New `TestPicturesAndFormatting` in the command.
- **The text drawn in WMF and EMF pictures is read.** It was left out without a word. It is a `note` of type `picture_text` after the picture, with the picture's place, for every value of `Options.Images`: the labels of a diagram, or the cells of an embedded worksheet. Equal pictures, of which RTF holds a copy at every place, have it once. Of 1,320 development files, 7 have 115 such notes.
  - A drawing whose records are of EMF+ alone, that is damaged, or whose text cannot be turned into characters is counted in `input.unread_content`.
  - These pictures are now decoded whole with `ImagesMeta` and `ImagesNone` too, and count against `Limits.MaxDecodedBytes`. Where it is reached, the message of `limit.exceeded` says that the text drawn in pictures is not read.
- **A WMF or EMF picture that paints one bitmap and nothing else is given as that bitmap**, a PNG, with `-bitmap` in its `Image.ID`. It was given as the WMF or EMF file.
- **The `MIME` of a WMF or EMF picture follows its bytes** where the file names the other of the two.
- **Where `Options.ReadsChild` says that an embedded file is read, the text drawn in its picture is left out**, as the file itself has it. The label of an icon is given all the same: the file does not have it. `Attrs["child"]` names the file as before.
  - The command sets `Options.ChildReads` for the files that begin as RTF does. With `-children=false` in Markdown and text, which leaves the embedded files out, the text is given. None of the development files has a drawn text for such a file.
  - New `TestPreviewText` and `TestReads` of the command.
  - New `TestDrawings`, `TestDrawingNotRead`, `TestObjectPictures`, `TestDrawingLimits`, `TestDrawingOfHTML`.
- **`Image.Crop` says what the document cuts off a picture**, at each side, as parts of the picture stored, and the size of that picture, with `ImagesMeta` too; it is absent for a picture that is not cropped. The picture itself is given whole, as before, with its ID and size: a program sees all that the file holds and can cut the part shown itself.
  - Read are `\piccropl`, `\piccropr`, `\piccropt` and `\piccropb`, as parts of `\picwgoal` and `\pichgoal`. Of 1320 development files, 6 crop a picture.
  - A border that a document adds (a side below zero) is not added, and a crop of less than half a pixel is none.
  - The schema version is 0.5 (go-fast-core): an image has a new field `crop`; `id`, `width`, `height` and `data` are those of the picture as the file stores it, as before.
  - New `TestPictureCropped`; it failed before the change.
- **A JPEG of printing inks (CMYK) is given as an RGB JPEG**: the data was the file's own bytes, of which few programs show the colours and some show them inverted.
  - `Image.ID` and the size are the same as before. The colours are made as go-fast-pdf makes them (`picture.Inks`), not by the profile in the file. One that cannot be decoded, or that a limit leaves no room for, is given as it is stored, with the new warning `image.as_stored`.
  - Of the development files, 1 of 1320 has one.
  - New `TestPictureInks`; it failed before the change.
- **Pictures that are made are made several at a time**, on the workers of `Options.Workers` (go-fast-core, `picture.NewDelivery`), with up to 256 MiB for all that are made at once: a JPEG of printing inks, made RGB, and the bitmap of a drawing. The document and its warnings are the same with any number of workers.
  - New `TestPictureAnyWorkers`, `TestPictureInLastPart`, `TestPictureAsShownCancelled` and `TestPictureNames`.

## v0.13.0 (2026-12-16)

- **Pins go-fast-core v0.8.0 (from v0.7.1): Markdown keeps every list item an item and a footnote a paragraph; the JSON is unchanged.** v0.8.0 changes what `Markdown()` and `Text()` write: a list item whose marker Markdown does not read as one begins a bullet item with it (`- 一、 test` where it was `一、 test`, run on into the item before), and a nested item is written under the nearest item above it (go-fast-core's CORE-R8); a footnote is a paragraph that begins `\[^1]: `, not a footnote definition, which renderers drop when nothing refers to it (CORE-R3); a line that begins `<TABLE/>` or the like is escaped, `\<TABLE/>`, so that it is not read as HTML (CORE-R2); and a table whose cells hold no text is left out of Markdown and text. For a caller that gives no `Options.Child`, the `child.not_extracted` of an embedded object is now a warning, not info (CORE-R16), and the count the command writes on standard error (`Document.Remarks`) now takes in the warnings of embedded documents (CORE-R15). v0.7.2, which this pin passes over, adds `numfmt.Format.TextKept` and `blocktext`'s `KeepStated` and `KeepEnds`, none of which this library uses. No test of this library expected the old output.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing), the command against the main branch, by hash, in JSON (default, and with `-spans -images data`), Markdown (default, and with `-stored -furniture -loc-markers`) and text: JSON unchanged in every file, messages and exit statuses too. Markdown changed in 4 development files: 3 by their list items (CORE-R8: `tika-testRTFListMicrosoftWord.rtf`, `lo-tdf136445-1-min.rtf`, `lo-cp950listleveltext1.rtf`) and 1 by its footnote (CORE-R3: `tika-testRTFVarious.rtf`); with `-stored -furniture -loc-markers` in a fifth, by a stored line that begins `<TABLE/>` (CORE-R2: `tika-testRTFTIKA_1713.rtf`). Text unchanged in the development files. 1 held-out file changed, in Markdown and in text, as go-fast-core's measure of the tables with no text has it for this library (0 development files, 1 held out). The 3 RTF bodies of messages `TestEncapsulatedFiles` reads: unchanged.
- **The labels of a list made of a language's words are written in the language the file states for the number** (`\levelnfc` 5, 6 and 7: ordinal, number in words, ordinal in words), with go-fast-core v0.8.0's `numbering.Lists.Language`. They were written in English whatever the language: `1st`, `One`, `First` in a French document. They are now `1er`, `Un`, `Premier` where the number's language is French, and in English for any other language and for none, as before (go-fast-core writes these two). The language is the first stated of: the `\lang` (or `\langnp`) among the character properties of the level (`\listlevel`, also of a level a list override gives); the one in effect where the paragraph ends, which is the text's own or that of its paragraph or character style (`\sN`, `\csN`, through `\sbasedon`) until the text states another; `\deflang`, which is what `\plain` sets. `\lang1024`, which Word writes with `\noproof`, states no language and leaves it as it was. RTF states a language as a Windows language identifier, not a tag: it is given to go-fast-core as the tag the table used for `Metadata.Language` has for it, and a French identifier the table does not have (Belgium's 2060 and the others) as `fr`. Nothing is guessed from the text; a label the file writes (`\listtext`) is kept as written; `Metadata.Language` is unchanged. `\lang` and `\langnp` were not read.
  - New `TestListLabelLanguage` (French by `\deflang`, by the text, by a style, by the level; Canadian and Belgian French; German and English, no language, `\plain`, `\lang1024`), `TestListLabelLanguageOfOverride`, `TestListLabelLanguageElsewhere` (a table cell, the end of the text, `\listtext`) and `TestListLanguageTag` (the tag given to go-fast-core). The French cases failed before; the cases in another language and with no language give the English labels they gave, which is what go-fast-core writes for them.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing), against the pin alone, by hash, in the same forms and with `-images none` in JSON and Markdown: nothing changed, in output, messages or exit statuses, nor in the 3 RTF bodies of messages `TestEncapsulatedFiles` reads: no file of them is given a label in another language than before.
- **With `ImagesNone`, a picture's alternative text is kept as a note where the picture stood** (go-fast-core v0.8.0's rule for every library; README, "The model", `note` types, and `ImagesNone`). `ImagesNone` gave no block for a picture, and its alternative text, text its author wrote, was lost. It now gives a `note` with `type` `attribute` and `attribute` `wzDescription`, the name RTF gives the text (the shape property, of the picture's `\picprop` or of its shape), with the text, the location the `image` block has with images on (the `{\pict ...}` group) and the display reason that block carries, `hidden` where its shape declares it (`fHidden`), the only reason an image block of this library carries; nothing else of the image is on the note; before the text of the shape's text box and the WordArt text, as the image block is. A picture with no alternative text, or only white space, gives no note. With images on nothing changes.
  - New `TestAltTextWithImagesNone`, `TestAltTextNoteOrder` and `TestAltTextNoteCut`, which failed before. `TestPictures` and `TestShapePictureFirst` expected no block with `ImagesNone` for a picture with a description and now expect its note.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing), against the two changes above, by hash: with `-images none`, 1 development file changed in JSON and in Markdown (`tika-testRTFRegularImages.rtf`: 2 notes, the descriptions of its 2 pictures, where it gave nothing) and no held-out file; of the 3 RTF bodies of messages `TestEncapsulatedFiles` reads, 1 (`poi-bug66335.1.rtf`: 3 notes, for the 3 of its 13 pictures that have a description); without `-images none`, nothing changed; messages and exit statuses unchanged. In each of the 97 files the notes given with `-images none` are, text and location, those of the image blocks with alternative text given without it.
- **Pins go-fast-core v0.8.1 (from v0.8.0): nothing this library writes changes.** v0.8.1 changes documentation (the rules for an `attribute` note and for `part.image_only`), makes `xmlscan` faster, which this library does not use, and adds the package `langid`, which the next entry takes up.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing), the command against the main branch, by hash, in JSON and in Markdown: no output changed, no message, no exit status (188 outputs, none empty, every file read).
- **A language is named by go-fast-core's `langid`, from the table of [MS-LCID], where this library had a table of its own of 48 identifiers** (`Metadata.Language`, and the language given to go-fast-core's `numbering` for the labels of a list). The table (`languages`) and what read it for a list (`langTag`, `langFrench`) are removed; both places call `langid.Tag`, as go-fast-msbin does, so that the two libraries name the same language for the same identifier. The 48 identifiers the table had give the tags they gave. 1024 (0x0400), which Word writes for text that is not proofed, states no language as before: as `\deflang` it gives no `Language`, and as `\lang` it leaves the language as it was. An identifier `langid` names no tag gives none; nothing is made up for it.
  - **`Metadata.Language` is given for every identifier `langid` names**, not for the 48 alone: a `\deflang` of 2060 gives `fr-BE` and of 5132 `fr-LU`, where there was no `Language`; so for the other identifiers of the 454 the table of [MS-LCID] names, and an identifier it does not name gives the language of its primary language where the table has one language under it (`fr` for 0x400C).
  - **The tag given for a list's labels** changes for two kinds of identifier: a French one the old table lacked was `fr` and is the tag `langid` has (2060: `fr` before, `fr-BE` now), and one that was not French and not in the table had no tag and has one where `langid` names it (0x7C04: none before, `zh-Hant` now). The labels written are the same: go-fast-core writes them in French for any tag of French and in English for every other and for none. A value over 20 bits whose low ten bits are those of French, which is not a language identifier, was `fr` and now states no language (its labels are in English); one with a sort order (0x0001040C) was `fr` and is `fr-FR`.
  - Tests whose expected tag changed, in `TestListLanguageTag`: 2060, `fr` before, `fr-BE` now; 0x7C04 (31748), no tag before, `zh-Hant` now. Two cases added to it: 0x400C is `fr`, 0x3C14 has no tag. New `TestMetadataLanguage`; its cases of 2060 and 5132 failed before. `TestListLabelLanguage` and the other tests of the labels are unchanged and pass.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing), the command against the pin alone, by hash, in JSON and in Markdown: no output changed, no message, no exit status. The development files state as `\deflang` 1033 (23 files), 1031 (3), 1045 (2), 1036 (2), 1038 (1) and 0 (1), all of which read as before, and 38 state none.
  - `BenchmarkExtract`, once on each side (3,000 runs of each file, GOMAXPROCS=1; time, the harness giving no count of instructions), main and now: `tika-testRTFVarious.rtf` 204.5 and 197.4 µs, `tika-testRTFTIKA_2899.rtf` 555.7 and 558.1 µs, `tika-testRTFListMicrosoftWord.rtf` 131.4 and 130.8 µs; bytes and allocations for each the same (72,918 B and 769; 199,307 B and 1,236; 43,170 B and 515). The command grows by 9,825 bytes (6,802,021 to 6,811,846, linux/amd64, not stripped). `FuzzExtract`, 10 minutes with `-fuzzminimizetime 0s`, 4 workers: 21,000,916 inputs, no failure.
- **The warning of the limit on nested groups names its field**: "groups nested deeper than 1024 levels (Extractor.MaxGroupDepth) were not read". The line on standard error for such a file can then name the option that raises it, `-max-group-depth`. The text of that `limit.exceeded` changes; its code and the document do not.
- **Shapes nested in text boxes cost no more than their blocks, however deep the text boxes.** A shape in another shape's text box (`{\shp{\shptxt {\shp{\shptxt ...`) gave its blocks to that text box, which gave them on, with its own, to the shape it is of, and so at every level: the blocks were copied once for each text box around them, and a file of a few kilobytes with shapes in some hundreds of nested text boxes allocated memory, and took time, in proportion to the depth times the blocks (the memory was let go as the reading went on, not held). A shape that ends in a text box is now kept by the shape the text box is of, as a shape of a group is kept by its group, and the outermost shape gives all the blocks once: the work is in proportion to the blocks and the shapes, for text boxes, for groups and for the two mixed. The output is the same, in the order of the blocks (those of a shape after the paragraph of the text box it stands in, or after its table), in `hidden` on those of a shape that declares it (`fHidden`), and in where the text is cut at `Limits.MaxTextBytes`: over the 1,250 benchmark files and the 70 development files, every file is byte for byte the same. Measured, the bytes allocated to read 200 shapes with a one-paragraph text box each: in 100 nested text boxes 0.96 MB where it was 29.8 MB, in 10 text boxes 0.75 MB where it was 3.44 MB; in 50 groups each in a text box of the one before 0.92 MB where it was 15.2 MB.
  - New `TestNestedTextBoxesCost` (the bytes allocated at 10 and at 100 levels, of text boxes and of groups and text boxes mixed; it failed before the change) and `TestNestedTextBoxesOrder` (the order and `hidden` of text boxes four deep, with a group and a table cell in them, which passed before: the change keeps it).
- **A picture where the file declares the text hidden carries `hidden`, as text there does.** A picture in hidden text (`\v` on the run, or set by a paragraph or character style, through `\sbasedon`) gave an `image` block with no reason, where a word at the same place is a hidden span or block; so did, with `ImagesNone`, the note of its alternative text. A picture stands in the text as a character does: its blocks now carry what text there carries, read by the same function (`displayOf`) from the character properties in effect where `\pict` stands, so that the two cannot differ; a shape's picture (`pib`) from those where its shape stands in the text. It is on the whole block, and on every block the picture gives: the `image` block, with `ImagesNone` the note of its alternative text, the WordArt text it draws (`gtextUNICODE` in its `\picprop`) and the break of a horizontal line (`fHorizRule`). `\v0` after a style and `\plain` end it for a picture as for text. Unchanged: a picture in a header or footer that is switched off and a hidden shape's picture carried `hidden` already; a picture in text a tracked change removed (`\deleted`) has no reason, as that text, a `deletion` note, has none. Only what the file declares with `\v`; nothing is inferred.
  - New `TestPictureDisplayAsText`: 15 places (hidden by a group, on the run, on the paragraph, by a paragraph style, a style based on one, a character style; in a table cell, a footnote, a header; shown again by `\v0` and by `\plain`; deleted; shown), each read with a word at the place, which says what text carries there, then with a picture and with a shape's picture, with images on and with `ImagesNone`: the picture's block carries what the word carries. The 9 hidden places failed before, for both pictures and both settings. New `TestPictureDisplayOtherBlocks` (WordArt text, horizontal line), whose hidden cases failed before.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing) and the 3 RTF bodies of messages `TestEncapsulatedFiles` reads, the command against the main branch, by hash, in JSON (default, with `-spans -images data`, with `-images none`), Markdown (default, with `-stored -furniture -loc-markers`, with `-images none`) and text: nothing changed, in output, messages or exit statuses. No picture of these files stands in hidden text: of their image blocks (21 development, 3 held out, 13 in the 3 bodies) and alternative-text notes (2, 0, 3) none carries a reason, before or after.
- **A control character in a level's `\leveltext` left out of a list label is counted.** The label the library writes for a list item with no `\listtext` could not hold a control character (it was left out, as from any marker, so the document was valid), but nothing said so, where one left out of a `\listtext` or of the text is counted. It is now counted in `text.control_characters_removed`, for each label it is left out of.
  - New `TestListLabelControlCharacters`; its three cases with a control character in `\leveltext` failed before (no warning). `FuzzExtract` has a seed with one, and with pictures in hidden text.
  - Over the same 97 files, by hash, in the seven forms: nothing changed (included in the measure above).
- **A failed read reports its cause and `ErrMalformed`.** When the input cannot be read (a disk or a connection that fails), `errors.Is` and `errors.As` find the reader's own error in the error `Extract` returns, beside `gofastcore.ErrMalformed`; it was in the message only. The message is the same. When the read fails because the context is done, the error is the context's alone, where it was `ErrMalformed` if the first read failed. It is so in every library of the series.
  - `TestReadError` checks both errors, a file and the context; it failed before the change.
- **Pins go-fast-core v0.9.2 (from v0.9.1)**, which holds the collector at its default settings while a limit test measures. Nothing the library uses changed.
- **Pins go-fast-core v0.10.0 (from v0.9.2)**, which brings the default limit on text that grows with the size of the file, `Document.WriteJSON`, and the command's options in the line on standard error. What each changes here is said in an entry of its own.
- **Pins go-fast-core v0.9.1 (from v0.8.1).** v0.9.0 reads a code point from U+0080 to U+009F as the windows-1252 character of its value (`text.c1_read_as_windows_1252`), flags a label number written in decimal for a numbering format not known (`text.numbering_format_unknown`), bounds a name on the bytes written, adds `PathEscape` for a name with a control character, the stored kind `outside_parts`, and reads more cut zip archives. v0.9.1 gives a row of a table and a cell's detail a cost of their own against `Limits.MaxTextBytes` (`RowCost`, `DetailCost`), names Word's codes of number formats once for every library (`numbering.FormatOfCode`), and no longer takes a U+0085 at the end of a text for white space. The entries below take these up. The others do not reach this library: no block has a `Loc.Path` (a location is an offset in the one file) and nothing tests `PathOK`; no text outside the parts of a multipart body is read; no zip archive is read (an embedded document is handed on as its bytes).
- **A code point from U+0080 to U+009F is read as the windows-1252 character it stands for, and is no longer removed** (go-fast-core's rule for the series; README, Text and Warnings). This library removed every such code point itself, before go-fast-core saw the text, and counted it in `text.control_characters_removed`. The 27 that windows-1252 defines are now read as that character (U+0092 the right single quotation mark, U+0085 the ellipsis, which is not white space and not a line end), the five it leaves undefined (U+0081, U+008D, U+008F, U+0090, U+009D) are written as U+FFFD so that the place shows, and none is removed; go-fast-core's `blocktext` and `clean` do it, as in every library, and the library's own `cleanText` is `clean.StringCounts`. The C0 controls and U+007F are removed and counted as before.
  - **Which input changes.** `\uN` with N from 128 to 159: `\u146?`, which LibreOffice 6.2 writes for an apostrophe, was removed ("the undersigneds true and lawful") and is `’`. And a byte `\'80` to `\'9f`, or the byte itself, that the code page of its text gives no character, which the decoder (the WHATWG Encoding Standard's) gives as the code point of the same value: in windows-1252 (and 28591) the five bytes 81, 8D, 8F, 90 and 9D, now U+FFFD where they were removed; in 874, 1250, 1251 (98 alone), 1253, 1254 (and 28599), 1255, 1257 and 1258 the bytes each leaves undefined, and 80 alone in 932, now the windows-1252 character of the byte, or U+FFFD for the five; in ISO 8859-2 to 8859-8, 8859-10 and 8859-13 to 8859-15 all 32 bytes. **What does not change:** a byte its code page gives a character. `\'80` to `\'9f` in windows-1252 text, but the five, were the euro sign, the quotation marks and the dashes and still are, and are not counted; 437, 850, 866, 1256, Mac Roman and the double-byte code pages but 932's lone 80 give no such code point; text in a symbol font is the font's characters.
  - **New warning `text.c1_read_as_windows_1252`** (severity `warning`), one on the body, with both counts, worded by go-fast-core's `C1ReadAsWindows1252Message`; `text.control_characters_removed` is worded by `ControlCharactersRemovedMessage` (the same words as before) and no longer counts these code points. The same in every text the library gives: paragraphs, table cells, headers, footnotes, comments and their authors, tracked deletions, labels the file writes (`\listtext`) and labels written from a level's `\leveltext` (counted for each label), bookmark names, alternative text, link addresses, the metadata, document variables, custom properties, field instructions and the text after the end. Only text that is given is counted: a style's name, read and given nowhere, was counted among the control characters removed and says nothing now.
  - **Bounds are on the bytes written.** A stored string is kept up to a bound of bytes (a bookmark's name 256, a field's instruction, a tracked deletion 1 MiB), and the character written for such a code point can be a byte longer than the code point: it is written, by `clean.AppendCounts`, where the string is read, so that the bound and the count of bytes left out are those of the text as given. 200 times U+0080 in a bookmark's name are 85 euro signs (255 bytes) and "345 bytes left out".
  - **A side effect of cleaning stored strings by `clean`:** U+2028 and U+2029 in a stored string (the note of a tracked deletion, a name) are line feeds, as they are in the text of a block, where they stayed as they were (in the metadata they are spaces, as before). No file's output below changes by it.
  - **Measured** with the command against the main branch over the RTF files of the shared corpus and the learning set (70 development files, 1,250 learning files, 24 held out; 0 missing), in JSON, JSON with spans, Markdown, Markdown with stored data, headers and locations, and text, by hash, exit status and message: no development and no held-out file changes; of the learning files 10 change by this entry, 5 of them in Markdown and text too (the others in the metadata or in a warning only). 46 code points: 22 in 2 files read as characters (U+0092 14 times, U+0093 and U+0094 4 times each, all `\uN` written by LibreOffice), 24 in 7 files replaced by U+FFFD (5 written `\u129?`, the others bytes windows-1252 leaves undefined in text that was written in another code page: "S\x81dlohn", a u with diaeresis in code page 437, was "Sdlohn" and is "S�dlohn"), and one file loses a count of 4 control characters removed that were in the names of two styles. In one of the files a paragraph begins with such a character and a tab, which was leading white space and is kept (5 paragraphs). No character of the old output is missing from the new.
  - New `TestC1ReadAsWindows1252` (each of the 32, inside the text and at its ends), `TestC1EveryPlace` (20 places and the text after the end, the counts), `TestC1FromCodePages` (the bytes of 31 code pages that give such a code point, each read as stated, and every other byte 80 to 9F not counted), `TestC1WithinBounds`; they failed before the change. New `TestC1CountedWhereGiven`. `TestListLabelControlCharacters`: its case of U+0085 in a level's `\leveltext` now has the ellipsis in the label ("1….") and counts it in the new warning, where it was left out and counted as removed; a new case has it at the end of the label, where go-fast-core v0.9.0 trimmed it as white space and v0.9.1 keeps it ("1…"). No trim of this library's own is on text that can hold U+0085: every string is written through `appendRune`, which reads it as the ellipsis, or is cleaned first.
- **The text budget counts text as it is written: nothing changes.** go-fast-core v0.9.0 asks each library to charge `Limits.MaxTextBytes` with the bytes written, not those read before cleaning, which are fewer for the code points above. Every charge here is made with a block's text as it is given (`reader.add`, `furniture`, `joinCode`, `addStored`, `hold` for the blocks and table rows held until their paragraph or table ends) or with the length of the paragraph being built, which go-fast-core's `blocktext` gives as written. `oleobject.Unpackage`, the one caller of a bounded label that reports a cut, reports go-fast-core's own.
  - New `TestTextBudgetCountsTextAsWritten`: under every budget from 1 byte to the whole document, the blocks of a document of such code points (paragraphs, cells, labels, deletion notes, stored text) cost no more than the budget, and `limit.exceeded` is raised exactly when something is left out.
  - A table of rows of one empty cell held more memory than the budget counted for it (measured then: 262,136 rows kept under a budget of 4 MiB, 121.0 MiB at the peak). That was not text counted before it was cleaned, but what a row costs: the entry on the cost of a table, below.
- **A label number written in decimal because its numbering format is not known is flagged** (`text.numbering_format_unknown`, severity `warning`, worded by go-fast-core's `numbering.UnknownFormats` as in every library; README, Lists and Warnings). A level's format (`\levelnfc`, `\levelnfcn`) was named for go-fast-core's `numbering` for 13 codes, and every other code was named `decimal`: the third item of a list numbered in Hebrew letters has the label "3.", and nothing said that the document shows a letter there. Each code is now named by go-fast-core's `numbering.FormatOfCode` (v0.9.1), the one table of every library, as [MS-OSHARED] 2.2.1.3 (MSONFC) names it, by the name of ST_NumberFormat a .docx file writes for the same format (45 is `hebrew1`, 30 `ideographTraditional`, 8 `hex`; `aiueo` and `iroha` in the spelling of ST_NumberFormat), and a code that table does not have is `nfc` and the code (`nfc60`); go-fast-msbin names the codes of a .doc file by the same function. The labels written are the same. The numbers written in decimal for a format `numbering` does not write are counted by the format's name, for the labels given only: not for an item whose label the file writes (`\listtext`), an empty item, or a title. Code 40 (msonfcChnDbNum4) is `decimal` in that table and is not flagged.
  - The control words of the formats of footnotes and endnotes (next entry), which only RTF has, are in a package of their own, `internal/nfc`, and name their formats through `FormatOfCode`.
  - In the 1,320 development and learning files, 11 codes are used: the 9 `numbering` writes, 30 (`ideographTraditional`, 594 levels in 6 files) and 35 (`taiwaneseCountingThousand`, 34 levels in 5 files). No file's output changes by this: no label the library writes has a number of those levels.
  - New `TestNumberingFormatUnknown` (a known format and a bullet say nothing; one format, two in one label, labels not given, a code with no name, a label in a table cell); it failed before the change. The codes themselves are tested in go-fast-core (`TestFormatOfCode`).
- **The number of a footnote or an endnote is written by go-fast-core's `numbering`, and every format the RTF specification has for them is read.** Only five of the 21 words were read (`\ftnnar`, `\ftnnalc`, `\ftnnauc`, `\ftnnrlc`, `\ftnnruc`, and the same for endnotes, `\aftnn...`); a document with any other kept the default, so that notes marked `*`, `†`, `‡` (`\ftnnchi`, the Chicago Manual of Style) were numbered 1, 2, 3 and nothing said so. All 21 are read, each named as the list format of the same name (`\ftnnchi` is `chicago`, `\ftnncnum` `decimalEnclosedCircle`, `\ftnndbnum` `ideographDigital`, by the names the specification gives them and [MS-OSHARED] gives the codes), and written by `numbering.FormatNumber`, as go-fast-ooxml writes a note's number, in place of the library's own `formatNumber`: the two `numbering` writes that were not read give their marks, and the 14 it does not write are in decimal and counted in `text.numbering_format_unknown`, for the notes that have text.
  - **Letters past the 26th note repeat** (`aa`, `bb`, `cc`), as Word numbers and as `numbering` writes for every library; this library wrote `aa`, `ab`, `ac`. No file's output below changes by it.
  - Not read: the format a section states for its own notes (`\sftnn...`, `\saftnn...`); the document's is used, as before. In the 1,320 files, 32 state one and none states one that differs from the document's.
  - Over the same files as above: 2 learning files change, each a footnote whose marker "1" is "*" (20 files state `\ftnnchi`; 2 of them have a footnote).
  - New `TestNoteNumberFormats` and, in `internal/nfc`, `TestNoteFormat`; `TestNoteWordsKnown` (the lexer gives all 42 words); they failed before the change.
- **A table takes its cost of `Limits.MaxTextBytes` by go-fast-core's rule: `RowCost` (48) for each row and `DetailCost` (24) for each cell that has a link, beyond `CellCost` and the text.** A row took `CellCost` (16) and its text for each cell and nothing for itself, and holds far more: under a limit of 4 MiB the reader kept 262,136 rows of one empty cell and held 139.4 MiB at the peak, past the 96 MiB that go-fast-core's `limittest` allows (16 times the limit and 32 MiB); under 16 MiB, 1,048,568 rows and 536.9 MiB of 288 allowed. The cost is taken where a row is held until its table ends (`endRow`, in the body, in a note and in a text box alike) and where the table is added (`blockCost`): the same limits now keep 65,534 and 262,142 such rows and hold 36.2 and 139.7 MiB, and rows of 64 cells that each have a link, read with `Options.Spans`, 44.4 and 175.2 MiB. A block held until its paragraph ends (a field's code, a block of a note or of a text box) is held with the addresses of its links, as it is charged when added. Only a document that reaches the limit is cut earlier: at the default limit no file of the corpus or of the learning set changes (below).
  - **The empty cells that make the rows of a table a grid are counted before the grid is made.** A table is given with every row as wide as its widest. The cells that fill the rows were counted when the table was added, after they had been made: one row of 512 cells and 20,000 rows of one cell held 247.8 MiB under a limit of 1 MiB (48 MiB allowed) before the table, which cost more than the limit, was left out whole; 4,096 cells and a million rows would have asked for 64 GiB. They are now held where a row makes them (a row wider than those before it for each of them, a narrower one for itself), so reading stops at the row the limit does not hold and the rows before it are kept: 127 rows and 2.0 MiB in that case, and with the wide row after 10,000 narrow ones, those 10,000. In the learning set under a limit of 20,000 bytes, 4 tables that were left out whole are now given up to the row that fits.
  - Known and unchanged: where reading stops inside a footnote, a comment or a text box, what that note or text box held is not given (the document is cut off before it, with `limit.exceeded`); in the body, what was held is given as far as the limit goes.
  - **Measured at a limit of 20,000 bytes** (`-max-text-bytes 20000`) against this pull request's first state, over the same 1,344 files and five outputs: 1 development file, 106 learning files and no held-out file change; 97 of the learning files were cut before and are cut earlier, 9 were whole and are cut. Each was compared block by block: what the new output lacks is at its cut (41 tables keep fewer rows, 563 rows fewer in all, and the blocks after them), and nothing kept before is missing from before the cut. 6 text outputs are longer: a paragraph that was left out whole where the limit fell in it is given as far as it was read where reading now stops at a block held before it. At the default limit, against that state: 0 of 1,344 files change, in any output.
  - New `TestTableRowsCost` (go-fast-core's `limittest.CheckRows`: 2,097,152 rows of one empty cell, of one cell of one byte and of no cell, at 4 and 16 MiB; and the memory held for the same rows in a footnote and in a text box), `TestTableDetailsCost` (`limittest.CheckDetails`, cells with links), `TestTableCostExact` (a table with a link and rows of one, two and three cells: the document is whole under a limit of what its blocks cost and cut under one byte less) and `TestTableGridCost`; each failed before the change. The files of the first two are read where they stand (an `io.ReaderAt` that holds no file), so that what is measured is the reader. `TestTextBudgetCountsTextAsWritten` counts a table by `limittest.TableCost`.
- **The help of the flags the go-fast commands share is the same sentence in each.** `-images`: "pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too) or none (no block for a picture; its alternative text is kept as a note)" (was "with its size and alternative text" and "no block; a picture's alternative text is kept as a note"). `-max-decoded-bytes`: "bytes of picture and object data kept, and of encapsulated HTML, from a file and the files embedded in it (0: the default, 1 GiB; -1: no limit)" (was without "from a file and the files embedded in it"); it differs from the other commands' "decompressed bytes read" because an RTF file is not compressed and the limit bounds those bytes. `-format`, `-o`, `-spans`, `-max-text-bytes`, `-quiet` and `-version` already had the sentence. New `TestSharedFlagHelp`.
- **The README says which strings are cleaned with no count**: the label of a file embedded as a Package and a link's address once its parts are put together (go-fast-core gives no count for a bounded name), and the control characters in the bytes after the end of the document.
- **Cost of the above.** `BenchmarkExtract` against the main branch, by time (no instruction counter on the machine, which was busy), on one thread, median of 3 runs a side: 223.9 to 229.6 µs, 647.7 to 664.7 µs and 155.3 to 153.6 µs for the three files (the state before go-fast-core v0.9.1: 224.8, 654.3 and 147.5 µs): within what the runs differ by among themselves, 3%. Allocations per file: 768 to 739, 1,236 to 1,163 and 515 to 511; bytes allocated 73,056 to 74,537, 199,763 to 200,739 and 43,410 to 44,186 (the counts each stored string and the document keep).
- **A shape in a footnote that stands in a text box gives its text.** A shape that ended while another shape was open was kept by that one as a member of a group is, whatever stood between the two. With a footnote between them (`{\shp{\shptxt B{\footnote N {\shp{\shptxt LOST\par}}}\par}}`) its blocks were the footnote's, and were handed to the footnote when the outer shape ended, after the footnote had: the text was not in the output, and nothing said so. The same held with a comment or a header between them. Where the outer shape was itself in a text box the text was given, as a paragraph of the outermost text box and before the paragraph the note stands in. A shape is now a member of the shape around it only where it stands in the same flow, as a shape of a group does; otherwise its blocks are given to the flow it stands in where it ends, which is how a shape in a footnote of the body is read, and the two read the same: the shape's paragraphs are the note's, after the paragraph of the note it stands in, and its picture follows the note. Over the 1,250 benchmark files, the 70 development files and the 24 held-out files, none has a footnote in a text box, and no output changes.
  - New `TestShapeInFootnoteInTextBox` (in a text box, in a table cell of one, hidden, with a picture, a comment, a group, a note in a text box in a note; each against the same text in the body); it failed before the change.
- **A drawing object's text box that stands in a shape's text box gives its text.** Every text box read while a shape was open was taken for that shape's own: a Word 6/95 drawing object's (`{\do ... {\dptxbxtext ...}}`) directly in a shape's `\shptxt`, or a `\shptxt` there, had its paragraphs, those of the shapes in it and its pictures kept until the shape ended and then handed to the shape's text box, which had ended: none was in the output, and nothing said so. Inside a shape that was itself in a text box they were given, before the paragraph they stand in. A text box is now its shape's own only where it stands in the shape with no other flow between them; any other is text of the flow it stands in, as a drawing object's in the body is, and its blocks follow the paragraph of that text it stands in, in the order they read; a picture in it is that text's, not the shape's. A drawing object that stands in a shape outside its text box is read as the shape's text box, as it was. Over the same files: 27 have drawing objects' text boxes (515 of them), none inside a shape's text box, and no output changes.
  - New `TestDrawingObjectInTextBox` (in a text box, in a table cell of one, with a hidden shape in it, nested twice, with pictures, a `\shptxt` of no shape, in a hidden shape, in a text box in a text box, in a footnote in a text box; the first six against the same text in the body); it failed before the change.
- **Text boxes of no shape nested in one another cost no more than their blocks, however deep.** A text box that is of no shape (a drawing object's, or a `\shptxt` outside a shape) handed each of its blocks to the flow it stands in, which handed each on where its paragraph ended, and so at every level: the blocks were copied once for each text box around them. (The change that made shapes nested in text boxes cost their blocks once left this path as it was.) Such a text box now has a keeper, which holds its blocks and what ended in it as a shape holds its text box's, waits in the flow the text box stands in where its first block used to be put, and is handed on whole; a shape that ends in such a text box waits in it too. The outermost gives the blocks once. The output is the same, in the order of the blocks, in `hidden`, and in where the text is cut at `Limits.MaxTextBytes`: over the 1,250 benchmark files, the 70 development files and the 24 held-out files every output is byte for byte the same, and so are 58,612 generated documents of shapes, groups, text boxes, drawing objects, notes and tables nested at random that have neither of the two constructs above, in five output forms each. Measured, the bytes allocated to read 200 one-paragraph drawing objects: in 100 nested drawing objects 0.90 MB where it was 16.8 MB, in 10 of them 0.58 MB where it was 2.07 MB, in one 0.56 MB where it was 0.61 MB; of these, 0.29 MB at 100 levels and 0.02 MB at 10 are the levels themselves, with no block in them.
  - New `TestNestedDrawingObjectsCost` (what the blocks cost at 10 and at 100 levels, in bytes allocated, for drawing objects, for shapes in them, for `\shptxt` of no shape, and for drawing objects and shapes' text boxes in turn; it failed before the change) and `TestNestedDrawingObjectsOrder` (drawing objects four deep with shapes, a group, pictures, a footnote, a tracked deletion and a table cell in them, which passed before: the change keeps it).
- **The entry chosen in a drop-down form field is read.** A drop-down form field (`\fftype2`) has no result text: its choice is a number in its data, and it read as nothing ("Colour: ." for "Colour: Green."), `\ffres` being used for check boxes only. The entry `\ffres` names, counted from 0 among the `\*\ffl` entries as the file lists them, else the one `\ffdefres` names, else the first, is now text where the field stands, with the formatting, the display reasons and the link of text there, as go-fast-ooxml reads a `FORMDROPDOWN` field's `w:result` and `w:default`. The `choices` note stays; a field whose result has text keeps it; an entry the list does not have, or one with no text, gives nothing. One reading is RTF's own: `\ffres25` is what Word writes for a field with no result of its own, as a check box already reads it, and names an entry only in a list that has an entry 25; otherwise the default is chosen. Over the same files: none has a drop-down form field (19 have form fields, all text fields and check boxes), and no output changes.
  - New `TestDropDownChosenEntry` (12 fields, a check box and a text field); it failed before the change.
- **Text in a group `{\*\csN ...}` in the body is read.** OpenOffice.org writes every run in a character style so (`{\*\cs15\b text}`). The reader knew `\*\cs` only in the style sheet, where it defines the style, and skipped such a group in the body as a destination it does not know, with its text and no warning. The group is now read as `\csN` is without the star: its text is the paragraph's, with the style's formatting, and `hidden` where the style declares hidden text. Over the 1,250 RTF files of the benchmark set and the 70 development files of the shared corpus: 21 benchmark files change, 20 of them gain words, 48,538 in all (the other gains its words in a running header, which the text form leaves out unless asked), and every other file is byte for byte the same.
  - New `TestStarredCharacterStyleGroup`; it failed before the change.
- **A `SYMBOL` field whose result holds no text gives its character in the text.** Word writes such a field with an empty result (`{\field{\*\fldinst SYMBOL 168 \\f "Wingdings" \\s 12}{\fldrslt\f10\fs24}}`): the character is in the instruction alone, which is a stored note, so a check box, a bullet or a sign (µ, ±) was missing from the text ("Dose: 5 g" for "Dose: 5 µg"). The character is now put where the field stands, with the formatting, the display reasons and the link of text there, and a paragraph it begins is traced from the field's group. With `\f "font"` naming Symbol, Wingdings, Wingdings 2, Wingdings 3 or Webdings it is the character the font draws for the code, by go-fast-core's `symbol` (a code the font has no character for is U+FFFD, counted in `text.unmapped_glyphs`); with `\u` the Unicode character of the code point; with `\j` the character in code page 932; with `\a`, or none of these, the character of the byte in the document's code page. The code is decimal or, after `0x`, hexadecimal. A result that has text is read as written and nothing is added; the note of the instruction stays. The README said "a `SYMBOL` field's result reads as the character shown", which was true only of a result that has text; it now says both. Over the 1,250 benchmark files and the 70 development files: 38 benchmark files change, the 38 that have `SYMBOL` fields (1,321 fields), each gaining words, and no development file.
  - New `TestSymbolFieldCharacter` (18 cases) and `TestSymbolFieldPlace`; both failed before the change.
- **Shapes nested in groups cost no more than their blocks, however deep the groups.** Each group (`\shpgrp`, or a `\shp` holding shapes) copied every block of the shapes in it, twice, where it ended, and the group stack kept the copies while the file was read: a file of a few kilobytes with shapes in some hundreds of nested groups took memory and time in proportion to the depth times the blocks, outside every limit. A group now keeps the shapes that ended in it, not copies of their blocks, and the outermost shape gives all the blocks once, in the order they had, with `hidden` on those of a group that declares it (`fHidden`); the slot of a group that ended is cleared, so that the group stack no longer keeps a shape's blocks. The output is the same: over the 1,250 benchmark files and the 70 development files, every file is byte for byte the same. Measured, the bytes allocated to read 200 shapes with a one-paragraph text box each: in 100 nested groups 0.60 MB where it was 22.4 MB, in 10 groups 0.53 MB where it was 2.74 MB.
  - New `TestNestedShapeGroupsCost` (the bytes allocated at the two depths; it failed before the change) and `TestNestedShapeGroupsOrder` (the order and `hidden` of three nested groups, which passed before: the change keeps it).
- **The embedded documents listed are bounded at 4,096.** Every `{\object}` added a child document, and no limit counted them: a file of nothing but empty objects, nine bytes each, gave as many children, whatever `Limits` said. At most 4,096 are now listed, the bound go-fast-odf, go-fast-msbin and go-fast-pdf have (the HTML a `\fromhtml1` document encapsulates is one of them); the objects past them are neither handed to `Options.Child` nor listed, and `limit.exceeded` (error) on the document says how many, worded as go-fast-msbin words it: "embedded objects past 4096 were not listed (5)". Such an object is otherwise read as before: its `\result` is content, and its picture carries no `child`. No file of the 1,250 benchmark files or the 70 development files has that many: all are byte for byte the same.
  - New `TestChildrenBound` (4,101 objects: 4,096 children and the count 5; 4,096 objects: no warning); it failed before the change.
- **A read that fails after the first byte is an error.** An error of the `io.ReaderAt` other than `io.EOF` was returned only when it came before any byte was read; anywhere after, the reader gave what it had read as the document, with `input.repaired` (info) alone, as if the file ended there. It is now returned wherever it comes, wrapped as it was at the first byte (`gofastrtf: <the error>: malformed input`, an `ErrMalformed`), by the reader of the document and by the first pass, which looks for encapsulated HTML. A file that ends early is still read as far as it goes. The message of `input.repaired` gives its number in the singular too: "the file ends inside 1 group", where it said "1 groups"; that changes the message of 1 development file, and nothing else in the 1,250 benchmark files and the 70 development files.
  - New `TestReadError` (a read failing at five offsets of a plain document and of one that encapsulates HTML; the three offsets past the first byte gave a document before), `TestUnterminatedMessage`, and `TestReadError` of `internal/htmlrtf`; all failed before the change.
- **A `code` block of several paragraphs records the location of them all.** Consecutive paragraphs of code are joined into one block, whose `Loc` stayed that of its first paragraph: the block's other lines were traced to nothing. `Loc.Length` now runs to the end of the token that ends the last paragraph joined. Over the 1,250 benchmark files and the 70 development files: 6 files change (5 benchmark, 1 development), in the `loc` of their joined code blocks only.
  - New `TestOffsetsJoinedCode`; it failed before the change.
- **A date that is not a date is kept as written and said; an all-zero date is no date.** A date of `\info` (`\creatim`, `\revtim`, `\printim`, `\buptim`) outside the calendar was dropped with nothing said, and one whose day its month does not have was made into another date (`\yr2024\mo2\dy31` gave 2 March 2024). Now a date whose numbers are all zero is no date, and nothing is said, as go-fast-msbin reads a zero date and as this library read a packed date of zero; any other that is not a date that can be read fills no field, is kept as written in `Metadata.Extra` under its control word (`Extra["revtim"]` `\yr2024\mo2\dy31`: its date words in the order of the file, each with its number as read) and is said in `input.repaired` (info), in the words go-fast-ooxml, go-fast-odf and go-fast-pdf use: "the \revtim of the document information is not a date that can be read; it is kept as written in Metadata.Extra["revtim"]". The packed dates of comments (`\atndate`) and tracked deletions (`\revdttmdel`) are read the same: zero is no date; one that is not a date (a month 13 was dropped silently, a 31 February given as `2024-02-31T10:00:00`) is kept as written, the number, in the note's `Attrs["date"]`, there being no key of `Metadata.Extra` for a note's date, and `input.repaired` (info) on the body gives the number of such notes. Over the 1,250 benchmark files and the 70 development files, every file is byte for byte the same: no date of these files is other than a date or all zero, in `\info` or packed, and an all-zero date gave nothing before and gives nothing now.
  - New `TestInfoDates` and `TestNoteDates`; both failed before the change.
- **The note of a tracked deletion records its location.** A `note` of type `deletion` had no `Loc`: it is now the deleted run, from the token of its first character to the end of the token of its last. Over the 1,250 benchmark files and the 70 development files: 1 benchmark file changes, in the `loc` of its deletion notes only.
  - New `TestOffsetsDeletion`; it failed before the change.
- **A shape anchored where the file declares the text hidden carries `hidden` on what it gives, with a picture or without one.** A picture took the reason of text where it stands, a shape's picture too; a shape with no picture did not: its own WordArt text (`gtextUNICODE`) and the break of its horizontal line (`fHorizRule`) had no reason in hidden text (`\v` on the run, or set by a paragraph or character style, through `\sbasedon`), where a word at the same place is hidden. A shape (`\shp`, `\shpgrp`) is now read as a picture is, by the same function (`displayOf`), from the character properties in effect where it stands: what the shape itself gives carries what text at its anchor carries, on the whole block: its pictures (with `ImagesNone` the notes of their alternative text), its WordArt text, the break of a horizontal line. The shapes of a group anchored in hidden text have the group's properties in effect and are hidden with it. The text of a text box (`\shptxt`) goes by its own character properties, as before: they are the anchor's until the box changes them, so it is hidden with its shape unless the box says otherwise (`\plain`, `\v0`), and then the shape's picture is hidden and its text is not. `fHidden` and hidden groups are as before, and so is a shape in deleted text, which has no reason. Only what the file declares with `\v`; nothing is inferred.
  - New `TestShapeDisplayAsText`: 16 places (hidden by a group, on the run, on the paragraph, by a paragraph style, a style based on one, a character style; in a table cell, a footnote, a header; shown again by `\v0` and by `\plain`; deleted; shown), each read with a word at the place, then with a WordArt shape, a horizontal-line shape, a picture shape and a group of two shapes, with images on and with `ImagesNone`: the shape's blocks carry what the word carries. In the 9 hidden places the WordArt shape, the horizontal line and the group failed before, with both settings (54 failures); the picture shape passed before, its picture being read so already. New `TestShapeDisplayAndTextBox` (anchor and text box, `fHidden`), which states how the two combine and passed before.
  - Over the shared corpus's RTF files (70 development, 24 held out, 0 missing) and the 3 RTF bodies of messages `TestEncapsulatedFiles` reads, the command against the main branch, by hash, in JSON (default, with `-spans -images data`, with `-images none`), Markdown (default, with `-stored -furniture -loc-markers`, with `-images none`) and text: nothing changed, in output, messages or exit statuses. No shape of these files is anchored in hidden text: no image, note, break or paragraph of them carries a reason, before or after.
- **`part.image_only` is for a body of pictures alone with `ImagesNone` too, whether the pictures have alternative text or not** (go-fast-core's rule: an image's alternative text is the image's, not text of the part). With images on it was so already: an image block is not text, with alternative text or without. With `ImagesNone` the note of a picture's alternative text counted as text, so a body of described pictures alone had neither `part.image_only` nor `part.no_text`. The note no longer counts. It is the library's only note of type `attribute`, and it carries the reasons of the image block it stands for (hidden text, `fHidden`, a header switched off), which is go-fast-core's rule for an attribute note.
  - New `TestImageOnlyWhateverImages` (a picture with alternative text, one without, two, a picture with text, nothing; with `ImagesMeta`, `ImagesData` and `ImagesNone`); the two cases of described pictures alone failed before with `ImagesNone`.
  - Over the same 97 files, by hash, in the seven forms: nothing changed. `part.image_only` is on 2 development and 3 held-out files, with images on and with `-images none`, before and after: none of them is a body of pictures alone whose pictures have alternative text.
- **The default of `Limits.MaxTextBytes` grows with the size of the file: 256 MiB and 8 times its bytes** (go-fast-core's `Limits.TextLimit`). It was 256 MiB for a file of any size, which cuts large files that are simply full of text. A value that is set is used exactly as given, and -1 is no limit, as before. An embedded document has the default of its own size, and no more than the document it is embedded in has left. What a hostile file may take grows with its size too: a document may take 16 times the limit in memory (go-fast-core's README, "How much text a file may become"), so a service that reads files from strangers sets `MaxTextBytes` itself.
  - New `TestTextLimitGrowsWithTheFile`.
- **`-timeout`: the longest one file may take, 30 s by default.** A file that takes longer, with the files embedded in it, fails with one line that names it and the limit; nothing of it is written, the next file is read, and the exit status is 1. The time counts from when the reading of the file starts, not while it waits for its turn. A file could hold up a batch for as long as it liked. `-timeout 0` is no limit, as before. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board. Every go-fast command has the flag, with the same sentence in its help.
  - New `TestTimeout` and `TestStartFile`; they failed before the change.
  - The library sets no limit of time of its own, as before: the README says how a program sets one, and that a service reading untrusted files must.
- **The command writes the JSON of a document as it goes, not made whole first** (go-fast-core's `Document.WriteJSON`). The JSON was made in a buffer beside the document, which for a large one took more memory than the document: a file of 44 MiB (62 MB of JSON) peaks at 124 MiB where it took 340. The bytes are the same.
  - New `TestJSONWrittenInPieces`; it failed before the change.
- **Pins go-fast-core v0.7.1 (from v0.7.0); the output is unchanged.** v0.7.1 changes only the XML scanner (`xmlscan`, a new option `DeepNames`), which this library does not use.
  - Over every file of the shared corpus, those this library does not read too (10,313 dev files, 3,414 held-out), the command's JSON against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash).
- **Pins go-fast-core v0.7.0 (from v0.6.6): reading allocates a little less, and the output is unchanged.** v0.7.0 makes `Location.Chars` and `CharsLength` `uint32`, not `int64`, so that a `Block` is 248 bytes again, not 256: an object of more than 512 bytes that holds pointers carries an 8-byte header inside its size class, so from 256 bytes every array of a `[]Block` grown by append from 3 blocks up took the next size class (go-fast-core: 10 to 20 percent more bytes for such arrays). This library does not name the two fields; the JSON and schema 0.4 are unchanged. Measured with one worker, the collector held off, each file's least of 15 readings (5 rounds of 3; a round of 3 alone varied by up to a few percent from one run to the next), in MB of 10^6 bytes: over the shared corpus's 70 development RTF files, 3.83 MB allocated where it was 3.86 (0.8% less; 38 files less, none more), and the same number of allocations. Over the shared corpus's RTF files (70 development, 24 held out), JSON with default options, against the main branch: byte for byte the same, exit statuses and messages too, the held-out files compared by hash.
- **Pins go-fast-core v0.6.6 (from v0.6.4); the output is unchanged.** v0.6.6 declares the fields of `Block`, `Span` and `Part` in the order that leaves the least padding: a `Block` takes 256 bytes (248 with v0.6.4; v0.6.5's `Location.PageLabel`, a string this library does not fill, made it 264), a `Span` 56 where it took 64, and a `Part` 112 where it took 120. core's `AppendJSON` and `JSONWriter`, which the command writes with, write the keys in the order of the schema as before; `encoding/json` on a document now gives the same keys and values in another order. v0.6.6 also adds the stored kind `master`, which this library does not give. Over the shared corpus's RTF files (70 development, 24 held out), JSON with default options, against the main branch: byte for byte the same, exit statuses and messages too, the held-out files compared by hash.

## v0.12.0

- Pins go-fast-core v0.6.4 (from v0.6.1). Its v0.6.2 to v0.6.4 change the XML scanner (`xmlscan`), the package reader (`opc`) and `charset.Reader`, none of which this library uses, and nothing else it uses: over the 94 RTF files of the corpus (70 development, 24 held out), output is byte for byte the same as with v0.6.1: JSON at the default limits and with `-spans -images data`, at four values of `MaxDecodedBytes` from 1,000 to 1,000,000 bytes, Markdown with `-stored -furniture -loc-markers`, and text.
- Pins go-fast-core v0.6.1, which the entries below use.
- **A `MACROBUTTON` field, and a `HYPERLINK` field whose address is `javascript:` or `vbscript:`, are active content.** The first runs a macro when clicked, the second a script when followed; neither was counted. Both are now counted in `input.active_content` (info) with go-fast-core's `fieldcode` (`Macro`, `ScriptLink`), as go-fast-msbin and go-fast-ooxml count them: as a "field that runs a macro" (go-fast-odf's kind for a `text:execute-macro` field) and an "address that runs a script (javascript:, vbscript:)" (go-fast-html's kind for such a link): "1 field that runs a macro, 1 address that runs a script (javascript:, vbscript:); none of it is run". Their instructions were already the fields' notes, and the address the link's. `TestMacroButton`, `TestFieldWarnings`.
- **A `PRINT` field is active content**, a "field that sends code to the printer" in `input.active_content`: it sends its instruction's text (printer escape codes, or PostScript with `\p`, which the printer runs) to the printer when the document is printed; nothing was said. Read by go-fast-core's `fieldcode.Print`; its instruction was already the field's note. Andrew's decision (2026-12-09). `TestFieldWarnings`.
- **A `DATABASE` or `RD` field refers outside the document**, counted in `input.external_reference` with the `INCLUDETEXT` and other such fields, by go-fast-core's `fieldcode`: a `DATABASE` field shows the result of a query of a database or another data source, an `RD` field names a file a table of contents or an index takes in. `TestFieldWarnings`.
- **A form field's entry and exit macros are named and counted.** `\*\ffentrymcr` and `\*\ffexitmcr`, the macros a form field runs when the cursor enters or leaves it, were skipped. Their names are now on the field's note, in `Attrs["entry_macro"]` and `Attrs["exit_macro"]`, and the field is counted in `input.active_content` (info) as a "field that runs a macro", once however many it names, as go-fast-msbin counts it, as a `MACROBUTTON` field is and as go-fast-odf counts a `text:execute-macro` field: "1 field that runs a macro; none of it is run". RTF holds a macro's name, not its code. A form field outside a field's instruction has no note to carry them: it is also counted in `input.unread_content` (warning), "1 field that runs a macro (what it runs)", as go-fast-msbin words an action whose target is not given. `TestFormFieldMacros`.
- **WordArt text records its location.** The paragraphs of WordArt text (`gtextUNICODE`, of a shape or of a picture's `\picprop`), in the body and in a header, had no `Loc`; each now has the offset and length of the group of the shape or picture that draws it (`{\shp ...}`, `{\pict ...}`). `TestWordArtLoc`.
- **A form check box gives its state and every form field its name**, as go-fast-ooxml gives a Word form field's. A ticked check box (`\fftype1` with `\ffres1`, or `\ffres25` or none with `\ffdefres1`) gives a `paragraph` `checked` with `Attrs["control"]` `checkbox` after its field's note; an unticked one gives nothing more. A form field's `field` note now carries its name (`\*\ffname`) in `Attrs["field"]`, a text field's and a check box's too. `\fftype`, `\ffres` and `\ffdefres` were not read. `TestFormFields`.
- **A drop-down form field's `choices` note follows its field's note**, as go-fast-ooxml places it; it came before. It now records its location, the field's group, which it did not. `TestDropDown`.
- The tracked-changes warning puts each count in the singular or plural by its number ("1 insertion, 1 deletion"), as go-fast-ooxml now words it; it said "1 insertions, 1 deletions". `TestTrackedMessage`.
- The README's status line names v0.12.0 on go-fast-core v0.6.4; it named v0.10.2 on v0.4.5.

## v0.11.0

- **The module moved to `github.com/go-fast-docs/go-fast-rtf`**, with the repository, which is now in the go-fast-docs organisation. Import it by its new path. Earlier versions stay available under the old path, `github.com/AOShei/go-fast-rtf`, from the Go module proxy.
- Pins go-fast-core v0.5.0, the same move for core: its types now come from `github.com/go-fast-docs/go-fast-core`, which is why the minor version goes up. The documents the library returns are unchanged.
- The command's note for an embedded file it does not read, which points to the command gofast and appears in the document's warnings, names `github.com/go-fast-docs/go-fast`.

## v0.10.2

- **The picture an object shows names its document also after encapsulated HTML.** In a document that encapsulates HTML (`\fromhtml1`), the HTML's document is the first child; when it gives no blocks (the child extractor refuses HTML, or the decode limit keeps it back), the RTF is read, and the picture in an `\object`'s `\result` named the child before its object's document (`Attrs["child"]` one too low). It now counts the HTML's document. `TestObjectPictureNamesChildAfterHTML`.
- Documentation: the README lists `-loc-markers` and `-children=separate`, and no warning codes in `extract.go`; `DefaultMaxDecodedBytes` and `-max-decoded-bytes` say they bound encapsulated HTML too; the package documentation lists `input.stream_damaged`.

## v0.10.1

- Pins go-fast-core v0.4.5: non-ASCII text is cleaned in whole stretches (French text about a fifth faster to clean, CJK text twice as fast); output unchanged (Markdown and text the same as v0.10.0 over the 70 dev files).

## v0.10.0

- **The picture an embedded object shows names its document** (`Attrs["child"]`, go-fast-core's `AttrChild`: its number among the document's children, from 1): the picture in an `\object` group's `\result`, as go-fast-ooxml and go-fast-odf name a frame's picture. A picture outside any object, or of an object that gives no document, names none. `TestObjectPictureNamesChild`.
- Over the shared corpus's RTF files (dev and held-out, held-out run and counted only): output the same but for 16 pictures that now name their object's document.

## v0.9.1

- **Places in the Markdown and text output** (`-loc-markers`, go-fast-core v0.4.2; the source-traceability audit's fix 4): a line before each block that has a place, its part and its location as the JSON gives it (`<!-- loc body 1 offset=1234 length=310 -->` in Markdown, `[loc ...]` in text), so that a chunk of the rendered text keeps its citation. Off by default. Pins go-fast-core v0.4.2; output otherwise unchanged.

## v0.9.0

- **Every embedded object says where it stands** (`Source.Origin`, go-fast-core v0.4; the source-traceability audit's fix 9): the body, and its `{\object ...}` group's bytes in the file (`Loc.Offset`/`Length`). HTML that the file encapsulates (`\fromhtml`) gives the body only: it is gathered from groups throughout the file. Not yet: the object's `\result` picture naming its document. Pins go-fast-core v0.4.1.
- **The command writes embedded objects as documents of their own with `-children=separate`**, each after its file, with its `source.origin`; in text and Markdown its first line names it and its parent. `TestObjects`, `TestChildrenFlag`.
- Over the shared corpus's RTF files (dev and held-out, held-out run and counted only): output the same but for the origins; 16 of 19 embedded documents have their group's bytes (the others: encapsulated HTML).

## v0.8.0

- **Every block records its location in the file, `Loc.Offset` and `Loc.Length`**, so that a passage can be cited by its bytes and shown where it stands, as go-fast-html and go-fast-email place theirs (the source-traceability audit: RTF blocks had no place but a bookmark, 11%). A paragraph runs from the token that gives it its first character to the end of the one that ends it; a table over its paragraphs, and each row in `Table.RowLocs` (new); a footnote or comment over its paragraphs; a field's instruction note and a picture over their groups; a thematic break at the `\par` that ends it, or by the group of Word's horizontal-line shape; a cell with no text at the token that ends it. The lexer gives where each token begins past the line ends before it (`token.Lexer.Start`). **Changes output**: blocks gain `loc`, tables `row_locs`; nothing else changes.
- Over the shared corpus's RTF files (dev and held-out, held-out run and counted only; with and without spans): the output is the same but for the places in every run. Every block of the body has a place, dev and held-out; only data the file stores and shows nowhere has none (5 of 390 dev blocks, 23 of 86 held-out). Over the dev files, every placed block's words are in its bytes in order, but where markup cuts a word (checked with markup removed), and every picture and field spans its group. `TestOffsets`, `TestOffsetsNestedAndBreak`, `TestOffsetsRuleShapeAndEmptyTable`; `FuzzExtract` checks every place is in the input (12.7 M inputs).
- Cost on the dev RTF files: instructions within noise (−0.8%), bytes +0.5%.

## v0.7.1

- **Pins go-fast-core v0.3.1; embedded objects are handed over with `OwnedBytes`.** The file of an embedded object (`\objdata`, decoded from hexadecimal or taken from `\bin` into a buffer of the object's own, or what core's `oleobject` takes out of it) is given to `Options.Child` as `gofastcore.OwnedBytes(data)` instead of `bytes.NewReader(data)`, so that go-fast-pdf reads an embedded PDF in place, without a second copy. The HTML an RTF file wraps is still handed over with `bytes.NewReader`: go-fast-html does not read in place. The output is unchanged.

## v0.7.0

- **Pins go-fast-core v0.3.0** (schema 0.4: a code block's language is `Block.Language`; go-fast-rtf gives its code blocks no language, so its output changes only in `schema_version`).

- **The lexer reads each token into one its reader holds.** `Next`
  returned a 64-byte `Token` by value, copied from `bin` to
  `controlFast` to `control` to `Next` and on to the reader for every
  token. `Next(t *Token)` now sets the caller's token in place; the
  readers keep one token for the whole document, and `bin` costs any
  word other than `\bin` one test of its name. Measured in the
  library (`Extract`, default options), one thread pinned to one CPU,
  base and head in turns: over the corpus's 94 RTF files (70 dev and
  24 held-out files, the held-out ones run and counted only; the
  1,250 bench documents are no longer on disk), 14.4% less time
  (median of eight rounds, 7.933 to 6.795 ms) and 5.6% fewer
  instructions (median of three, 142.25 to 134.22 million); over the
  63 dev files with no picture or object data, 11.8% less time and
  9.7% fewer instructions. Allocations (18,468) and bytes (4,071,791
  to 4,071,738) are the same. The whole command over the 94 files
  takes 7.8% fewer instructions (158.1 to 145.7 million).

- **Pictures' and objects' hexadecimal data is decoded with a
  table.** Each digit went through a switch, and once the kept bytes
  reached their limit every digit was still decoded to count the
  bytes. Digits are now looked up in a 256-entry table, two at a time
  where they are side by side; past the limit the digits left are only
  counted, and the state of a byte begun at the end of a token is set
  as decoding would set it. Bytes that are not digits are skipped, as
  before. `TestHexData` and `FuzzHexData` compare it with the old
  decoder on data cut anywhere, with odd counts, other bytes between
  digits and the limit reached at any digit. Measured as above, after
  the change before it: over the 94 files, 13.7% less time (6.795 to
  5.864 ms; 26.1% less than before both) and 1.6% fewer instructions
  (134.22 to 132.11 million; 7.1% fewer than before both), the time
  going mostly to branches the table does without; over the 63 files
  without picture or object data, the same (+0.2% time, -0.7%
  instructions). Allocations and bytes are the same. The whole command
  over the 94 files takes 1.6% fewer instructions (145.7 to 143.3
  million; 9.3% fewer than before both). With both changes, over the
  94 files, the 4,696 inputs of the fuzz corpora (the repository's and
  Go's cache of this module's targets) and 240 made-up files with
  pictures and objects (odd digit counts, other bytes between digits,
  data past the limit), as JSON, JSON with pictures' data and Markdown
  with spans, the command gives byte for byte the same standard
  output, standard error and exit status as before.

## v0.6.0

- **Requires Go 1.26** (was 1.25), the oldest Go release still supported, as every module of the series now does (go-fast-core's README, Series conventions: the minimum follows Go's supported releases). CI tests Go 1.26 and the latest stable release.
- **Fixed: a panic at the text limit with a header or footer switched
  off.** A header or footer's text was remembered, to be hidden later if
  only headers the document's settings switch off have it (a left-page
  one without `\facingp`, a first-page one without `\titlepg`), before
  the text budget was asked for it. When the budget was spent, the block
  was left out but still remembered, and placing the headers and footers
  panicked with `index out of range`. It is now remembered only once it
  is kept. Output is otherwise the same: over the corpus's 94 RTF files
  (held-out files run and counted only) and the 1,250 bench documents,
  as JSON with spans and without, Markdown (with and without furniture,
  stored data and children), text, pictures' data, and text limits of 7,
  50, 233, 300, 1,000, 2,000 and 20,000 bytes, the command gives byte
  for byte the same standard output, standard error and exit status as
  before. `FuzzExtract` now also reads each input at a text limit it is
  given, and has this case as a seed.
- **`\'hh` escapes are put a run at a time, with the text around
  them.** The reader gathered printable ASCII within one token of
  text; each character of a `\'hh` escape, and any other character the
  code page gives, still went to the paragraph's text on its own. It
  now gathers every character that is written as it is (not a control
  character, a soft hyphen, a ligature or a line separator) across the
  tokens of text and escapes that follow one another, and puts them
  before any other token is read or any other character is put, so the
  characters keep their order. In a paragraph the first character of a
  run is put on its own, settling the span and the paragraph; the rest
  is one `Append`. A stored string takes the run whole, cut before the
  first character that does not fit, as before. Deleted text is still
  cut a character at a time, and the length of the text is checked as
  it was after each character: before each token while a run is held,
  the run is put first if the text could reach the limit with it.
  Measured with the processor's instruction counter, library only, one
  worker, base and head in turns, best of four rounds: the 1,250 bench
  documents take 12.8% fewer instructions (13.2% with spans), 0.6%
  fewer allocations and 0.8% more bytes; the corpus's 94 RTF files
  (best of five rounds) take the same instructions (-0.1%, +0.0% with
  spans), 1.6% fewer allocations and 0.9% more bytes. By code page,
  over the bench documents (three rounds): Cyrillic (1251, 142
  documents) -23.1%, Central European (1250, 334) -2.1%, Western
  (1252, 321) -0.5%, Chinese, Japanese and Korean (17) -2.2%, the rest
  (436, with no `\ansicpg` in their first 400 bytes, or Mac) -5.4%.
  The bytes are a buffer of 256 bytes in each document's reader, and
  of 4,096 bytes for a document with a longer run. Over the corpus
  (held-out files run and counted only) and the bench documents, as
  JSON with spans and without, as Markdown and text (with furniture,
  stored data and children), with pictures' data, and with text limits
  of 7 to 20,000 bytes, the output is byte for byte the same. The test
  that reads its inputs both ways now has escapes in many code pages,
  stored strings and deletions cut inside a run, and leading spaces,
  read at text limits 23 bytes apart.

- **Text is put a run at a time.** The reader gathered printable ASCII
  from the code-page decoder and gave it to the paragraph's text one
  character at a time; it now gathers each run and gives it in one
  `Append`, settling the span and the paragraph once for the run. Any
  other character (`\'hh`, `\uN`, a tab) puts the run before it, so the
  characters keep their order, and the length of the text is checked as
  it was after each character. Measured with the processor's
  instruction counter, library only, one worker, base and head in turns,
  best of four rounds: the 1,250 bench documents take 5.2% fewer
  instructions (5.7% with spans), 3.3% fewer allocations and 0.2% fewer
  bytes; the corpus's 94 RTF files 5.4% fewer instructions (5.8% with
  spans). Over the corpus (held-out files run and counted only) and the
  bench documents, as JSON with spans and without, as Markdown, with
  pictures' data, and with text limits of 7 to 20,000 bytes, the output
  is byte for byte the same. A test reads its inputs, and the corpus's
  dev files, both ways and compares the documents.

- **Pins go-fast-core v0.2.3.** The command uses core's
  `Document.Remarks` (the line on standard error naming a document's
  warnings of severity error) and `PointToGofast` (the message of an
  embedded file it does not read names `gofast`) in place of its own
  copies; what it writes is the same.
- **The command's message for an embedded file it does not read names
  `gofast`**: such a file is listed with `child.unsupported`, and the
  message now ends "the command gofast of github.com/AOShei/go-fast reads
  embedded files of every go-fast format", as in every go-fast command.
- **The command says where embedded files of other formats are read.**
  They are still listed only; the command's documentation and the README
  now name the umbrella command `gofast` of go-fast, which reads documents
  with files of other formats in them. Library commands hand embedded
  files only to the extractors they already import, one way
  (go-fast-core's README, Dependencies). Documentation only.
- **Runs of ASCII in text are taken as they are.** A token of text gave
  each byte to the code page's decoder (`charset.PageDecoder.Byte`),
  which gave it back. Where go-fast-core v0.2.4's `PageDecoder.ASCII`
  says the decoder would give printable ASCII back as it is (no
  character half read, a code page that reads ASCII as ASCII: all but
  UTF-16 and ISO-2022-JP), a run of such bytes now goes straight to the
  run of text gathered (as much of it at once as there is room for),
  with no call per byte; any other byte goes to the decoder as before.
  `TestRunsAsCharacters` compares the documents with those read by
  giving every byte to the decoder and putting every character on its
  own, with new inputs: bytes of a double-byte code page in text, not
  escaped, with ASCII after a lead byte; code pages that change between
  runs; UTF-16. Library only, with the processor's instruction counter
  in process, one worker, the collector held off (`GOGC=off`,
  `GOMEMLIMIT=3GiB`), before and after in turns, best of 6 (both on
  core v0.2.4): the 1,250 bench documents 21.12 to 20.54 billion
  instructions (-2.73%; -2.65% with the collector); the corpus's 94 RTF
  files -2.16% (its 70 dev files -2.16%; held-out files run and counted
  only).
- **Pins go-fast-core v0.2.4; the command writes JSON with
  `Document.AppendJSON`** (core's README, JSON) in place of a
  `json.Encoder`, with the same options (no HTML escaping; indented by
  two spaces for one input, one line per document for several) and the
  same newline after each document. The JSON is appended to one buffer,
  reused from one document to the next and let go after a document that
  leaves it larger than 64 MiB: between documents the command keeps at
  most that much, as much as the largest JSON written so far (2.5 MiB,
  indented, for the largest of the files below).
- For both changes above, the output is the same byte for byte: over the
  corpus's RTF files, the bench documents and the fixtures (1,344 files,
  held-out files run and counted only), as JSON with one input and with
  several, each with spans and without, and as Markdown with one input
  and with several, standard output, standard error and the exit status
  are those of the command before. Measured with the instruction counter
  over the whole process (every thread), the command over the 1,344
  files as JSON with `GOMAXPROCS=1`, the code before, the code before
  with only core v0.2.4, and both changes in turns, best of 5: 24.92 to
  23.18 billion instructions (-7.0%); core v0.2.4 alone +0.4%, within
  the 0.8% by which the runs of one build differ. Peak resident memory,
  least of 5 runs: 21.0 to 21.8 MiB, where the runs of one build differ
  by up to 4 MiB.

## v0.5.0

Pins go-fast-core v0.2.2 (schema 0.3), after v0.1.34 (v0.2.0 and
v0.2.1 came between).

- **Pins go-fast-core v0.2.2** (was v0.2.1), whose `oleobject.Inspect`
  gives an object's storage whose only stream that could hold the file
  is empty as the storage itself (`application/x-ole-storage`); its
  `xmlscan`, which is stricter, is not used here. Over the corpus (94
  RTF files, the held-out ones run and counted only) and the 1,250 bench
  documents, as JSON with spans, the output is byte for byte the same.
- **List numbers by core's `numbering`** (core v0.2.1): the engine this
  library had copied from go-fast-ooxml and go-fast-msbin is now core's,
  the same for the three; the list table and the overrides are read into
  `numbering.Lists`, and the raw `\leveltext` and its code page stay
  here. Core v0.2.1's `oleobject.Inspect` also takes the stream that
  holds an object where an empty CONTENTS stream stands beside it. Over
  the corpus and the bench documents, with spans and without, the output
  is byte for byte the same.

- **Performance** (P-7), measured in user-space instructions in one
  process over the 1,323 RTF files of the corpus's dev set, the bench
  documents and the .msg bodies (held-out files are not timed), best of
  three rounds, against the commit before; the output of every file,
  held-out ones included, is byte for byte the same, with spans and
  without:
  - In all, against the commit before them: 47.34 to 25.69 thousand
    million instructions (-45.7%), 489 to 236 MB allocated (-51.8%),
    7.95 to 1.67 million allocations (-79.0%); against main before
    this round (1a27c86), 46.38 thousand million instructions, 464 MB
    and 7.77 million allocations: -44.6%, -49.2%, -78.5%.
  - The lexer reads the input into a window of its own, from a pool,
    and scans it by index, where it read byte by byte through a
    `bufio.Reader` of 64 KiB made for each document (twice: the HTML
    pass and the reading). A run of text is a slice of the window.
    47.30 to 33.92 thousand million instructions (-28.3%), 489 to 306 MB
    allocated (-37.6%). The old lexer is kept in the tests, and
    `FuzzSameTokens` checks that the two give the same tokens, through
    windows of three sizes and a reader that gives one byte at a time.
  - The control words that stand for a character (`\emdash`, `\tab`,
    `\line`, ...) are found by a switch where a map was looked up for
    every control word: 33.95 to 32.66 thousand million instructions
    (-3.8%).
  - The code page and symbol font of the current font are kept from one
    run of text to the next until the font, the font table or the
    document's code page changes, where the font table was looked up
    for each run and each escape (twice, since the symbol fonts): 32.65
    to 31.63 thousand million instructions (-3.1%).
  - The lexer reads a control word, its number and an escape from the
    window by index, where it read them byte by byte (as it still does
    where one runs past the window), and finds the end of a run of text
    with a table of the bytes that end one: 31.63 to 28.16 thousand
    million instructions (-11.0%).
  - Every name the readers look for is interned, and a control word
    with another name (`\insrsid`, `\langfe`, ... most of a Word
    file's) is given without its name, where each such name was
    allocated: 28.15 to 27.03 thousand million instructions (-4.0%),
    306 to 248 MB (-18.9%), 7.94 to 1.67 million allocations (-78.9%).
    A test reads the readers' sources and checks that every string in
    them that could name a control word is interned.
  - The names are found in a hash table of the lexer's own, hashed on
    a name's length and three of its bytes (1.35 probes on average),
    where a map hashed every name read: 27.04 to 25.69 thousand million
    instructions (-5.0%).
  - A list override holds a level of its own only where it gives one
    (`\listoverrideformat`), where each held nine, and the headers are
    put before the body's blocks in the body's list where it has room:
    248 to 236 MB allocated (-4.8%), instructions unchanged.

- **Linked pictures are counted, and a shape's hyperlink is its
  picture's `Image.Href`** (audit R3), as go-fast-msbin reads the same
  properties (officeart's `Linked`, `pihlShape`): a picture whose
  `pibFlags` has `msoblipflagLinkToFile`, of a shape or of a picture's
  `\picprop`, is one place in `input.external_reference` (once for a
  shape and its picture, and once with the `INCLUDEPICTURE` field that
  shows it, as msbin counts them); `pihlShape`'s `\hlsrc` and `\hlloc`
  give the picture's `Image.Href` where no `HYPERLINK` field does. A
  `HYPERLINK` field's `\l "#"`, which Word writes for no place, no
  longer adds "#" to the address ("...4009743/##"). Corpus: 2 bench
  files change: one more outside reference in one (a picture linked to
  a `cid:` address), and an address without "##" in the other.
- **WordArt's text is read** (audit R1): the shape property
  `gtextUNICODE`, of a shape or of an inline picture's `\picprop`, gives
  a paragraph for each of its lines where a text box's text would be,
  after the picture that draws it; in a header, a header block (a
  watermark); hidden with a hidden shape. It was dropped with no warning.
  go-fast-msbin reads it in slides and sheets, and msbin and ooxml are
  adding it for Word. Corpus: 5 bench files gain 9 paragraphs and 2
  header blocks; no dev or held-out file has WordArt.
- **A table in a header or footer is one header or footer block**
  (audit R2; core's rule for authors 6): rows on lines, cells separated
  by tabs, a hidden cell a span, by `blocktext.Lines.AddTable`, as
  go-fast-ooxml and go-fast-msbin write one. It stayed a `table` block,
  which the renderers do not leave out with the furniture. Corpus: 1 dev
  and 73 bench files change, 428 tables becoming 149 header and footer
  blocks (a header repeated by sections is given once). No held-out
  file changes.
- **Headers first, footers last, each text once** (audit R7), as
  go-fast-ooxml, go-fast-msbin and go-fast-odf give them: each
  `\header*` and `\footer*` group gave its blocks where it stood, so
  footers came at the top of the body and every section repeated its
  header. A header or footer the document's settings switch off (a
  left-page one without `\facingp`, a first-page one without `\titlepg`
  in its section) is declared hidden unless a header shown has the same
  text, as ooxml and msbin declare Word's; pictures and field codes in a
  header are given each time, hidden with a switched-off one, as msbin
  gives them. Section properties are scoped by groups, so the `\sectd`
  Word writes in a header's text does not switch off the section's
  first-page header. Corpus: 4 dev, 220 bench files and 1 held-out file
  change: the order everywhere; 11 headers and 15 footers repeated by
  sections are given once; 8 headers, 4 footers and 47 `PAGE` field
  codes of left-page or first-page furniture are hidden.
- **List numbers are computed where `\listtext` is absent** (B13): the
  label Word shows, from the list table and the overrides, with core's
  `label` and the numbering go-fast-ooxml and go-fast-msbin use for
  Word's lists (copied from them: counters by list, deeper levels
  starting again, `\levelnorestart`, `\levellegal`, an override's start
  or format, a bullet in its level's symbol font). Every paragraph of a
  list counts, with its own `\listtext` or without; an empty one counts
  and gives no block. Such items had no marker. `Ordered` now follows an
  override's format too. Corpus: no dev or held-out file changes (Word
  always writes `\listtext`); of the bench files, 2 have items that an
  override makes bullets, now unordered, and 1 file written by a Mac
  program, which writes the number as text in table cells beside `\ls`,
  now reads "1. 1." there, as Word shows it.
- **Symbol, Wingdings and Webdings are translated** (audit R4) by
  core's `symbol`, from the font table's names, as go-fast-ooxml and
  go-fast-msbin translate them: `a b p` in Symbol reads "α β
  π", a Wingdings `\'a7` bullet in `\listtext` is the marker
  "▪", and `\uN` in the private range U+F020 to U+F0FF is the font's
  code; so does a `SYMBOL` field's result. Bytes above 0x7F in these fonts
  were U+FFFD with `text.unmapped_glyphs` ("N characters in Symbol fonts
  are U+FFFD"), and bytes below as ASCII. The font's name is read up to 64
  bytes. Corpus: 2 dev and 71 bench files change, 865 characters in all
  (437 minus signs that were hyphens, 90 Wingdings bullets that were
  U+FFFD, 62 bullets that were middle dots, 41 private-range codes);
  `text.unmapped_glyphs` leaves 1 dev and 23 bench files. No held-out
  file changes.
- **An empty list item gives no block**: a paragraph with a
  `\listtext` or `\pntext` and no text of its own gave a list item
  whose text was its label ("13."); it now gives none, as go-fast-ooxml
  and go-fast-msbin give none for an empty numbered paragraph (Andrew,
  2026-12-01). It still counts in its list. In a table cell the label
  stays the cell's text: a column numbered with nothing else in it is
  numbers that Word shows (ooxml and msbin leave such a cell empty).
  Corpus: 3 bench files lose one such block each; no dev or held-out
  file changes.
- **Bold, italic, underline, strikethrough and the vertical position a
  character style sets are spans** (audit R9): a character style
  (`\cs`), followed through `\sbasedon`, as its `\v` was already read,
  and as go-fast-ooxml gives a run's character style. What is written
  after the style wins; `\plain` ends it. A paragraph style's (`\s`)
  formatting is not given as spans: it describes the whole paragraph,
  as go-fast-ooxml and go-fast-msbin have it (Andrew, 2026-12-01); its
  `\v` is hidden text as before. With spans, 1 dev and 24 bench files
  gain 573 spans; no held-out file changes. (The first version, in
  #34, gave a paragraph style's formatting too: 4 more spans in 1 dev
  file, and underline on 2 bench files' spans.)
- **Paragraph styles declare kinds through core's `KindOfStyle`**
  (audit R5), the table go-fast-ooxml, go-fast-msbin and go-fast-odf
  use: Title is a heading of level 1 with `Attrs["style"]` `title`,
  Subtitle one of level 2 with `subtitle` (before an outline level, as
  for .docx and .doc); Quote, Intense Quote, Quotations and Block Text
  are `quote`; Preformatted Text, HTML Preformatted, Plain Text, Source
  Code, Code and Macro Text are `code`, consecutive paragraphs of code
  joined into one block, a line each, as ooxml and msbin join them, and
  kept as written in the body (indentation, ligatures); an empty
  paragraph in Horizontal Line is a `thematic_break`. A style takes the
  kind of the style it is based on; Heading 10 is a heading (clamped to
  6). Word's aliases after a comma (`heading 1,Chapter`) no longer hide
  the name. Only "heading N" was read; these were paragraphs. Corpus:
  1 dev file (9 paragraphs of a code style become 3 code blocks) and 38
  bench files change: 31 titles, 3 subtitles, 41 quotes, 4 thematic
  breaks; 1,225 paragraphs become 15 code blocks, 1,052 of them one
  document set in Plain Text (as its .docx would give it). No held-out
  file changes.

- **Schema 0.3.** Documents say `schema_version` 0.3. Of core v0.2.0's
  changes, these bear on this library: the stored kind `generator` is
  gone (below); `-stored=generator` is now an error listing the kinds;
  an embedded object past `Limits.MaxDepth` is listed with
  `limit.exceeded` (error), no longer `child.not_extracted`; `Validate`
  rejects a `Continued` block that follows one of its kind in its part,
  which this library never writes. `part.no_text` was already info.

- **Embedded objects are unwrapped with core's `oleobject`** (audit
  R6), as go-fast-msbin unwraps them and go-fast-ooxml and go-fast-odf
  are changing to: the file an OLE2 object holds in its `Package` (an
  Office Open XML file), `CONTENTS` (a PDF) or `\x01Ole10Native` stream
  is handed to `Options.Child`, and a Word, Excel or PowerPoint 97-2003
  document as its compound file, named with its extension
  (`Report.doc`). Every object but a `Package` was handed on as the
  compound file around it, which no extractor reads. The media type is
  the one the class gives (`Excel.Sheet.12`, `Word.Document.12`,
  `PowerPoint.Show.12`, `AcroExch.Document`), the name then taking the
  format's extension (`Excel.Sheet.12.xlsx`), or the file's first bytes
  (a PDF, an RTF file, a compound file); it was always empty. **An
  equation object** (`Equation.3`, MathType's `Equation.DSMT4`, or an
  `Equation Native` stream) is counted as an equation in
  `input.unread_content` and is no longer handed on as a child; its
  picture (`\result`) is read as before. An embedded object whose own
  flag says it is a link is counted in `input.external_reference` and
  listed. An object stream that cannot be read to its end gives what was
  read, with `input.stream_damaged`. A `Package` label cut at its 4 KiB
  bound is reported as "embedded file labels (Package) are cut at 4096
  bytes (1)", by count, as core's `Unpackage` gives no length.
- **Breaking: the deprecated warning names are removed** (audit R10):
  `WarnUnreadContent` and `WarnControlCharsRemoved`, deprecated since
  v0.2.0, when the events became the shared codes. Use
  `gofastcore.WarnInputUnreadContent` and
  `gofastcore.WarnTextControlCharactersRemoved`, which have the same
  values. The list of the codes this library raises moves to the package
  documentation.
- **One wording for budgets and active content** (core v0.2.0's
  helpers): `limit.exceeded` for the text budget reads "the limit on
  text (Limits.MaxTextBytes) was reached; the document is cut off there"
  (`TextLimitMessage`; "the stored data is cut off there" for the stored
  part), and for the decode budget "the limit on decoded bytes
  (Limits.MaxDecodedBytes) was reached; pictures past it have no data,
  and embedded objects past it are listed and not read"
  (`DecodeLimitMessage`), where this library wrote "the text limit was
  reached; ..." and "the decoded data limit was reached; ...".
  `input.active_content` is worded by `ActiveContentMessage`, each kind
  with its number: "2 DDE fields, 1 ActiveX control; none of it is run",
  where it wrote "3 fields or controls that run commands or programs;
  nothing was run". The numbers do not change.
- **Encapsulated HTML kept back by the decode budget is reported**: a
  `\fromhtml1` document whose HTML is longer than what is left of
  `Limits.MaxDecodedBytes` listed the HTML child and read the RTF with no
  warning on the document; it now carries `limit.exceeded` (core: a bound
  that cuts or leaves out says so).
- **The generator is metadata only** (core v0.2.0's rule; audit R8):
  `\*\generator` gives `Metadata.Application` and no longer a stored
  block of kind `generator`, which core v0.2.0 removes; no other go-fast
  library wrote one. **Breaking:** `StoredGenerator`, the re-export of
  core's constant, is removed (go-fast-email's command test used it). The
  generator's 4 KiB bound is now reported on the document, with the
  metadata, and the stored part is not made for a generator alone.

Pins go-fast-core v0.1.34 (after v0.1.31, the release's; v0.1.32 and
v0.1.33 came between).

- **`input.unread_content` is worded by core's `UnreadContentMessage`**,
  as in every go-fast library: "2 equations", "1 equation", where this
  library wrote "content this version does not read: equation (2)". The
  number does not change.
- **The DOS code pages 437 and 850 are decoded** (core v0.1.34): a file
  that declares `\ansicpg437` or `\ansicpg850`, `\pc` or `\pca`, or a
  font with `\fcharset254` or `\fcharset255`. Its bytes above 0x7F were
  U+FFFD, with `text.unmapped_glyphs` ("code page 850 was not decoded");
  a French text in 850 now reads "Français : été, là où naïve".
  Johab (1361) stays not decoded.
- Over the corpus with spans on, against main: no file changes (70 dev,
  24 held-out, 1,253 others): none declares code page 437 or 850 or holds
  an equation. Of v0.1.33's changes, `Image.Href`, `ExternalReferenceMessage`
and rule 10 bear on this library (below); a table's header rows could
already be all its rows.

- **A `LINK` field and the linked object it shows count once** in
  `input.external_reference` (core's counting rule: a field together with
  the linked object it shows is one place), as go-fast-msbin and
  go-fast-ooxml count them; they counted twice. An object linked outside
  a `LINK` field, and a `LINK` field without one, count once each, as
  before.
- **`Image.Href`** (core v0.1.33): a picture in a `HYPERLINK` field's
  result (`\pict`, `\shppict`, a shape's picture), which is itself the
  link, carries the field's address (`#anchor` for `\l`), with or
  without `Options.Spans`; through a field nested in the result too (an
  `INCLUDEPICTURE` inside a `HYPERLINK`). `Markdown()` writes a link
  around the image. The address counts against the text budget as other
  link targets do.
- **A shape's picture comes before the text of its text box** (core's
  rule for authors 10, v0.1.33), where it followed it; with `ImagesNone`
  the text stands where it would have followed. In a group of shapes,
  each shape's picture stands with its own text (they came all pictures
  first, then all texts), and a hidden group's `fHidden` now reaches its
  shapes' pictures, as it reached their text.
- **A shape in another shape's text box keeps its text.** Its blocks
  were handed to the outer text box after that box had ended, and were
  lost without a warning; they now follow the paragraph of the box the
  shape stands in, as a picture there does, and the outer shape's
  `fHidden` reaches them. **A picture in a text box** stands after its
  own paragraph of the box, where it followed all of the box's text.
- **`input.external_reference` is worded by core's
  `ExternalReferenceMessage`**, as in every go-fast library: "2
  references to files or addresses outside the document; nothing was
  fetched", where this library wrote "2, not counting hyperlinks; nothing
  was fetched". The number does not change.
- Over the corpus with spans on and off, against main before these
  changes: 69 dev files of 70 and all 24 held-out files give the same
  output; one dev file changes only in the wording of
  `input.external_reference`. Of 1,253 other RTF files (bench documents
  and RTF bodies taken from .msg files), six change in that wording
  alone, with the same numbers, and two of those also give `Image.Href`:
  9 of 13 pictures in one, 1 of 1 in the other. Nothing else changes:
  no file has a `LINK` field showing a linked object, and the order of
  shapes' pictures and text boxes changes in none.
- **Field types are read by core's `fieldcode`** (`Type`, `KindOf`), as
  go-fast-msbin reads them in a .doc file and go-fast-ooxml in a .docx
  file, so the same document raises the same `input.external_reference`
  and `input.active_content` in all three. The type is the first word of
  the instruction and now ends at a quote or a backslash as well as at
  white space: `INCLUDETEXT"a.doc"` and `INCLUDEPICTURE\d "a.png"` count,
  where this library read `INCLUDETEXTa.doc` and `INCLUDEPICTURE\d` and
  counted nothing. Severities and messages do not change.
- **A field nested in another field's instruction is counted**, by its own
  instruction, as go-fast-msbin and go-fast-ooxml count it: in
  `{\field{\*\fldinst IF x = 1 {\field{\*\fldinst INCLUDETEXT "a.doc"}}}}`
  the `INCLUDETEXT` was folded into the `IF` and never counted. Each field
  counts once: the parent's type is its own first word. The field note
  is unchanged.
- Over the corpus with spans on, against main: no dev file (of 70) and no
  held-out file (of 24) changes, nor any of 1,253 other RTF files (bench
  documents and RTF bodies taken from .msg files); none has a nested
  external or active field or a type run into a quote or backslash.
- **`input.active_content` is info**, not warning, as in every other
  go-fast library (go-fast-msbin raises it at info for the same `DDE`
  fields of a .doc file): the field's result is read, and nothing is
  missing from the output.

## v0.4.3

Pins go-fast-core v0.1.31 (after v0.1.28).

- **The pin alone.** v0.1.28 should not be released on: its
  `blocktext.Append` takes time in the square of a run's length when
  cleaning removes a character. This library writes its text one
  character at a time (`AppendRune`), so it was never slow; but a
  program that uses it with a library that requires an earlier core
  would be built on v0.1.28, by this pin. v0.1.29 to v0.1.31 fix that, add `Lines.AddTable`,
  rewrite `clean.Plain` with the same result, and keep `Append`'s text
  off the heap; this library's output does not change.
- Over the corpus with spans on, against v0.4.2: no dev file (of 10,313)
  and no held-out file (of 3,414) changes. User-space instructions over
  the 70 RTF dev files, one command run per file: 466.4 to 466.5 million
  against 466.5 to 467.1 million, the same within the spread of runs.
- The README's status line gives the release.

## v0.4.2

Pins go-fast-core v0.1.28 (after v0.1.26).

- **The paragraphs of a footnote, endnote or comment are joined by
  core's `blocktext.Lines`,** in place of this library's own joining,
  which kept a copy of the old rules of core's `hidden.Settle`. A
  paragraph hidden throughout now covers the line break that sets it
  apart (the one before it, or after it when it is the first), so a
  footnote "Seen", hidden "all unseen", "seen again" shows "Seen\nseen
  again" without hidden text, not with an empty line between.
- **A `\line` inside hidden text keeps the white space shown before it**
  (core v0.1.28), and the line feed is hidden.
- **The README** states the rule for hidden spans, with two examples,
  and gives the release in its status line.
- Over the corpus with spans on, against v0.4.1: no dev file (of 10,313)
  and no held-out file (of 3,414) changes.

## v0.4.1

Pins go-fast-core v0.1.26 (after v0.1.23).

- **Text without hidden content is the text Word shows** (core v0.1.26).
  A hidden passage's span covers what the file hides, white space
  included, and core's `DisplayedText` takes the spans out and nothing
  else: `Visible {\v secret} text.` shows "Visible  text.", with the two
  spaces the file keeps outside the hidden group, where it used to keep
  one; and a hidden group that holds the space before its word,
  `Closing{\v  hidden}.`, shows "Closing.", where it showed "Closing .".
- **Styles and links cover no white space at their ends, no-break spaces
  included** (core v0.1.26).
- **Core v0.1.24 and v0.1.25** (`Cut`, `AppendClean`, `Pos`, a span
  opened before a tab kept as written, `hidden.Settle` taking spans in
  any order) change nothing here.
- Over the corpus with spans on, against v0.4.0: no dev file (of 10,313)
  and no held-out file (of 3,414) changes. Speed over the 70 dev files,
  CPU of the command: the same (0.17 to 0.19 s against 0.18 to 0.19 s).

## v0.4.0

Pins go-fast-core v0.1.23 (after v0.1.13).

- **The text of a paragraph is built by core's `blocktext`,** in place of
  this library's own buffer and runs: RTF's white space kept as written,
  one span open while the characters' display reasons, style and link
  stay the same, ligatures written as letters. The label put into the
  text of headers and footers, and the reasons of a hidden shape, use
  core's `MarkerInText` and `SetDisplayWhole`.
- **What changes in the output,** the builder's rules, the same in every
  library that uses it. Over the corpus with spans on, against v0.3.0, 3
  of 10,313 dev files change (and 1 of 3,414 held-out files): **a span
  covers no white space at its ends**, so a bold "Definitions. " is
  "Definitions.".
- **Speed,** in instructions against v0.3.0, one thread, over the 70 RTF
  dev files: +0.3 %.

## v0.3.0 (2026-11-27)

- **Code pages are decoded by go-fast-core's `charset`** (core v0.1.13,
  was v0.1.4 in the last release), the decoder every go-fast library now
  shares; `internal/codepage` moved there, merged with the other
  libraries' decoders. Where a code page leaves a byte or a pair
  undefined the decoding is now the WHATWG Encoding Standard's:
  - a byte 0x80 to 0x9F a single-byte code page leaves undefined is the
    C1 control of the same value, which the text conventions remove
    (`text.control_characters_removed`); it was U+FFFD with
    `text.unmapped_glyphs`;
  - a lead byte followed by an ASCII byte (0x40 to 0x7F) that makes no
    character with it is U+FFFD and the ASCII byte is read again (the pair
    was one U+FFFD);
  - GBK byte 0x80 is the euro sign; code page 950 has the HKSCS pairs it
    leaves undefined; KOI8 (20866, 21866) and the ISO-8859 code pages
    (28591 to 28605) are decoded when a document names them.
  The corpus (94 RTF files, dev and held-out) gives the same output;
  reading takes 1.6 % more instructions over the dev files.
- `gofastrtf -stored=` also accepts `shape_data` and `linked_data`, the
  stored kinds go-fast-ooxml's Visio drawings use (core v0.1.10).

## v0.2.1 (2026-11-24)

- **go-fast-core v0.1.4** (was v0.1.2): `Document.Text` and `Markdown`
  allocate their result once. The output is unchanged.
- **Benchmark** against the RTF tools in use today (`bench/`), and
  **`GOGC` documented** (README): reading at 100, 200 and 400. The
  library keeps Go's default; trading memory for speed is the caller's
  choice.

## v0.2.0 (2026-11-23)

- **Shared warning codes** (go-fast-core v0.1.2). `rtf.unread_content`
  is now `input.unread_content`, and `rtf.control_characters_removed` is
  `text.control_characters_removed`, as every go-fast library raises
  them. The JSON code strings change; the Go names `WarnUnreadContent`
  and `WarnControlCharsRemoved` are deprecated and have the new values,
  so code that compares with them keeps working. The control-character
  message gives the count in words ("3 control characters with no
  meaning as text were removed from the text"), not the number alone;
  the unread-content message begins "content this version does not
  read:". Requires go-fast-core v0.1.2.

## v0.1.2 (2026-11-22)

- A comment date (`\atndate`) longer than 32 bytes, whose number is then
  cut, gives `limit.exceeded` on the body.
- The label of a packaged file (an OLE `Package`), which names the
  child, is cut at 4 KiB with `limit.exceeded` on the document. In
  v0.1.1 a label or original path longer than 4 KiB stopped the
  unpacking: the child was the whole package, named by `\objname`.
- A PNG's width and height are given up to the largest the PNG
  specification allows; in v0.1.1 sizes above 16,777,216 pixels were
  given as unknown.
- `\ucN` above 16 is read as it is: in v0.1.1 it was taken as 16, and
  the fallback bytes past the 16th of each `\uN` were given as text.
- README: the bounds on data used only inside the library are listed.

## v0.1.1 (2026-11-22)

- Built on go-fast-core v0.1.1: a part or document keeps at most 1,000
  warnings, and the rest are counted in one `warnings.omitted` warning.
- The fixed bounds of this library that cut or leave out content now say
  so, with one `limit.exceeded` warning (severity `error`) for each bound
  on the part that lost the content, giving how many items were cut or
  left out and, for text, how many bytes. In v0.1.0 they cut silently. On
  the body: field instructions and index entries (32 KiB), tracked
  deletions (1 MiB), comment authors (1 KiB), form field names and
  choices (4 KiB) and choices past 1,024 in one field, picture and shape
  descriptions (64 KiB), bookmark names and list markers (256 bytes),
  revision authors (512 bytes) and past 16,384 of them, fonts, styles,
  lists and list overrides past 65,536 each, fields nested deeper than
  256, table rows past 1,048,576 in one table, and cell definitions
  (`\cellx`) past 4,096 in one row (the cells' text was and is read;
  their merges are not). On the stored part, or on the document
  when there is no stored part: the generator (4 KiB), document variable
  and custom property names (1 KiB) and values (64 KiB), document
  variables and custom properties past 16,384, and the text after the
  document's end (1 MiB). On the document: metadata items (64 KiB) and
  embedded object names (1 KiB) and classes (256 bytes).
- `text.unmapped_glyphs` is one warning for the body, however many code
  pages it concerns: with more than one, the message gives the total,
  what happened in each of the first eight code pages and the number of
  the rest. In v0.1.0 there was one warning per code page, without bound.
  With one code page the message is unchanged. The first 64 code pages
  met are counted one by one and the rest together, so the count takes
  bounded memory.
- The text limit reached in the stored data (`limit.exceeded`, "the
  stored data is cut off there") is on the document when the stored part
  is not given; in v0.1.0 it was lost with the part. The body no longer
  says it is cut off when only the stored data reached the limit.
- Text buffers hold exactly their bound: in v0.1.0 they stopped up to 3
  bytes short of it.
- The value of a custom property past the 16,384th is no longer added to
  the value of the last one kept.

## v0.1.0 (2026-11-21)

The first release. Built on go-fast-core v0.1.0, schema 0.2.

- Reads RTF (specification 1.9.1) into one `body` part, and a `stored`
  part for data the file keeps but never shows.
- Decodes `\uN`, and `\'hh` and 8-bit text through code pages 874, 1250 to
  1258, Mac Roman (10000), UTF-8 (65001) and the double-byte 932, 936, 949
  and 950, with the user-defined areas of 932 and 936 as Windows maps
  them.
- Gives headings, lists, tables with merges and header rows, footnotes,
  comments, tracked deletions, field instructions as stored `field_code`
  notes, hyperlinks, pictures, text boxes, headers and footers, form-field
  choices, metadata, and Word's horizontal line as a native
  `thematic_break`.
- Reports only the display the file declares: `hidden` for `\v` (direct
  or through a style) and for a shape's `fHidden`.
- Hands embedded objects (`\objdata`, unpacked from a `Package`) to
  `Options.Child`, and the HTML of a `\fromhtml1` document as `body.html`.
- Stored data, with core's kinds: `field_code`, `document_variable`,
  `after_end`, `generator` and `custom_property` (the last two also as
  `StoredGenerator` and `StoredCustomProperty` here).
- The command `gofastrtf` prints JSON, Markdown or text (`-format`), with
  `-images`, `-spans`, `-max-group-depth`, `-max-decoded-bytes`,
  `-max-text-bytes`, `-quiet`, `-o`, `-version` and the series' render
  flags `-furniture`, `-stored[=kinds]`, `-part-markers`, `-children` and
  `-exclude-display[=reasons]`.

## Before v0.1.0

### Core v0.1.0

- go-fast-core pinned at its v0.1.0 tag. Nothing changes here: since
  `4499357` core changed documentation, and `TextBudget.Take` now takes a
  negative amount as 0, which this library never passes.

### Core 4499357: closed value sets, shared render flags

- go-fast-core pinned at `4499357`. `generator` and `custom_property` are
  now core's stored kinds (`gofastcore.StoredGenerator`,
  `StoredCustomProperty`); `StoredGenerator` and `StoredCustomProperty`
  here are the same values. `StoredKindNames` is removed: core's
  `StoredKindNames()` lists every kind.
- Command: the render flags are core's `AddRenderFlags`; their names,
  values and errors are unchanged, and `-stored`'s help text gives core's
  examples.

Development history, newest first. The core pins named are those of the
time.

### Core d4cd8e2

- go-fast-core pinned at `d4cd8e2`: `Validate` now rejects an inferred
  `thematic_break`; this library emits only declared ones and passes.

### No inferred thematic breaks

- **Removed:** the `thematic_break` (`Origin` `inferred`) given for an
  empty paragraph whose only border is a styled bottom border. A border is
  not a declared break; such a paragraph now gives no block, as any empty
  paragraph. Paragraph border words are no longer tracked.
- **Added:** Word's horizontal line, the shape property `fHorizRule` (on
  a shape, or in an inline picture's `\picprop`), gives a `thematic_break`
  with `Origin` `native` in place of the line's picture, as go-fast-ooxml
  reads Word's `o:hr`.

### Exported stored kinds

- **Added:** `StoredGenerator`, `StoredCustomProperty` and `StoredKindNames`,
  the `Attrs["stored"]` values this library writes beyond core's, for
  commands that take `-stored=kinds` (go-fast-email's renders RTF
  children). `TestStoredKindNamesComplete` checks the list against what
  the library writes.

### Field codes as stored data

Built on go-fast-core `ebecf3c`.

- **Changed:** every field note (`\fldinst` instructions and `\xe`, `\tc`,
  `\tcn` entries) carries `Attrs["stored"] = "field_code"`, as
  go-fast-ooxml does and core's `Validate` now requires. Markdown and text
  have the field results and leave the instructions out unless asked for,
  so a Word document gives the same text from .rtf as from .docx.
- **Command:** `-stored[=kinds]`: alone, `=true` or `=all` for every kind;
  `=false` or `=` off; `=k1,k2` (or `k1+k2`) for those kinds only (core's
  `StoredKindNames` plus `generator` and `custom_property`); anything else
  is an error listing the kinds, exit status 2.

### Encapsulated HTML

- **Added:** a document that declares `\fromhtml1` (HTML mail as Outlook
  stores it, [MS-OXRTFEX]) has its HTML de-encapsulated and handed to
  `Options.Child` as `body.html`, `text/html; charset=<WHATWG label of
  \ansicpg>`, first in `Children`. When the child is extracted, the body
  gives no blocks; otherwise (no `Options.Child`, or it does not read
  HTML) the RTF is read as before. The `\htmlrtf` runs no longer reach
  the output then, nor the `text.unmapped_glyphs` they raised (the
  `\'a0` bytes under `\ansicpg65001` in Outlook's files). The HTML counts
  against `Limits.MaxDecodedBytes`. `gofastrtf` reads no HTML: its
  body is the RTF reading as before, and `body.html` is listed as a child
  that was not read.

### User-defined areas of code pages 932 and 936

- **Fixed:** code page 932 decodes byte 0x80 as U+0080 and its
  user-defined area (lead bytes 0xF0 to 0xF9) as U+E000 to U+E757; code
  page 936 decodes its three user-defined areas (0xAAA1 to 0xAFFE, 0xF8A1
  to 0xFEFE, 0xA140 to 0xA7A0) as U+E000 to U+E765, as Windows does. These
  were U+FFFD with `text.unmapped_glyphs` before. 949 and 950 unchanged.

### Declared, not judged

Built on go-fast-core `787b056`, schema `0.2`.

The library now reports only what an RTF file declares about display, and
no longer judges whether text can be seen.

- **Renamed (core):** `Block.Hidden`, `Span.Hidden`, `Table.Hidden` are
  `Display`; JSON `"hidden"` is `"display"`. The one reason RTF declares is
  `hidden` (formerly `invisible`): `\v`, on the run or through a paragraph
  or character style. Also `hidden`: the text box and pictures of a shape
  whose property `fHidden` is true (`{\sp{\sn fHidden}{\sv 1}}`), and of
  the shapes in such a group.
- **Removed checks:** `tiny` (`\fs` under 2 points); `low_contrast` (the
  text colour against highlight, character and paragraph shading, table
  cell shading, the fill of a text box and the page background), with the
  colour table, shading and fill reading it needed; the invisible-character
  scan; the out-of-proportion rule for field instructions, index entries
  and stored data, with its address exemption.
- **Removed API and output:** `gofastrtf.HiddenChecked` and the document's
  `hidden_checked`; the warnings `text.hidden` and `text.unshown_outlier`.
- **Changed:** text after the document's closing brace is in the stored
  part with `Attrs["stored"] = "after_end"` (formerly `trailing_data`,
  flagged), with no reason, and the stored part carries
  `input.trailing_data` with the number of bytes after the brace. White
  space, NUL bytes and `0x1A` (Ctrl-Z) alone after the brace give neither.
- **Command:** `-exclude-hidden` is now `-exclude-display`; `-stored`
  includes the stored part in Markdown and text. The render flags follow
  the series' `COMMAND_FLAGS.md`: `-part-markers` is new, and
  `-exclude-display=unknown` is an error (there is no such reason to ask
  for); the help text of `-furniture`, `-stored` and `-exclude-display`
  matches the other commands. `-children` (default true) prints embedded
  documents in Markdown and text, each after a line naming it, through
  core's `RenderOptions.Children`; `-children=false` leaves them out.
- **Kept:** every bound on budgets and limits, the custom-property limit,
  the text of Word 6/95 drawing objects; nothing is dropped.

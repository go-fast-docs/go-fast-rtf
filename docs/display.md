# What the file declares

Everything the file contains is extracted. A block, span or table region
carries a display reason (`Block.Display`, JSON `display`) only where the
file states outright that its text is not shown. RTF declares this:

| Reason | Declared by |
|---|---|
| `hidden` | A header or footer the document's settings switch off (see `\header*` in [How it maps](mapping.md)). `\v` (hidden text) on the run, or set by a paragraph style (`\sN`) or a character style (`\csN`) of the `\stylesheet`, followed through `\sbasedon`. The style's `\v` applies where `\s` or `\cs` stands; `\v0` written after it wins, and `\plain` ends it. A picture (`\pict`) stands in the text as a character does, and what is declared of text where it stands is declared of it: its `image` block carries `hidden` on the whole block where text there would (read by the same code as the text's, from the character properties in effect where `\pict` stands, a shape's picture from those where its shape stands in the text), and so do the other blocks the picture gives, the WordArt text it draws, the break of a horizontal line and, with `ImagesNone`, the note of its alternative text. A shape (`\shp`, `\shpgrp`) stands in the text where it is anchored, and is read the same way, with a picture or without one: what the shape itself gives carries `hidden` where text at its anchor would (the character properties in effect where `\shp` stands): its pictures, its own WordArt text, the break of a horizontal line; the shapes of a group anchored in hidden text too, each having the group's properties in effect. The text of a shape's text box (`\shptxt`) is text of its own and goes by its own character properties, which are the anchor's until the box changes them: in a shape anchored in hidden text it is hidden as well, unless the box says otherwise (`\plain`, which Word writes at the start of a text box, or `\v0`), and then the shape's picture is hidden and its text is not; a box whose text sets `\v` is hidden in a shape that is not. A picture or a shape in text a tracked change removed (`\deleted`) has no reason, as that text has none (it is a `deletion` note). Also the shape property `fHidden` set to true (`{\sp{\sn fHidden}{\sv 1}}`, wherever it stands in the shape): every block of the shape's text box (`\shptxt`) and its pictures carry `hidden` on the whole block, and so do those of the shapes in a hidden group (`\shpgrp`). `{\sv 0}` gives nothing |
| `no_ink` | none. RTF has no control that draws text with no paint: character colour (`\cf`) is a colour-table entry with no transparency, and outline, emboss and shadow effects still draw the letters |

A hidden passage of a paragraph is a span with `display` set; a paragraph
hidden throughout carries the reason on the block. The span covers what the
group hides, white space included, so that taking it out gives the text
Word shows: `Closing{\v  hidden}.` gives "Closing.", and `Visible {\v
secret} text.` gives "Visible  text.", with the two spaces the file keeps
outside the group (go-fast-core v0.1.26). In a table, a cell that
holds hidden text is a `Table.Display` region. A comment's or footnote's
hidden passages are spans like a paragraph's. `RenderOptions.ExcludeDisplay`
(the command's `-exclude-display`) leaves such text out of Markdown and
plain text.

Not reported, because the file does not declare them: the colour of text
against what is behind it, the size of text (`\fs0` included), where a
shape is placed and what it covers. Colour, size, position and overlap are
not judged. Nor is `\webhidden`, which hides text only in Word's Web Layout
and on web pages, a condition: Word puts it on the page numbers of every
table of contents, which the document shows.

Data the file keeps without showing it has no reason either, and stays
where its provenance puts it: field instructions, and index and
table-of-contents entries (`\xe`, `\tc`, `\tcn`), are `note` blocks of type
`field` after their paragraph, written as Word writes the field
(`XE entry`, `TC entry`), each with `Attrs["stored"] = "field_code"`, so
that Markdown, HTML and text leave them out unless stored data of that kind is
asked for, as go-fast-ooxml does for .docx; tracked deletions are `note` blocks of type
`deletion`, the text being given as if the changes were accepted; document
properties are metadata; the rest is in the stored part.

Characters that display as nothing (zero-width characters, Unicode tag
characters, bidirectional controls, variation selectors) are kept in the
text as the file has them.

The library reports what the file declares about its content; it does not
judge whether text is visible or harmful, and the absence of a reason says
nothing about either. Threat detection is outside this library.

## The stored part

What belongs to the file and is shown on no page goes to the `stored` part,
which carries no reason (the renderers leave it out unless
`RenderOptions.Stored` or `RenderOptions.StoredKinds`, the command's
`-stored[=kinds]`), each block with `Attrs["stored"]`. Field notes in the
body carry `Attrs["stored"] = "field_code"` and are left out the same way.
In the stored part:

| `stored` | What |
|---|---|
| `document_variable` | `\*\docvar {name}{value}`, as `name: value`, with `Attrs["name"]` |
| `custom_property` | `\*\userprops`: `\propname` and `\staticval`, as `name: value` |
| `after_end` | text after the closing brace of the document. The part carries `input.trailing_data`, whose message gives the number of bytes after the brace. White space, NUL bytes and `0x1A` (Ctrl-Z, the DOS end-of-file mark) alone there are not data: they give neither a block nor the warning. Any other byte counts, however few |

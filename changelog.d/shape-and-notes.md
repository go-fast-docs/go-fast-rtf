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

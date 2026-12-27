// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package reader

import (
	"crypto/sha256"
	"strconv"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/metafile"
)

// drawing is a drawing of Windows (WMF, EMF) that the document has read.
type drawing struct {
	// id is the ID of its first picture. RTF holds a picture again at every
	// place that shows it, as a header does in every section; by the ID of
	// the first, the text of equal ones is given once (metafile.Texts).
	id   string
	info *metafile.Info
}

// look is a drawing that an object shows. What there is to say of it is said
// once it is known whether the object's file is read.
type look struct {
	object int // object.id
	drawing
}

// objectFile is what is known of the file of an object that is listed.
type objectFile struct {
	child int  // its number among the children, from 1, as AttrChild
	reads bool // it can be expected to be read (Options.ReadsChild)
}

// drawn reads what p draws, a picture that the file says is a drawing of
// Windows and whose ID is id. Equal pictures are read once.
func (r *reader) drawn(p *pict, id string) drawing {
	sum := sha256.Sum256(p.data)
	d, ok := r.drawings[sum]
	if !ok {
		d.id = id
		// An error says that it is none, or that the context has ended, and
		// the reading with it.
		d.info, _ = metafile.Read(r.ctx, p.data)
		if r.drawings == nil {
			r.drawings = map[[sha256.Size]byte]drawing{}
		}
		r.drawings[sum] = d
	}
	return d
}

// drawnText makes b, which shows the picture p with the given ID, describe
// the drawing d as it is shown (metafile.Info.Place), and returns the note
// with the text that it draws, if it draws any.
func (r *reader) drawnText(d drawing, p *pict, b *gofastcore.Block, id string) []gofastcore.Block {
	if d.info == nil {
		return nil
	}
	if r.obj == nil {
		r.remarks.Add(d.id, d.info)
	} else {
		r.looks = append(r.looks, look{r.obj.id, d})
	}
	note, ok := d.info.Place(&r.marks, b, id, p.cutOff(), 0)
	if !ok {
		return nil
	}
	note.Attrs[gofastcore.AttrPicture] = r.marks.StoredID(d.id)
	if r.obj != nil && !d.info.Icon {
		// Taken out where the object's file is read (linkObjectPictures).
		note.Attrs[objectAttr] = strconv.Itoa(r.obj.id)
	}
	return []gofastcore.Block{note}
}

// pictureText reports whether b is the text drawn in a picture.
func pictureText(b *gofastcore.Block) bool {
	return b.Kind == gofastcore.KindNote && b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText
}

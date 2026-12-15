package steps

import (
	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/work"
)

// open opens a file with its reader and the drawer of the name. A document is read on the pages its drawer lays out,
// so there the drawer comes first; a file of any other format is the reader's to refuse before a drawer is asked for.
func open(name, file string) (read.Reader, draw.Drawer, error) {
	if read.IsDocument(file) {
		return openDocument(name, file)
	}
	r, err := read.Open(file)
	if err != nil {
		return nil, nil, err
	}
	d, err := draw.New(name, file)
	if err != nil {
		r.Close()
		return nil, nil, err
	}
	return r, d, nil
}

func openDocument(name, file string) (read.Reader, draw.Drawer, error) {
	d, err := draw.New(name, file)
	if err != nil {
		return nil, nil, err
	}
	l, ok := d.(read.Layout)
	if !ok {
		named, _ := draw.NameFor(name, file) // the name New made d by
		return nil, nil, refuse("the drawer '%s' does not lay a .docx out on pages; draw it with libreoffice", named)
	}
	r, err := read.OpenDocx(file, l)
	if err != nil {
		return nil, nil, err
	}
	return r, d, nil
}

// openToRead opens a file for a step that draws nothing. Only a document needs the drawer of the name.
func openToRead(name, file string) (read.Reader, error) {
	if read.IsDocument(file) {
		r, _, err := openDocument(name, file)
		return r, err
	}
	return read.Open(file)
}

// openUnchanged is open, once the drawing is the one the folder's pages were made from.
func openUnchanged(name, file string, folder work.Folder) (read.Reader, draw.Drawer, error) {
	r, d, err := open(name, file)
	if err != nil {
		return nil, nil, err
	}
	if err := unchanged(d, file, folder); err != nil {
		r.Close()
		return nil, nil, err
	}
	return r, d, nil
}

// openBuilt opens a file for a step that puts the folder's built pages together. A document's pages are the drawing's
// and move with it, so a document has to be drawn as its pages were, by the drawer the folder's mark names; the
// pages of any other file stay the file's.
func openBuilt(name, file string, folder work.Folder) (read.Reader, draw.Drawer, error) {
	if !read.IsDocument(file) {
		return open(name, file)
	}
	was, kept, err := folder.DrawnSaid()
	if err != nil {
		return nil, nil, err
	}
	if kept {
		name = was.Drawer
	}
	return openUnchanged(name, file, folder)
}

// openBuiltToRead is openBuilt for a step that draws nothing.
func openBuiltToRead(name, file string, folder work.Folder) (read.Reader, error) {
	if read.IsDocument(file) {
		r, _, err := openBuilt(name, file, folder)
		return r, err
	}
	return read.Open(file)
}

// unchanged refuses a folder whose pages were made from another drawing than d makes of the file now. A folder that
// keeps no mark is taken as it is.
func unchanged(d draw.Drawer, file string, folder work.Folder) error {
	was, kept, err := folder.DrawnSaid()
	if err != nil || !kept {
		return err
	}
	now, err := d.Mark(file)
	if err != nil {
		return err
	}
	return sameDrawing(folder, was, now)
}

// drawnNow returns the mark of the drawing d makes of the file now, and whether the folder keeps a mark. A folder
// whose pages were made from another drawing is refused.
func drawnNow(d draw.Drawer, file string, folder work.Folder) (draw.Mark, bool, error) {
	was, kept, err := folder.DrawnSaid()
	if err != nil {
		return draw.Mark{}, false, err
	}
	now, err := d.Mark(file)
	if err != nil {
		return draw.Mark{}, false, err
	}
	if kept {
		return now, true, sameDrawing(folder, was, now)
	}
	return now, false, nil
}

// sameDrawing refuses a drawing other than the one the folder's pages were made from: their pictures, and the
// areas named on them, fit only that one.
func sameDrawing(folder work.Folder, was, now draw.Mark) error {
	switch {
	case was.Drawer != now.Drawer:
		return refuse("the pages of %s were drawn by %s and are now drawn by %s: they fit only the drawing they were made from. Start again from grid, in a new work folder", folder, was.Drawer, now.Drawer)
	case was.Sum != now.Sum:
		return refuse("the pages of %s no longer fit the drawing: %s changed since they were drawn by %s. Start again from grid, in a new work folder", folder, now.Of, now.Drawer)
	}
	return nil
}

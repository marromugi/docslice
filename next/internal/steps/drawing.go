package steps

import (
	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/work"
)

// drawer returns the drawer of the name for the file once the drawing it makes now is the one the folder's pages
// were made from. A folder that keeps no mark was made before marks were kept, and is taken as it is.
func drawer(name, file string, folder work.Folder) (draw.Drawer, error) {
	d, err := draw.New(name, file)
	if err != nil {
		return nil, err
	}
	was, kept, err := folder.DrawnSaid()
	if err != nil || !kept {
		return d, err
	}
	now, err := d.Mark(file)
	if err != nil {
		return nil, err
	}
	return d, sameDrawing(folder, was, now)
}

// keepDrawn keeps the mark of the drawing the folder's pages are made from. A folder whose pages were made from
// another drawing is refused: they and the ones made now would not fit one drawing.
func keepDrawn(d draw.Drawer, file string, folder work.Folder) error {
	now, err := d.Mark(file)
	if err != nil {
		return err
	}
	was, kept, err := folder.DrawnSaid()
	if err != nil {
		return err
	}
	if kept {
		return sameDrawing(folder, was, now)
	}
	return folder.SayDrawn(now)
}

// sameDrawing refuses a drawing other than the one the folder's pages were made from: their pictures, and the
// areas named on them, fit only that one.
func sameDrawing(folder work.Folder, was, now draw.Mark) error {
	switch {
	case was.Drawer != now.Drawer:
		return refuse("the pages of %s were drawn by %s and are now drawn by %s: they fit only the drawing they were made from. Start again from grid, in a new work folder", folder, was.Drawer, now.Drawer)
	case was.Sum != now.Sum:
		return refuse("the pages of %s no longer fit the drawing: %s drawn by %s changed since they were made, as when %s. Start again from grid, in a new work folder", folder, now.Of, now.Drawer, now.When)
	}
	return nil
}

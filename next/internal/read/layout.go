package read

import "github.com/marromugi/docslice/internal/model"

// Layout is a document laid out on pages by whoever draws it. Pages are counted from 1, and every box is in points
// from the page's top left, as Size is.
type Layout interface {
	Pages(path string) (int, error)
	Size(path string, number int) (w, h float64, err error)
	Words(path string, number int) ([]model.BoxText, error) // each word as drawn, in the order the drawing gives them
	Pictures(path string, number int) ([]model.Box, error)  // raster pictures as drawn, cut to the page
}

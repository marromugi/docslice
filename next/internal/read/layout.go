package read

import "github.com/marromugi/docslice/internal/model"

// Layout is a document laid out on pages by whoever draws it. Pages are counted from 1; Size is in points, and every
// box, as a model.Box, in CSS pixels.
type Layout interface {
	Pages(path string) (int, error)
	Size(path string, number int) (w, h float64, err error)
	Words(path string, number int) ([]model.BoxText, error) // each word as drawn, in the order the drawing gives them
	// Pictures are the raster pictures on the page, cut to it. A picture cropped in the file comes at its size before
	// the crop, so its box may hold more than is drawn.
	Pictures(path string, number int) ([]model.Box, error)
}

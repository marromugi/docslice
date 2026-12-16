package model

// Look is how the file says a shape or a cell looks, and where it links to. "" and false are what the file does not
// say of the thing itself; what it takes from a layout or a default is not followed.
type Look struct {
	Fill, Line string // #RRGGBB, or "none", "gradient", "picture", "pattern"
	LineDash   string // the file's name of the dash; "" for a solid line
	Color      string // of all its text
	Colors     []Piece
	Bold       bool // all its text
	Underlined bool
	Links      []Piece // Says is the target; Text is "" for a link of the whole thing
	Align      string  // of a cell, or a shape's first paragraph: left, center, right, …
	Stands     string  // where a text stands in its cell or shape: top, center, bottom; "" when the file does not say
	Size       float64 // of the text, in points; 0 when the file does not say
	Wrap       bool    // of a cell: its text breaks at the cell's width
	Path       string  // the outline of a shape, as an SVG path in its box; "" for a shape whose outline is not known
	Mirror     string  // the SVG transform that flips the outline; "" for none
	Open       bool    // the outline is lines, which nothing fills
	Turn       float64 // how far a shape is turned, in degrees clockwise
	Width      float64 // of its line, in points; 0 when the file does not say
	Cols, Rows int     // of a cell of a table in slides or a document: how many it spans
	Covered    bool    // of a cell of such a table: it lies under one that spans
}

// Piece is a part of a text and what is said of it.
type Piece struct{ Text, Says string }

// Add joins a part to the last when the same is said of both.
func Add(to []Piece, text, says string) []Piece {
	if n := len(to); n > 0 && to[n-1].Says == says {
		to[n-1].Text += text
		return to
	}
	return append(to, Piece{text, says})
}

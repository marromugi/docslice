// Package model holds the types and words every other part speaks in. Nothing here reads a file or draws.
package model

// Box is a place on a page in CSS pixels (96 per inch) from the page's top left.
type Box struct{ X, Y, W, H float64 }

// Point is a spot on a page, in the same units as Box.
type Point struct{ X, Y float64 }

// Right and Bottom are the far edges of the box.
func (b Box) Right() float64  { return b.X + b.W }
func (b Box) Bottom() float64 { return b.Y + b.H }

// Paragraph is one paragraph of text, in the frame that holds it.
type Paragraph struct {
	Frame Box
	Text  string
	Level int
	Owner string // id of the shape that holds it; "" for none, as of a document's running text
	Style string // the name of the style the file gives it; "" when it gives none
	// Drawn is the text as the page shows it, for a paragraph with a line of dots the file only asks for; else "".
	Drawn string
	// Label is the number or the mark of a list the page draws before the text, which the file only asks for; "" for none.
	Label string
	// Guessed: the frame of a body paragraph was worked out from the file, not found on the drawn page.
	Guessed bool
}

// Table is a table as the file has it: rows of cell texts.
type Table struct {
	Box   Box
	Rows  [][]string
	Plain [][]string // as Rows, without the numbers and marks of lists that the page draws; nil when Rows has none
	Looks [][]*Look  // of each cell, as Rows; nil when they were not read
	ID    string
	// Guessed: the box, or that one of the rows or all of a cell is on this page, was worked out from the file, not found on
	// the drawn page.
	Guessed bool
}

// ShapeKind tells a drawn shape from a picture.
type ShapeKind string

const (
	KindShape   ShapeKind = "shape"
	KindPicture ShapeKind = "picture" // a picture, or a frame whose contents are not read: a chart, a diagram
)

// Linked is what Excel calls a linked picture: a picture of a range of cells.
const Linked = "リンクされた図"

// Shape is a shape or picture on a page.
type Shape struct {
	ID        string
	Box       Box
	Kind      ShapeKind
	Text      string
	Geometry  string // the preset's name, "custom", "chart" for a chart of a sheet or a document, or "" when the file names none
	FrameOnly bool   // holds text and draws nothing of its own
	Group     string // id of the outermost group it is in; "" when in none
	Image     string // for a picture: the name of the image file it shows; the same name is the same image
	Crop      *Crop  // for a picture: what is cut off its image; nil when nothing is, or when it was not read
	Chart     string // for a chart: its part of the file; "" for a chartex one
	Plot      *Plot  // for a chart: what it is drawn from; nil when the file does not keep it, or for anything else
	Shows     string // for a linked picture: the range of cells it shows, with its sheet's page number (p2「素材」の $5:$5)
	Turned    *Box   // the box it covers once turned by its rotation; nil when it is not turned
	Tip       *Point // for a callout: where its tail ends; nil for a shape with no tail, or one that ends inside its box
	Stroke    *Line  // the line it draws, for an open freeform or a block arrow; a flow reads it as a line when it holds no text
	Guessed   bool   // the box was worked out from the file, not found on the drawn page
	Look      *Look  // nil when it was not read
}

// Plot is what a chart is drawn from, as the file keeps it.
type Plot struct {
	Title  string
	Axes   []string // the titles of its axes
	Series []Series
}

// Series is one series of a chart.
type Series struct {
	Kind   string // bar, line, pie, ... as the file names it
	Name   string
	Points [][2]string // the category, then the value; for a scatter chart x, then y
}

// Texts are all the words and numbers of the chart.
func (p *Plot) Texts() []string {
	if p == nil {
		return nil
	}
	out, seen := []string{}, map[string]bool{"": true}
	add := func(s string) {
		if !seen[s] {
			out, seen[s] = append(out, s), true
		}
	}
	add(p.Title)
	for _, a := range p.Axes {
		add(a)
	}
	for _, s := range p.Series {
		add(s.Name)
		for _, pt := range s.Points {
			add(pt[0])
			add(pt[1])
		}
	}
	return out
}

// Crop is the part of an image cut off at each side, as a share of its width or height.
type Crop struct{ Left, Top, Right, Bottom float64 }

// Line is a line or connector.
type Line struct {
	ID       string
	Box      Box
	Ends     [2]Point  // start, then end
	Path     []Point   // the points it runs through, start to end
	Connects [2]string // the shape id the file ties each end to; "" for an end it ties to nothing
	Dashed   bool
	Arrow    [2]bool   // whether an arrowhead is drawn at the start, at the end
	Marks    [2]string // "oval" or "diamond" where one is drawn at the start, at the end; these point nowhere
	Color    string    // #RRGGBB; "" when the file does not say or it was not read
	Group    string
	Guessed  bool // its place was worked out from the file, not found on the drawn page
}

// BoxText is a text with the box it is drawn in.
type BoxText struct {
	Box  Box
	Text string
}

// Page is what a reader hands over: one page's contents, each with its place and what the file records of it.
type Page struct {
	Number          int
	Width, Height   float64
	Name            string // a sheet's name
	Paragraphs      []Paragraph
	Tables          []Table
	Shapes          []Shape
	Lines           []Line
	PageNumberBoxes []Box     // frames the file marks as holding the page number
	Backdrop        []Box     // what comes from a layout shared by other pages
	BackdropTexts   []BoxText // the text among it
	Document        bool      // a page of a document: the backdrop is its header and footer, which say nothing of what is below
	Cells           *Cells    // a worksheet: the shapes and lines then lie over these cells
}

// Package marks is how areas and a person's boxes are marked on a page's picture. An area is a thin frame with its
// number in its kind's color, and "?" after the number when a doubt is left on it. A person's box is a thick black
// frame with its letter.
package marks

import (
	"strconv"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
)

// Colors are the colors of the kinds, as HTML writes them.
var Colors = map[string]string{"title": "#DC2626", "text": "#2563EB", "table": "#059669", "form": "#0891B2", "figure": "#9333EA", "flow": "#EA580C",
	"image": "#DB2777", "note": "#CA8A04", "other": "#4B5563"}

var white, person = canvas.Color{255, 255, 255}, canvas.Color{17, 24, 39}

// Color returns the color of a kind; of a word that is no kind, the color of "other".
func Color(kind string) canvas.Color {
	h, ok := Colors[kind]
	if !ok {
		h = Colors["other"]
	}
	var c canvas.Color
	for i := range c {
		v, _ := strconv.ParseUint(h[1+2*i:3+2*i], 16, 8)
		c[i] = uint8(v)
	}
	return c
}

// Area marks an area. box is the area's box padded as it is to be framed.
func Area(c *canvas.Canvas, box model.Box, n int, kind string, doubtful bool) {
	color, name := Color(kind), strconv.Itoa(n)
	if doubtful {
		name += "?"
	}
	c.Frame(box, color, 3, false)
	c.Text(box.X+3, box.Y+3, name, color, 2, &white)
}

// Person marks a box a person drew.
func Person(c *canvas.Canvas, box model.Box, letter string) {
	c.Frame(box, person, 6, false)
	c.Text(box.X+4, box.Y+4, letter, white, 3, &person)
}

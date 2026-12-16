package sheetsvg

import (
	"strings"

	"github.com/marromugi/docslice/internal/ooxml"
)

// Theme is a file's theme colors by name.
type Theme = theme

// ThemeColors reads the theme colors of a part.
func ThemeColors(z *ooxml.Zip, part string) Theme { return themeColors(z, part) }

// DrawingColor is the color a DrawingML element holds, as #RRGGBB.
func DrawingColor(holder *ooxml.Node, th Theme) (string, bool) { return drawingColor(holder, th) }

// SheetColor is the color a SpreadsheetML element gives, as #RRGGBB.
func SheetColor(el *ooxml.Node, th Theme) (string, bool) { return sheetColor(el, th) }

// Outline is the path of a shape in a w by h box as its properties say, the transform that mirrors it, whether it is lines that nothing fills, and whether it is a shape that is known.
func Outline(spPr *ooxml.Node, w, h float64) (d, transform string, open, known bool) {
	if cg := spPr.Child("custGeom"); cg != nil {
		d, known = customPath(cg, w, h), true
	} else {
		pg := spPr.Child("prstGeom")
		prst, _ := pg.Attr("prst")
		var mirrored flip
		d, mirrored, known = presetPath(prst, w, h, adjustments(pg))
		open = openShapes[prst]
		switch mirrored {
		case flipAcross:
			transform = cat("translate(", w, " 0) scale(-1 1)")
		case flipDown:
			transform = cat("translate(0 ", h, ") scale(1 -1)")
		}
	}
	on := func(name string) bool {
		v := spPr.Child("xfrm").AttrOr(name, "0")
		return v == "1" || v == "true"
	}
	if on("flipV") {
		transform = cat("translate(0 ", h, ") scale(1 -1) ") + transform
	}
	if on("flipH") {
		transform = cat("translate(", w, " 0) scale(-1 1) ") + transform
	}
	return d, strings.TrimSpace(transform), open, known
}

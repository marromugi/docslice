package place

import (
	"testing"

	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/model"
)

func TestAParagraphIsMatchedByItsTextAsDrawn(t *testing.T) {
	at := model.Box{X: 10, Y: 10, W: 200, H: 16}
	lines := []line{{0, draw.TextLine{Box: at, Text: "総則 .......... 3"}}}
	para := model.Paragraph{Frame: at, Text: "総則\t3"}
	if out, left := matchParagraphs([]model.Paragraph{para}, lines); len(out) != 0 || len(left) != 1 {
		t.Errorf("by its text alone: matched %+v, left %+v", out, left)
	}
	para.Drawn = "総則..........3"
	if out, left := matchParagraphs([]model.Paragraph{para}, lines); len(out) != 1 || len(left) != 0 {
		t.Errorf("as drawn: matched %+v, left %+v", out, left)
	}
}

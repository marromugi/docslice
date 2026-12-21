package review

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/marromugi/docslice/internal/document"
)

// Note is a footnote of a document.
type Note struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// View is a page's document as the screen shows it.
type View struct {
	Written  bool            `json:"written"` // false leaves the rest but the comments and questions empty
	Mark     string          `json:"mark"`    // tells this document from one written since
	Body     string          `json:"body"`    // the document with its footnotes taken out, each line staying where it is
	Notes    []Note          `json:"notes"`
	Spots    [][]Spot        `json:"spots"`  // for each line, where it comes from
	Places   map[string]Spot `json:"places"` // where each mark of the document and of the comments lies
	Comments []Comment       `json:"comments"`
	Asked    []Question      `json:"questions"`
}

func markOf(text []byte) string {
	sum := sha256.Sum256(text)
	return hex.EncodeToString(sum[:8])
}

// View reads what was written of a page, and what was said of it whether written or not.
func (w Work) View(page int) (View, error) {
	pages, err := w.Pages()
	if err != nil {
		return View{}, err
	}
	data, sources, err := linesOf(w.Document(page))
	if err != nil {
		return View{}, err
	}
	all, err := Comments(w.Document(page))
	if err != nil {
		return View{}, err
	}
	asked, err := Questions(w.Document(page))
	if err != nil {
		return View{}, err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	n := document.ReadNotes(text)
	v := View{Written: data != nil, Body: n.Body, Notes: []Note{}, Spots: [][]Spot{}, Places: map[string]Spot{}, Comments: all, Asked: asked}
	for _, name := range n.Names {
		v.Notes = append(v.Notes, Note{n.At[name], strings.TrimSpace(n.Said[name])})
	}
	if v.Written {
		v.Mark = markOf(data)
	}
	for _, marks := range sources {
		spots := []Spot{}
		for _, m := range marks {
			if s, ok := SpotOf(pages, m); ok {
				spots, v.Places[m] = append(spots, s), s
			}
		}
		v.Spots = append(v.Spots, spots)
	}
	var marks []string // the lines a comment or a question was made on may be gone
	for _, m := range all {
		marks = append(marks, m.Marks...)
	}
	for _, q := range asked {
		marks = append(marks, q.Marks...)
	}
	for _, mark := range marks {
		if s, ok := SpotOf(pages, mark); ok {
			v.Places[mark] = s
		}
	}
	return v, nil
}

// Package doctor says which outside programs are here, and what can be drawn with them.
package doctor

import (
	"errors"
	"os/exec"

	"github.com/marromugi/docslice/internal/draw"
)

// Program is an outside program the drawing needs.
type Program struct {
	Name  string
	Found string // where it is; "" when it is not here
	Want  string
	Use   string
}

// Health says which outside programs are here. Nothing is installed or changed.
type Health struct {
	Programs       []Program
	Slides, Sheets bool  // every program their pictures need is here; for sheets, but for what draws charts and EMF images
	Office         bool  // LibreOffice is here: without it a sheet's EMF images are not drawn, nor its charts where LibreOffice draws them
	Charts         bool  // what the office program chosen draws a sheet's charts with is here
	Documents      bool  // every program a document's pages need is here, and the office program chosen drew a docx
	Docx           error // why a docx cannot be drawn when the programs its PDF and pages need are here; nil otherwise
}

// ErrNoPdftohtml is a docx that cannot be drawn for want of pdftohtml. It is not one of the programs listed, so that
// lacking it does not stop slides and sheets.
var ErrNoPdftohtml = errors.New("pdftohtml (poppler) is not on PATH")

func onPath(tool string) string {
	path, err := exec.LookPath(tool)
	if err != nil {
		return ""
	}
	return path
}

// Look looks for the outside programs the office program chosen needs, and has it draw a docx when every program
// a document needs is here. One that cannot be chosen here is taken for LibreOffice: draw.Office says why it cannot.
func Look() Health {
	soffice, toppm, totext, info, html, browser := onPath("soffice"), onPath("pdftoppm"), onPath("pdftotext"), onPath("pdfinfo"), onPath("pdftohtml"), draw.Browser()
	poppler := toppm != "" && totext != "" && info != ""
	slides, documents := soffice != "", soffice != "" // what makes their PDF is here
	charts, pages := soffice != "", "pictures of slides; pages of documents"
	programs := []Program{{"soffice (LibreOffice)", soffice, "on PATH", "pictures of slides and documents; pictures of a sheet's charts and EMF images"}}
	if office, _ := draw.Office(); office == "microsoft" {
		m := draw.Microsoft{}
		script := onPath("osascript")
		installed := func(app, use string) Program {
			where, err := m.Installed(app)
			if err != nil {
				return Program{app, "", err.Error(), use}
			}
			return Program{app, where, "among the apps installed on this Mac", use}
		}
		deck, doc := installed(draw.PowerPoint, "pictures of slides"), installed(draw.Word, "pictures of documents")
		book := installed(draw.Excel, "pictures of a sheet's charts")
		slides, documents = script != "" && deck.Found != "", script != "" && doc.Found != ""
		charts, pages = script != "" && book.Found != "" && info != "", pages+"; pictures of a sheet's charts"
		programs = []Program{
			{"osascript (macOS)", script, "on PATH", "asking Microsoft Office"},
			deck,
			doc,
			book,
			{"soffice (LibreOffice)", soffice, "on PATH", "pictures of a sheet's EMF images"},
		}
	}
	h := Health{
		Programs: append(programs,
			Program{"pdftoppm (poppler)", toppm, "on PATH", "every picture"},
			Program{"pdftotext (poppler)", totext, "on PATH", "where the drawn text lies"},
			Program{"pdfinfo (poppler)", info, "on PATH", pages},
			Program{"a Chromium browser", browser, "Chrome or Chromium, or DOCSLICE_BROWSER set to its program", "pictures of sheets"},
		),
		Slides: slides && poppler,
		Sheets: toppm != "" && totext != "" && browser != "",
		Office: soffice != "",
		Charts: charts,
	}
	switch {
	case !documents || !poppler:
	case html == "":
		h.Docx = ErrNoPdftohtml
	default:
		h.Docx = draw.DrawsDocx()
	}
	h.Documents = documents && poppler && h.Docx == nil
	return h
}

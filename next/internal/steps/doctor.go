package steps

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
	Slides, Sheets bool  // every program their pictures need is here
	Office         bool  // without it a sheet's charts and EMF images are not drawn
	Documents      bool  // every program a document's pages need is here, and LibreOffice drew a docx
	Docx           error // why a docx cannot be drawn when the programs slides need are here; nil otherwise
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

// Doctor looks for the outside programs, and has LibreOffice draw a docx when every program a document needs is here.
func Doctor() Health {
	office, toppm, totext, info, html, browser := onPath("soffice"), onPath("pdftoppm"), onPath("pdftotext"), onPath("pdfinfo"), onPath("pdftohtml"), draw.Browser()
	h := Health{
		Programs: []Program{
			{"soffice (LibreOffice)", office, "on PATH", "pictures of slides and documents; pictures of a sheet's charts and EMF images"},
			{"pdftoppm (poppler)", toppm, "on PATH", "every picture"},
			{"pdftotext (poppler)", totext, "on PATH", "where the drawn text lies"},
			{"pdfinfo (poppler)", info, "on PATH", "pictures of slides; pages of documents"},
			{"a Chromium browser", browser, "Chrome or Chromium, or DOCSLICE_BROWSER set to its program", "pictures of sheets"},
		},
		Slides: office != "" && toppm != "" && totext != "" && info != "",
		Sheets: toppm != "" && totext != "" && browser != "",
		Office: office != "",
	}
	switch {
	case !h.Slides:
	case html == "":
		h.Docx = ErrNoPdftohtml
	default:
		h.Docx = draw.DrawsDocx()
	}
	h.Documents = h.Slides && h.Docx == nil
	return h
}

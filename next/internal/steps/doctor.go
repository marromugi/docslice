package steps

import (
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
	Docx           error // why LibreOffice could not draw a docx; nil when it did or was not tried for lack of soffice
}

func onPath(tool string) string {
	path, err := exec.LookPath(tool)
	if err != nil {
		return ""
	}
	return path
}

// Doctor looks for the outside programs, and has LibreOffice draw a docx when it is here.
func Doctor() Health {
	office, toppm, totext, info, html, browser := onPath("soffice"), onPath("pdftoppm"), onPath("pdftotext"), onPath("pdfinfo"), onPath("pdftohtml"), draw.Browser()
	h := Health{
		Programs: []Program{
			{"soffice (LibreOffice)", office, "on PATH", "pictures of slides and documents; pictures of a sheet's charts and EMF images"},
			{"pdftoppm (poppler)", toppm, "on PATH", "every picture"},
			{"pdftotext (poppler)", totext, "on PATH", "where the drawn text lies"},
			{"pdfinfo (poppler)", info, "on PATH", "pictures of slides; pages of documents"},
			{"pdftohtml (poppler)", html, "on PATH", "where a document's pictures lie"},
			{"a Chromium browser", browser, "Chrome or Chromium, or DOCSLICE_BROWSER set to its program", "pictures of sheets"},
		},
		Slides: office != "" && toppm != "" && totext != "" && info != "",
		Sheets: toppm != "" && totext != "" && browser != "",
		Office: office != "",
	}
	if office != "" {
		h.Docx = draw.DrawsDocx()
	}
	h.Documents = h.Slides && html != "" && h.Docx == nil
	return h
}

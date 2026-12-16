package main

import (
	"errors"
	"fmt"

	"github.com/marromugi/docslice/internal/doctor"
	"github.com/marromugi/docslice/internal/draw"
)

// missing is a command that said why itself and ends with 1.
type missing struct{}

func (missing) Error() string { return "" }

func sayDoctor() error {
	office, err := draw.Office()
	if err != nil {
		return err
	}
	h := doctor.Look()
	lacking := false
	for _, p := range h.Programs {
		state, found := "ok     ", p.Found
		if found == "" {
			state, found, lacking = "missing", "not found ("+p.Want+")", true
		}
		fmt.Printf("%s  %s: %s  - for %s\n", state, p.Name, found, p.Use)
	}
	ready := map[bool]string{true: "ready", false: "not ready"}
	fmt.Println("slides (.pptx): " + ready[h.Slides])
	sheets := "sheets (.xlsx): " + ready[h.Sheets]
	switch {
	case office != "microsoft" && !h.Office:
		sheets += " (charts and EMF images are not drawn without soffice)"
	case office != "microsoft":
	case !h.Charts && !h.Office:
		sheets += " (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo; EMF images are not drawn without soffice)"
	case !h.Charts:
		sheets += " (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo)"
	case !h.Office:
		sheets += " (EMF images are not drawn without soffice)"
	}
	fmt.Println(sheets)
	documents := "documents (.docx): not ready"
	switch {
	case h.Documents:
		documents = "documents (.docx): ready"
	case errors.Is(h.Docx, draw.ErrNoWriter):
		documents += " (LibreOffice Writer is likely missing: soffice made no PDF of a .docx)"
	case errors.Is(h.Docx, doctor.ErrNoPdftohtml):
		documents += " (pdftohtml (poppler) is not on PATH)"
	case errors.Is(h.Docx, draw.ErrNotTried):
		documents += " (no .docx could be written to try; check that the temporary folder, $TMPDIR, can be written to)"
	case h.Docx != nil && office == "microsoft":
		documents += " (" + h.Docx.Error() + ")"
	case h.Docx != nil:
		documents += " (LibreOffice could not draw a .docx; run `soffice --headless --convert-to pdf` on one to see why)"
	}
	fmt.Println(documents)
	if lacking {
		return missing{}
	}
	return nil
}

// Package draw makes a page's picture. The rest of the program asks a Drawer and does not care which one answers.
package draw

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
)

// TextLine is a line of text as it is drawn on the page.
type TextLine struct {
	Box  model.Box
	Text string
}

// Drawer draws the pages of a file.
type Drawer interface {
	// Picture returns the picture of a whole page, counted from 1.
	Picture(path string, number int) (*canvas.Canvas, error)
	// TextLines returns where each line of text is drawn on the page.
	TextLines(path string, number int) ([]TextLine, error)
	// Undrawn returns how many charts of the page the picture leaves as marked holes.
	Undrawn(path string, number int) (int, error)
	// ChartPicture returns the file of a picture of a page that is a chart and nothing else; "" when there is none.
	ChartPicture(path string, number int) (string, error)
	// Mark returns the mark of the drawing of the file: two drawings with the same mark, by the same docslice,
	// give the same pages.
	Mark(path string) (Mark, error)
}

// Mark tells one drawing of a file from another.
type Mark struct {
	Drawer string // the drawer's name
	Of     string // what Sum is taken of, in words for the person told the drawing changed
	Sum    string
}

// sum is the SHA-256 of data, in hex.
func sum(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

// drawers are the drawers by the names they are asked for.
var drawers = map[string]func() (Drawer, error){
	"libreoffice": func() (Drawer, error) { return NewLibreOffice() },
	"microsoft":   func() (Drawer, error) { return NewMicrosoft() },
	"own":         func() (Drawer, error) { return NewOwn(forSheets()) },
}

// forSheets returns what draws a sheet's charts and its EMF images. The charts are the office program's that
// $DOCSLICE_OFFICE chooses: Excel's, or LibreOffice's where `soffice` is on PATH, else nobody's. The EMF images are
// LibreOffice's where `soffice` is on PATH, else nobody's. An office program that cannot be chosen here is refused
// by NameFor before a drawer is made.
func forSheets() (chart ChartDrawer, emf EMFDrawer) {
	if _, err := exec.LookPath("soffice"); err == nil {
		chart, emf = LibreOffice{}, LibreOffice{}
	}
	if office, _ := Office(); office == "microsoft" {
		chart = Microsoft{}
	}
	return chart, emf
}

// Names are the names a drawer can be asked for by, in the order they are listed.
var Names = []string{"libreoffice", "microsoft", "own"}

// Offices are the names an office program is chosen by.
var Offices = []string{"libreoffice", "microsoft"}

// Office returns the office program $DOCSLICE_OFFICE chooses, LibreOffice when it says nothing, and "" with the
// reason for one that cannot be chosen here. It makes the PDF of slides and of a document, and draws a sheet's
// charts; a sheet's EMF images are forSheets'.
func Office() (string, error) {
	switch name := os.Getenv("DOCSLICE_OFFICE"); name {
	case "":
		return "libreoffice", nil
	case "libreoffice":
		return name, nil
	case "microsoft":
		if err := onAMac("choose LibreOffice here (DOCSLICE_OFFICE=libreoffice)"); err != nil {
			return "", err
		}
		return name, nil
	default:
		return "", fmt.Errorf("DOCSLICE_OFFICE is '%s'; one of: %s", name, strings.Join(Offices, ", "))
	}
}

// NameFor returns the name; for an empty one, the one $DOCSLICE_DRAW says, else the one for the file's format: Own
// for a sheet, since an office program's pages of a sheet do not map to the sheet's cells, and else the office
// program chosen.
func NameFor(name, path string) (string, error) {
	office, err := Office()
	if err != nil {
		return "", err
	}
	if name == "" {
		name = os.Getenv("DOCSLICE_DRAW")
	}
	if name == "" {
		name = office
		if ext := strings.ToLower(filepath.Ext(path)); ext == ".xlsx" || ext == ".xlsm" {
			name = "own"
		}
	}
	return name, nil
}

// New returns the drawer NameFor names.
func New(name, path string) (Drawer, error) {
	name, err := NameFor(name, path)
	if err != nil {
		return nil, err
	}
	make, ok := drawers[name]
	if !ok {
		return nil, fmt.Errorf("unknown drawer '%s'; one of: %s", name, strings.Join(Names, ", "))
	}
	return make()
}

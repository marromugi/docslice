package draw

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// trying is how long LibreOffice is given to draw one line.
var trying = 120 * time.Second

// ErrNoWriter is soffice that turns a docx into nothing, without failing, as it does when LibreOffice has no Writer.
var ErrNoWriter = errors.New("soffice made no PDF of a .docx: LibreOffice Writer is likely missing")

// blankDocx is the parts of a docx with one line of text.
var blankDocx = map[string]string{
	"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
	"_rels/.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
	"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:body><w:p><w:r><w:t>docslice</w:t></w:r></w:p></w:body></w:document>`,
}

// ErrNotTried is a docx that no office program was given, for want of a place to write one.
var ErrNotTried = errors.New("no .docx could be written to try")

// DrawsDocx has the office program chosen make the PDF of a docx of one line, in a folder of its own that is removed
// after, and says why it could not. LibreOffice does it with a profile of its own in that folder.
func DrawsDocx() error {
	name, err := Office()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "docslice-doctor-")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotTried, err)
	}
	defer os.RemoveAll(dir)
	if dir, err = filepath.Abs(dir); err != nil { // soffice hangs on a profile given by a relative path
		return fmt.Errorf("%w: %w", ErrNotTried, err)
	}
	path := filepath.Join(dir, "blank.docx")
	if err := writeZip(path, blankDocx); err != nil {
		return fmt.Errorf("%w: %w", ErrNotTried, err)
	}
	var maker PDFMaker = LibreOffice{profile: filepath.Join(dir, "cache"), limit: trying}
	if name == "microsoft" {
		maker = Microsoft{}
	}
	err = maker.PDF(path, filepath.Join(dir, "blank.pdf"))
	if errors.Is(err, ErrNoPDF) && name == "libreoffice" {
		return ErrNoWriter
	}
	return err
}

// writeZip writes a zip of the parts, by name.
func writeZip(path string, parts map[string]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	z := zip.NewWriter(f)
	for name, data := range parts {
		w, err := z.Create(name)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := w.Write([]byte(data)); err != nil {
			f.Close()
			return err
		}
	}
	if err := z.Close(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

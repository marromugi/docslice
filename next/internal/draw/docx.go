package draw

import (
	"archive/zip"
	"errors"
	"fmt"
	"io/fs"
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

// ErrNotTried is a docx that LibreOffice was never given, for want of a place to write one.
var ErrNotTried = errors.New("no .docx could be written to try")

// DrawsDocx draws a docx of one line with LibreOffice, in a folder of its own that is removed after, and says why
// it could not.
func DrawsDocx() error {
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
	if err := officeWithin(trying, filepath.Join(dir, "cache"), "--convert-to", "pdf", "--outdir", dir, path); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, "blank.pdf")); errors.Is(err, fs.ErrNotExist) {
		return ErrNoWriter
	} else if err != nil {
		return fmt.Errorf("looking for the PDF soffice made of a .docx: %w", err)
	}
	return nil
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

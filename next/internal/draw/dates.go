package draw

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/marromugi/docslice/internal/ooxml"
)

// withDatesKept writes a copy of a docx in which each DATE and TIME field is the text the file keeps for it, and
// reports whether there was one; with none, no copy is written. LibreOffice draws such a field as of the moment it
// draws, so the pages would be others each time they are drawn, and say what the file does not.
func withDatesKept(path, copied string) (bool, error) {
	in, err := zip.OpenReader(path)
	if err != nil {
		return false, fmt.Errorf("%s cannot be read as a .docx: %w", path, err)
	}
	defer in.Close()
	changed := map[*zip.File][]byte{}
	for _, part := range in.File {
		if !strings.HasSuffix(part.Name, ".xml") {
			continue
		}
		was, err := readPart(part)
		if err != nil {
			return false, err
		}
		now, err := datesKept(was)
		if err != nil {
			return false, fmt.Errorf("looking for dates in %s of %s: %w", part.Name, path, err)
		}
		if len(now) != len(was) {
			changed[part] = now
		}
	}
	if len(changed) == 0 {
		return false, nil
	}
	f, err := os.Create(copied)
	if err != nil {
		return false, err
	}
	z := zip.NewWriter(f)
	for _, part := range in.File {
		if now, ok := changed[part]; ok {
			var w io.Writer
			if w, err = z.Create(part.Name); err == nil {
				_, err = w.Write(now)
			}
		} else {
			err = z.Copy(part)
		}
		if err != nil {
			f.Close()
			return false, err
		}
	}
	return true, errors.Join(z.Close(), f.Close())
}

func readPart(part *zip.File) ([]byte, error) {
	r, err := part.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// span is a stretch of a part, in bytes.
type span struct{ from, to int64 }

// dateField is a field being read: its code, and the tags that make it a field.
type dateField struct {
	code   string
	result bool // its code is read: what follows is its text
	tags   []span
}

func (f dateField) isDate() bool {
	words := strings.Fields(f.code)
	return len(words) > 0 && (strings.EqualFold(words[0], "DATE") || strings.EqualFold(words[0], "TIME"))
}

// datesKept returns a part without the tags that make a DATE or TIME a field, so that only its text is left. A field
// in another's code is left as it is: it is not drawn itself.
func datesKept(part []byte) ([]byte, error) {
	if !bytes.Contains(part, []byte("instr")) {
		return part, nil
	}
	var cut []span
	var fields []*dateField // the fldChar fields begun and not ended
	var simple []*dateField // the fldSimple elements begun and not ended
	inCode := func() bool {
		for _, f := range fields {
			if !f.result {
				return true
			}
		}
		return false
	}
	d := xml.NewDecoder(bytes.NewReader(part))
	for {
		from := d.InputOffset()
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Space != ooxml.W {
				continue
			}
			switch t.Name.Local {
			case "fldSimple":
				f := &dateField{code: attrOf(t, "instr")}
				if !inCode() && f.isDate() {
					cut = append(cut, span{from, d.InputOffset()})
				}
				simple = append(simple, f)
			case "fldChar", "instrText":
				var text struct {
					Text string `xml:",chardata"`
				}
				if err := d.DecodeElement(&text, &t); err != nil {
					return nil, err
				}
				kind := attrOf(t, "fldCharType")
				if kind == "begin" {
					fields = append(fields, &dateField{})
				}
				if len(fields) == 0 {
					continue
				}
				f := fields[len(fields)-1]
				f.tags = append(f.tags, span{from, d.InputOffset()})
				switch kind {
				case "separate":
					f.result = true
				case "end":
					if fields = fields[:len(fields)-1]; !inCode() && f.isDate() {
						cut = append(cut, f.tags...)
					}
				case "":
					f.code += text.Text
				}
			}
		case xml.EndElement:
			if t.Name.Space == ooxml.W && t.Name.Local == "fldSimple" {
				f := simple[len(simple)-1]
				if simple = simple[:len(simple)-1]; !inCode() && f.isDate() {
					cut = append(cut, span{from, d.InputOffset()})
				}
			}
		}
	}
	return without(part, cut), nil
}

func attrOf(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Space == ooxml.W && a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// without returns data with the stretches left out; no two of them overlap.
func without(data []byte, cut []span) []byte {
	slices.SortFunc(cut, func(a, b span) int { return cmp.Compare(a.from, b.from) })
	var out []byte
	var at int64
	for _, c := range cut {
		out, at = append(out, data[at:c.from]...), c.to
	}
	return append(out, data[at:]...)
}

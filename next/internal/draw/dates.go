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
	"path/filepath"
	"slices"
	"strings"

	"github.com/marromugi/docslice/internal/ooxml"
)

// withDatesKept writes a copy of a docx in which each DATE and TIME field is the text the file keeps for it, if any, and
// reports whether there was one; with none, no copy is written. LibreOffice draws such a field as of the moment it
// draws, so the pages would be others each time they are drawn, and say what the file does not.
func withDatesKept(path, copied string) (bool, error) {
	return rewritten(path, copied, func(name string, part []byte) ([]byte, error) {
		now, err := datesKept(part)
		if err != nil {
			return nil, fmt.Errorf("looking for dates in %s of %s: %w", name, path, err)
		}
		return now, nil
	})
}

// rewritten writes a copy of an Office file with its XML parts as change gives them, and reports whether any is other
// than it was; with none, no copy is written.
func rewritten(path, copied string, change func(name string, part []byte) ([]byte, error)) (bool, error) {
	in, err := zip.OpenReader(path)
	if err != nil {
		return false, fmt.Errorf("%s cannot be read as a %s: %w", path, strings.ToLower(filepath.Ext(path)), err)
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
		now, err := change(part.Name, was)
		if err != nil {
			return false, err
		}
		if !bytes.Equal(now, was) {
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
		if strings.HasSuffix(part.Name, "/") { // a folder: it can hold bytes, which zip.Writer refuses
			continue
		}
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

// dateField is a field being read: its code, the tags that make it a field, and the text kept for it.
type dateField struct {
	simple bool // a fldSimple: its code is an attribute, and all it holds is its text
	code   string
	result bool // its code is read: what follows is its text
	tags   []span
	texts  []span // the elements of its text, empty ones apart
}

// kept reports whether the field is a DATE or TIME that the file keeps a text for.
func (f dateField) kept() bool {
	name, _, _ := strings.Cut(f.code, `\`) // a switch can follow without a space
	words := strings.Fields(name)
	return len(f.texts) > 0 && len(words) > 0 && (strings.EqualFold(words[0], "DATE") || strings.EqualFold(words[0], "TIME"))
}

// datesKept returns a part without the tags that make a DATE or TIME a field, so that only its text is left. Of one
// in another field's code the text goes too: the other field keeps its own text, and LibreOffice would draw both.
// A date the file keeps no text for stays a field.
func datesKept(part []byte) ([]byte, error) {
	if !bytes.Contains(part, []byte("fldChar")) && !bytes.Contains(part, []byte("fldSimple")) {
		return part, nil
	}
	var cut []span
	var fields []*dateField // begun and not ended, the outer first
	inCode := func() bool { return slices.ContainsFunc(fields, func(f *dateField) bool { return !f.result }) }
	end := func(tag span) {
		f := fields[len(fields)-1]
		fields = fields[:len(fields)-1]
		if f.tags = append(f.tags, tag); !f.kept() {
			return
		}
		cut = append(cut, f.tags...)
		if inCode() {
			cut = append(cut, f.texts...)
		}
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
				fields = append(fields, &dateField{simple: true, code: attrOf(t, "instr"), result: true, tags: []span{{from, d.InputOffset()}}})
			case "fldChar", "instrText", "delInstrText", "t", "delText":
				var held struct {
					Text string `xml:",chardata"`
				}
				if err := d.DecodeElement(&held, &t); err != nil {
					return nil, err
				}
				whole, kind := span{from, d.InputOffset()}, attrOf(t, "fldCharType")
				isCode := t.Name.Local == "instrText" || t.Name.Local == "delInstrText"
				if kind == "begin" {
					fields = append(fields, &dateField{})
				}
				if len(fields) == 0 {
					continue
				}
				f := fields[len(fields)-1]
				switch {
				case kind == "end" && f.simple: // an end with no begin
				case kind == "end":
					end(whole)
				case kind == "" && (f.result || !isCode): // in another field's code, Word writes the text as code too
					if f.result && held.Text != "" {
						f.texts = append(f.texts, whole)
					}
				default:
					f.tags = append(f.tags, whole)
					f.result = f.result || kind == "separate"
					f.code += held.Text
				}
			}
		case xml.EndElement:
			if t.Name.Space == ooxml.W && t.Name.Local == "fldSimple" {
				for !fields[len(fields)-1].simple { // begun in it and not ended
					fields = fields[:len(fields)-1]
				}
				end(span{from, d.InputOffset()})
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

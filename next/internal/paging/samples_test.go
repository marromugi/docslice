package paging

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// TestSamplesJ runs on the docx samples of samples/SOURCES.md's J, which are kept outside git. PAGING_DOCX names the
// folder of the docx files and PAGING_PDF the folder of the PDFs LibreOffice drew of them in the docslice image with
// libreoffice-writer added; it needs pdftotext. Each kind of paragraph must be found whole at least as often as
// spike/docx-match found it.
func TestSamplesJ(t *testing.T) {
	docxDir, pdfDir := os.Getenv("PAGING_DOCX"), os.Getenv("PAGING_PDF")
	if docxDir == "" || pdfDir == "" {
		t.Skip("PAGING_DOCX and PAGING_PDF are not set")
	}
	floor := map[string]map[string]int{
		"j01_mhlw_kaso_hyojun_shiyosho":           {"body": 286, "table": 242, "textbox": 6},
		"j02_mhlw_kokuho_hyojun_shiyosho":         {"body": 635, "table": 202, "textbox": 1},
		"j03_soumu_jumin_hyojun_shiyosho":         {"body": 3405, "table": 638, "textbox": 15},
		"j04_soumu_jumin_hyojun_shiyosho_mikeshi": {"body": 3404, "table": 636, "textbox": 15},
		"j05_bunka_shukyo_hyoshi":                 {"body": 10, "table": 25},
	}
	names := make([]string, 0, len(floor))
	for name := range floor {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			paras, kinds, err := docxParagraphs(filepath.Join(docxDir, name+".docx"))
			if err != nil {
				t.Fatal(err)
			}
			pages, err := pdfWords(filepath.Join(pdfDir, name+".pdf"))
			if err != nil {
				t.Fatal(err)
			}
			found := Find(paras, pages)
			n, whole := map[string]int{}, map[string]int{}
			for i, f := range found {
				if f.Length == 0 {
					continue
				}
				n[kinds[i]]++
				if f.Hits == f.Length {
					whole[kinds[i]]++
				}
			}
			for _, kind := range []string{"body", "table", "textbox", "footnote", "header", "footer"} {
				if n[kind] > 0 {
					t.Logf("%-8s %5d/%d whole", kind, whole[kind], n[kind])
				}
			}
			for kind, want := range floor[name] {
				if whole[kind] < want {
					t.Errorf("%s: %d whole, the spike found %d", kind, whole[kind], want)
				}
			}
		})
	}
}

const wordprocessing = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// docxParagraphs reads the paragraphs of the body, footnotes, headers and footers, as spike/docx-match did, with the
// kind of each: body, table, textbox, footnote, header or footer.
func docxParagraphs(path string) ([]Paragraph, []string, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, nil, err
	}
	defer z.Close()
	var paras []Paragraph
	var kinds []string
	for _, part := range []string{"document", "footnotes", "header", "footer"} {
		for _, f := range z.File {
			if !strings.HasPrefix(f.Name, "word/"+part) || !strings.HasSuffix(f.Name, ".xml") {
				continue
			}
			r, err := f.Open()
			if err != nil {
				return nil, nil, err
			}
			kind := strings.TrimSuffix(part, "s")
			ps, ks, err := parseParts(r, kind)
			r.Close()
			if err != nil {
				return nil, nil, err
			}
			paras, kinds = append(paras, ps...), append(kinds, ks...)
		}
	}
	return paras, kinds, nil
}

func parseParts(r io.Reader, part string) ([]Paragraph, []string, error) {
	d := xml.NewDecoder(r)
	var paras []Paragraph
	var kinds []string
	type open struct {
		kind string
		text strings.Builder
	}
	var stack []*open // a textbox opens a paragraph inside another
	table, box, fallback := 0, 0, 0
	inText := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return paras, kinds, nil
		}
		if err != nil {
			return nil, nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "Fallback" {
				fallback++
			}
			if fallback > 0 {
				continue
			}
			switch t.Name.Local {
			case "tbl":
				table++
			case "txbxContent":
				box++
			case "p":
				if t.Name.Space != wordprocessing {
					continue
				}
				kind := part
				switch {
				case part != "document":
				case box > 0:
					kind = "textbox"
				case table > 0:
					kind = "table"
				default:
					kind = "body"
				}
				stack = append(stack, &open{kind: kind})
			case "t":
				inText = true
			case "tab", "br", "cr":
				if len(stack) > 0 && t.Name.Space == wordprocessing {
					stack[len(stack)-1].text.WriteString(" ")
				}
			}
		case xml.EndElement:
			if t.Name.Local == "Fallback" {
				fallback--
				continue
			}
			if fallback > 0 {
				continue
			}
			switch t.Name.Local {
			case "tbl":
				table--
			case "txbxContent":
				box--
			case "t":
				inText = false
			case "p":
				if t.Name.Space != wordprocessing || len(stack) == 0 {
					continue
				}
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				paras = append(paras, Paragraph{Text: p.text.String(), Float: p.kind != "body" && p.kind != "table"})
				kinds = append(kinds, p.kind)
			}
		case xml.CharData:
			if inText && fallback == 0 && len(stack) > 0 {
				stack[len(stack)-1].text.Write(t)
			}
		}
	}
}

// pdfWords reads each page's words in reading order with pdftotext.
func pdfWords(path string) ([][]model.BoxText, error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return nil, err
	}
	out, err := exec.Command("pdftotext", "-bbox-layout", path, "-").Output()
	if err != nil {
		return nil, err
	}
	var doc struct {
		Pages []struct {
			Words []struct {
				XMin float64 `xml:"xMin,attr"`
				YMin float64 `xml:"yMin,attr"`
				XMax float64 `xml:"xMax,attr"`
				YMax float64 `xml:"yMax,attr"`
				Text string  `xml:",chardata"`
			} `xml:"flow>block>line>word"`
		} `xml:"body>doc>page"`
	}
	d := xml.NewDecoder(strings.NewReader(string(out)))
	d.Strict = false
	d.AutoClose = xml.HTMLAutoClose
	d.Entity = xml.HTMLEntity
	if err := d.Decode(&doc); err != nil {
		return nil, err
	}
	pages := make([][]model.BoxText, len(doc.Pages))
	for i, p := range doc.Pages {
		for _, w := range p.Words {
			pages[i] = append(pages[i], model.BoxText{Box: model.Box{X: w.XMin, Y: w.YMin, W: w.XMax - w.XMin, H: w.YMax - w.YMin}, Text: w.Text})
		}
	}
	return pages, nil
}

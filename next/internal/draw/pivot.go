package draw

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// keptPoint is one value a chart keeps of the cells it shows.
type keptPoint struct {
	At    string `xml:"idx,attr"`
	Value string `xml:"v"`
}

// keptValues are the values a chart keeps of one range. Levels are those of a range of several columns, the last first.
type keptValues struct {
	Count struct {
		Val string `xml:"val,attr"`
	} `xml:"ptCount"`
	Points []keptPoint `xml:"pt"`
	Levels []struct {
		Points []keptPoint `xml:"pt"`
	} `xml:"lvl"`
}

// formula finds what a reference's formula says.
var formula = regexp.MustCompile(`<(?:\w+:)?f(?:\s[^>]*[^/>])?>[^<]*`)

// pivotOnCells returns a chart's part, where it is a pivot chart with its references changed to lead to cells of the
// sheet named, and the rows of that sheet. The cells hold the values the part keeps. Its own references are no use to
// LibreOffice: Excel writes each as the pivot table's first cell. Any other chart, and one that cannot be read, comes
// back as it is.
func pivotOnCells(part []byte, sheet string) (changed, rows string) {
	var out strings.Builder
	cells := map[int]string{}
	var last, copied int
	columns, pivot := 0, false
	d := xml.NewDecoder(bytes.NewReader(part))
	for {
		start := int(d.InputOffset())
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return string(part), ""
		}
		t, ok := tok.(xml.StartElement)
		if !ok || t.Name.Space != ooxml.C {
			continue
		}
		switch t.Name.Local {
		case "pivotSource":
			pivot = true
		case "numRef", "strRef", "multiLvlStrRef":
			var ref struct {
				Numbers *keptValues `xml:"numCache"`
				Texts   *keptValues `xml:"strCache"`
				Levels  *keptValues `xml:"multiLvlStrCache"`
			}
			if d.DecodeElement(&ref, &t) != nil {
				return string(part), ""
			}
			end := int(d.InputOffset())
			if formula.FindIndex(part[start:end]) == nil {
				continue
			}
			var listed [][]keptPoint // by column
			kept := ref.Levels
			switch {
			case ref.Numbers != nil:
				kept, listed = ref.Numbers, [][]keptPoint{ref.Numbers.Points}
			case ref.Texts != nil:
				kept, listed = ref.Texts, [][]keptPoint{ref.Texts.Points}
			case kept != nil:
				for i := len(kept.Levels) - 1; i >= 0; i-- {
					listed = append(listed, kept.Levels[i].Points)
				}
			}
			if len(listed) == 0 {
				continue
			}
			count, err := strconv.Atoi(kept.Count.Val)
			if err != nil || count < 1 || count > model.SheetRows || columns+len(listed) > model.SheetColumns {
				continue
			}
			from := columns
			for _, points := range listed {
				for _, p := range points {
					row, err := strconv.Atoi(p.At)
					if err != nil || row < 0 || row >= count {
						continue
					}
					if cell := cellOf(model.ColName(columns)+strconv.Itoa(row+1), p.Value, ref.Numbers != nil); cell != "" {
						cells[row] += cell
						last = max(last, row)
					}
				}
				columns++
			}
			to := fmt.Sprintf("'%s'!$%s$1:$%s$%d", sheet, model.ColName(from), model.ColName(columns-1), count)
			out.Write(part[copied:start])
			out.WriteString(formula.ReplaceAllStringFunc(string(part[start:end]), func(f string) string { return f[:strings.Index(f, ">")+1] + to }))
			copied = end
		}
	}
	if !pivot {
		return string(part), ""
	}
	out.Write(part[copied:])
	var written strings.Builder
	for row := 0; row <= last; row++ {
		if cells[row] != "" {
			fmt.Fprintf(&written, `<row r="%d">%s</row>`, row+1, cells[row])
		}
	}
	return out.String(), written.String()
}

// cellOf writes a cell. What should be a number and is none, such as #N/A or NaN, is no cell: a chart shows nothing there.
func cellOf(ref, value string, number bool) string {
	if !number {
		return `<c r="` + ref + `" t="inlineStr"><is><t xml:space="preserve">` + html.EscapeString(value) + `</t></is></c>`
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return ""
	}
	return `<c r="` + ref + `"><v>` + strconv.FormatFloat(n, 'g', -1, 64) + `</v></c>`
}

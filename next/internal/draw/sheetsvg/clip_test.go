package sheetsvg_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// cutSheet draws a sheet whose columns are A 70 px, B hidden, H 4 px, and the rest 64 px, with the rows given; style 10 is
// right-aligned and 11 centered.
func cutSheet(t *testing.T, rows, merges string) string {
	t.Helper()
	styles, err := os.ReadFile(filepath.Join("testdata", "sheet", "xl", "styles.xml"))
	if err != nil {
		t.Fatal(err)
	}
	aligned := `<xf numFmtId="0" fontId="0" fillId="0" borderId="0"><alignment horizontal="right"/></xf>` +
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="0"><alignment horizontal="center"/></xf></cellXfs>`
	return render(t, openSheet(t, map[string]string{
		"xl/styles.xml": strings.Replace(string(styles), "</cellXfs>", aligned, 1),
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetFormatPr defaultRowHeight="15"/>` +
			`<cols><col min="1" max="1" width="10"/><col min="2" max="2" width="20" hidden="1"/><col min="8" max="8" width="0.5"/></cols><sheetData>` + rows + `</sheetData>` +
			merges + `</worksheet>`,
	}), nil)
}

// clipOf returns where the text is cut: the x and width of the place around it, or "" when it is not drawn.
func clipOf(t *testing.T, svg, text string) string {
	t.Helper()
	m := regexp.MustCompile(`<svg x="([0-9.]+)" y="[0-9.]+" width="([0-9.]+)"[^>]*>\n(?:<text[^>]*>[^<]*</text>\n)*<text[^>]*>` + regexp.QuoteMeta(text) + `</text>`).FindStringSubmatch(svg)
	if m == nil {
		if strings.Contains(svg, ">"+text+"<") {
			t.Fatalf("%s is drawn uncut", text)
		}
		return ""
	}
	return m[1] + " " + m[2]
}

func str(ref, style, text string) string {
	return `<c r="` + ref + `" t="inlineStr" s="` + style + `"><is><t>` + text + `</t></is></c>`
}

func TestRenderRunsTextOnUntilACellWithAValue(t *testing.T) {
	svg := cutSheet(t,
		`<row r="1">`+str("A1", "0", "runs to the sheet's end")+`</row>`+
			`<row r="2">`+str("A2", "0", "over the hidden and the empty")+str("D2", "0", "x")+`</row>`+
			`<row r="3">`+str("A3", "0", "a")+str("D3", "10", "runs left")+str("F3", "0", "f")+`</row>`+
			`<row r="4">`+str("C4", "0", "c")+str("D4", "11", "runs both ways")+`</row>`+
			`<row r="5">`+str("A5", "0", "held by the hidden")+str("B5", "0", "b")+`</row>`+
			`<row r="6">`+str("A6", "6", "wrapped")+`</row>`+
			`<row r="7">`+str("A7", "0", "merged stays in its cells")+`</row>`, `<mergeCells count="1"><mergeCell ref="A7:C7"/></mergeCells>`)
	for text, want := range map[string]string{
		"runs to the sheet's end":       "0.0 1048458.0",
		"over the hidden and the empty": "0.0 134.0",
		"runs left":                     "70.0 128.0",
		"runs both ways":                "134.0 1048324.0",
		"held by the hidden":            "0.0 70.0",
		"wrapped":                       "0.0 70.0",
		"merged stays in its cells":     "0.0 134.0",
	} {
		if got := clipOf(t, svg, text); got != want {
			t.Errorf("%s is cut at %q, want %q", text, got, want)
		}
	}
}

func TestRenderDrawsNoTextOfAHiddenColumnOrRow(t *testing.T) {
	svg := cutSheet(t, `<row r="1">`+str("B1", "0", "in a hidden column")+`<c r="C1"><v>5</v></c></row>`+
		`<row r="2" hidden="1">`+str("A2", "0", "in a hidden row")+`</row>`, "")
	for _, text := range []string{"in a hidden column", "in a hidden row"} {
		if strings.Contains(svg, text) {
			t.Errorf("%s is drawn", text)
		}
	}
	if !strings.Contains(svg, ">5</text>") {
		t.Error("the shown cell beside them is not drawn")
	}
}

func TestRenderShowsANumberTooWideAsHashes(t *testing.T) {
	svg := cutSheet(t, `<row r="1"><c r="C1"><v>1234567890</v></c><c r="D1"><v>12345678</v></c>`+str("E1", "0", "e")+`<c r="H1"><v>1</v></c></row>`, "")
	for what, want := range map[string]string{
		"ten digits in a column of nine": `text-anchor="end" xml:space="preserve">#######</text>`,
		"eight digits fit":               `text-anchor="end" xml:space="preserve">12345678</text>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("%s: no %s", what, want)
		}
	}
	if strings.Contains(svg, `>1</text>`) {
		t.Error("a digit is drawn in a column narrower than one")
	}
	if got := clipOf(t, svg, "12345678"); got != "0.0 1048458.0" {
		t.Errorf("a number that fits is cut at %q", got)
	}
}

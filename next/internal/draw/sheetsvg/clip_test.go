package sheetsvg_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// cutSheet draws a sheet whose columns are A 70 px, B hidden, G 61 px, H 4 px, and the rest 64 px, with the rows
// given; the workbook's first font is firstSize pt. Style 10 is right-aligned, 11 centered, 12 left, 13 general, 14
// centerContinuous, 15 in the 14 pt font, 16 as #,##0, 17 as 0.0"円", 18 shown as nothing, 19 as #,##0 wrapped, 20 as #,##0 shrunk,
// 21 shrunk and wrapped, 22 with negatives in parentheses, and 23
// as 20 in the other writing of a boolean, 24 as 0.00, 25 shrunk with wrapText="0", 26 with shrinkToFit="0", and 27 as
// #,##0 turned. There is no style 28. The drawing of testdata/sheet makes J the last column drawn.
func cutSheet(t *testing.T, rows, merges, firstSize string) string {
	t.Helper()
	styles, err := os.ReadFile(filepath.Join("testdata", "sheet", "xl", "styles.xml"))
	if err != nil {
		t.Fatal(err)
	}
	aligned := ""
	for _, h := range []string{"right", "center", "left", "general", "centerContinuous"} {
		aligned += `<xf numFmtId="0" fontId="0" fillId="0" borderId="0"><alignment horizontal="` + h + `"/></xf>`
	}
	aligned += `<xf numFmtId="0" fontId="1" fillId="0" borderId="0"/>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"/><xf numFmtId="190" fontId="0" fillId="0" borderId="0"/><xf numFmtId="191" fontId="0" fillId="0" borderId="0"/>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment wrapText="1"/></xf>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment shrinkToFit="1"/></xf>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment shrinkToFit="1" wrapText="1"/></xf>` +
		`<xf numFmtId="192" fontId="0" fillId="0" borderId="0"/>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment shrinkToFit="true"/></xf>` +
		`<xf numFmtId="2" fontId="0" fillId="0" borderId="0"/>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment shrinkToFit="1" wrapText="0"/></xf>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment shrinkToFit="0"/></xf>` +
		`<xf numFmtId="3" fontId="0" fillId="0" borderId="0"><alignment textRotation="90"/></xf></cellXfs>`
	st := strings.Replace(string(styles), "</cellXfs>", aligned, 1)
	st = strings.Replace(st, "</numFmts>", `<numFmt numFmtId="190" formatCode="0.0&quot;円&quot;"/><numFmt numFmtId="191" formatCode=";;;"/><numFmt numFmtId="192" formatCode="0;(0)"/></numFmts>`, 1)
	st = strings.Replace(st, `<sz val="11"/>`, `<sz val="`+firstSize+`"/>`, 1)
	return render(t, openSheet(t, map[string]string{
		"xl/styles.xml": st,
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetFormatPr defaultRowHeight="15"/>` +
			`<cols><col min="1" max="1" width="10"/><col min="2" max="2" width="20" hidden="1"/><col min="7" max="7" width="8.7143"/>` +
			`<col min="8" max="8" width="0.5"/></cols><sheetData>` + rows + `</sheetData>` + merges + `</worksheet>`,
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
	row := func(r string, cells ...string) string {
		return `<row r="` + r + `">` + strings.Join(cells, "") + `</row>`
	}
	svg := cutSheet(t,
		row("1", str("A1", "0", "runs to the sheet's end"))+
			row("2", str("A2", "0", "over the hidden and the empty"), str("D2", "0", "x"))+
			row("3", str("A3", "0", "a"), str("D3", "10", "runs left"), str("F3", "0", "f"))+
			row("4", str("C4", "0", "c"), str("D4", "11", "runs both ways"))+
			row("5", str("A5", "0", "held by the hidden"), str("B5", "0", "b"))+
			row("6", str("A6", "6", "wrapped"))+
			row("7", str("A7", "0", "merged stays in its cells"))+
			row("8", str("A8", "0", "held by the last column"), str("J8", "0", "j"))+
			row("9", str("A9", "0", "over a styled empty cell"), `<c r="C9" s="2"/>`)+
			row("10", str("A10", "0", "held by a formula of nothing"), `<c r="C10" t="str"><f>""</f><v></v></c>`)+
			row("11", str("A11", "0", "held by an empty merged cell"))+
			row("12", str("F12", "10", "held by a covered cell"))+
			row("13", str("D13", "11", "centered runs left too"))+
			row("14", str("A14", "0", "a"), str("C14", "0", "c"), str("F14", "10", "held by the nearest"))+
			row("15", str("A15", "12", "left runs right"))+
			row("16", str("A16", "13", "general runs right"))+
			row("17", str("D17", "14", "continuous runs both ways")),
		`<mergeCells count="3"><mergeCell ref="A7:C7"/><mergeCell ref="C11:D11"/><mergeCell ref="C12:D12"/></mergeCells>`, "11")
	for text, want := range map[string]string{
		"runs to the sheet's end":       "0.0 1048455.0",
		"over the hidden and the empty": "0.0 134.0",
		"runs left":                     "70.0 128.0",
		"runs both ways":                "134.0 1048321.0",
		"held by the hidden":            "0.0 70.0",
		"wrapped":                       "0.0 70.0",
		"merged stays in its cells":     "0.0 134.0",
		"held by the last column":       "0.0 455.0",
		"over a styled empty cell":      "0.0 1048455.0",
		"held by a formula of nothing":  "0.0 70.0",
		"held by an empty merged cell":  "0.0 70.0",
		"held by a covered cell":        "198.0 128.0",
		"centered runs left too":        "0.0 1048455.0",
		"held by the nearest":           "134.0 192.0",
		"left runs right":               "0.0 1048455.0",
		"general runs right":            "0.0 1048455.0",
		"continuous runs both ways":     "0.0 1048455.0",
	} {
		if got := clipOf(t, svg, text); got != want {
			t.Errorf("%s is cut at %q, want %q", text, got, want)
		}
	}
}

func TestRenderDrawsNoTextOfAHiddenColumnOrRow(t *testing.T) {
	svg := cutSheet(t, `<row r="1">`+str("B1", "0", "in a hidden column")+`<c r="C1"><v>5</v></c></row>`+
		`<row r="2" hidden="1">`+str("A2", "0", "in a hidden row")+`</row>`, "", "11")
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
	svg := cutSheet(t, `<row r="1"><c r="C1"><v>1234567890</v></c><c r="D1"><v>12345678</v></c>`+str("E1", "0", "e")+
		`<c r="G1"><v>12345678</v></c><c r="H1"><v>1</v></c></row>`+
		`<row r="2"><c r="C2" s="15"><v>1234567</v></c><c r="G2"><v>123456789</v></c></row>`+
		`<row r="3"><c r="C3" s="8"><v>1234567890</v></c></row>`, "", "11")
	for text, want := range map[string]int{
		">#######<":  1, // ten digits in a column of eight
		">12345678<": 2, // eight digits fit in 64 px, and just fit in 61 px
		">######<":   1, // nine digits in 61 px, as many #s as fit
		">#####<":    1, // a 14 pt font holds fewer digits in 64 px
		">12<":       1, // vertical text is never #s: its first two digits stand in the first line
	} {
		if got := strings.Count(svg, text); got != want {
			t.Errorf("%s is drawn %d times, want %d", text, got, want)
		}
	}
	if strings.Contains(svg, `>1</text>`) {
		t.Error("a digit is drawn in a column narrower than one")
	}
	if got := clipOf(t, svg, "12345678"); got != "0.0 1048455.0" {
		t.Errorf("a number that fits is cut at %q", got)
	}
	if !strings.Contains(cutSheet(t, `<row r="1"><c r="D1"><v>12345678</v></c></row>`, "", "22"), ">12345678<") {
		t.Error("digits are measured against a first font of 11 pt, not the workbook's")
	}
}

func TestRenderShowsNumbersUnderTheirFormats(t *testing.T) {
	svg := cutSheet(t, `<row r="1"><c r="C1" s="16"><v>205349</v></c><c r="D1" s="17"><v>90</v></c><c r="E1"><v>205349</v></c>`+
		`<c r="F1" s="16" t="str"><v>1234</v></c></row>`+
		`<row r="2"><c r="C2" s="16"><v>12345678</v></c><c r="D2" s="19"><v>1234567</v></c><c r="E2" s="16"><v>123456789</v></c><c r="G2" s="17"><v>12345</v></c></row>`+
		`<row r="3">`+str("C3", "0", "held by a number not shown")+`<c r="D3" s="18"><v>77</v></c>`+str("F3", "18", "a text not shown")+`</row>`, "", "11")
	for text, want := range map[string]int{
		">205,349<":          1,
		">90.0円<":            1,
		">205349<":           1,
		">1234<":             1, // a text
		">1,234,567<":        1, // a number is not broken into lines
		">#######<":          2, // eight and nine digits with their commas in 64 px
		">######<":           1, // six digits, a point and a wide character in 61 px
		">77<":               0,
		">a text not shown<": 0, // a format of nothing shows no text either
	} {
		if got := strings.Count(svg, text); got != want {
			t.Errorf("%s is drawn %d times, want %d", text, got, want)
		}
	}
	if got := clipOf(t, svg, "held by a number not shown"); got != "70.0 64.0" {
		t.Errorf("the text beside a number not shown is cut at %q", got)
	}
}

func TestRenderShrinksANumberTooWideWhereTheCellSaysSo(t *testing.T) {
	svg := cutSheet(t, `<row r="1"><c r="C1" s="20"><v>12345678</v></c><c r="D1" s="20"><v>1234</v></c><c r="E1" s="21"><v>123456789</v></c>`+
		`<c r="F1" s="23"><v>12345678</v></c><c r="H1" s="20"><v>7</v></c></row><row r="2"><c r="C2" s="22"><v>-1234567</v></c></row>`, "", "11")
	for text, want := range map[string]int{
		` font-size="13.74" fill="#000000" text-anchor="end" textLength="58.0" lengthAdjust="spacingAndGlyphs" xml:space="preserve">12,345,678</text>`: 2, // 63 px of digits in 59, set to the 58 the text has
		` font-size="14.67" fill="#000000" text-anchor="end" xml:space="preserve">1,234</text>`:                                                        1,
		">#######<":   1, // a cell that wraps does not shrink
		">7<":         0, // no room at all
		">(1234567)<": 1, // a parenthesis is narrower than a digit
	} {
		if got := strings.Count(svg, text); got != want {
			t.Errorf("%s is drawn %d times, want %d", text, got, want)
		}
	}
}

func TestRenderReadsANumbersStyle(t *testing.T) {
	svg := cutSheet(t, `<row r="1"><c r="A1" s="24"><v>90</v></c><c r="C1" s="16" t="n"><v>1234</v></c><c r="D1" s="28"><v>5.5</v></c></row>`+
		`<row r="2"><c r="C2" s="25"><v>12345678</v></c><c r="D2" s="26"><v>123456789</v></c><c r="E2" s="27"><v>1234567890123</v></c>`+
		`<c r="F2" s="16"><v>0</v></c></row>`, "", "11")
	for _, text := range []string{">90.00<", ">1,234<", ">5.5<", `lengthAdjust="spacingAndGlyphs" xml:space="preserve">12,345,678<`, ">#######<", ">1,234,567,890,123<"} {
		if strings.Count(svg, text) != 1 {
			t.Errorf("%s is drawn %d times, want once", text, strings.Count(svg, text))
		}
	}
}

var drawnLine = regexp.MustCompile(`<line x1="([0-9.]+)" y1="([0-9.]+)" x2="([0-9.]+)" y2="([0-9.]+)"[^>]*/>`)

// A merged cell shows the borders at its own edges only, whatever its cells say inside it.
func TestRenderDrawsNoBorderInsideAMergedCell(t *testing.T) {
	var rows string
	for r := 3; r <= 5; r++ {
		rows += `<row r="` + strconv.Itoa(r) + `">`
		for _, col := range "CDE" {
			rows += `<c r="` + string(col) + strconv.Itoa(r) + `" s="6"/>` // a border of its own on each side
		}
		rows += `</row>`
	}
	apart := drawnLine.FindAllStringSubmatch(cutSheet(t, rows, "", "11"), -1)
	merged := drawnLine.FindAllString(cutSheet(t, rows, `<mergeCells count="1"><mergeCell ref="C3:E5"/></mergeCells>`, "11"), -1)
	// C3:E5 runs from x 70 to 262 and from y 40 to 100.
	inside := func(at string, from, to float64) bool {
		v, _ := strconv.ParseFloat(at, 64)
		return v > from && v < to
	}
	var want []string
	for _, l := range apart {
		vertical, horizontal := l[1] == l[3], l[2] == l[4]
		if vertical && inside(l[1], 70, 262) || horizontal && inside(l[2], 40, 100) {
			continue
		}
		want = append(want, l[0])
	}
	if len(want) == len(apart) {
		t.Fatal("the cells drew no border inside the merge")
	}
	if strings.Join(merged, "\n") != strings.Join(want, "\n") {
		t.Errorf("the merged cell draws\n%s\nwant\n%s", strings.Join(merged, "\n"), strings.Join(want, "\n"))
	}
}

package read_test

import (
	"slices"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// conditionalOf returns the conditional formats read of a sheet with the elements after its cells.
func conditionalOf(t *testing.T, after string) []model.Conditional {
	t.Helper()
	sheet := `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"><v>1</v></c></row></sheetData>` + after + `</worksheet>`
	pg, err := openBook(t, map[string]string{"xl/worksheets/sheet1.xml": sheet, "xl/worksheets/_rels/sheet1.xml.rels": ""}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	return pg.Cells.Conditional
}

func TestXlsxReadsTheConditionalFormatsThatChangeHowCellsLook(t *testing.T) {
	older := func(sqref, rules string) string {
		return `<conditionalFormatting sqref="` + sqref + `">` + rules + `</conditionalFormatting>`
	}
	newer := func(sqref, rules string) string {
		if sqref != "" {
			sqref = `<xm:sqref>` + sqref + `</xm:sqref>`
		}
		return `<extLst><ext xmlns:x14="http://schemas.microsoft.com/office/spreadsheetml/2009/9/main" uri="{78C0D931-6437-407d-A8EE-F0AAD7539E65}"><x14:conditionalFormattings>` +
			`<x14:conditionalFormatting xmlns:xm="http://schemas.microsoft.com/office/excel/2006/main">` + rules + sqref + `</x14:conditionalFormatting></x14:conditionalFormattings></ext></extLst>`
	}
	for _, c := range []struct {
		name, after string
		want        []model.Conditional
	}{
		{"none", ``, nil},
		{"what draws in the cell", older("C3:F22", `<cfRule type="colorScale" priority="3"/>`) + older("D3:D24", `<cfRule type="dataBar" priority="2"/><cfRule type="iconSet" priority="1"/>`),
			[]model.Conditional{{Range: "C3:F22", Rule: "colorScale"}, {Range: "D3:D24", Rule: "dataBar"}, {Range: "D3:D24", Rule: "iconSet"}}},
		{"a format to give the cell", older("A3", `<cfRule type="top10" dxfId="0" priority="1" rank="2"/>`), []model.Conditional{{Range: "A3", Rule: "top10"}}},
		{"one that only stops the rules after it", older("B4:B11", `<cfRule type="cellIs" priority="1" stopIfTrue="1"/><cfRule type="iconSet" priority="2"/>`),
			[]model.Conditional{{Range: "B4:B11", Rule: "iconSet"}}},
		{"several ranges", older("A1:A2 C4", `<cfRule type="expression" dxfId="0" priority="1"/>`),
			[]model.Conditional{{Range: "A1:A2", Rule: "expression"}, {Range: "C4", Rule: "expression"}}},
		{"two rules of a kind", older("A1", `<cfRule type="expression" dxfId="0" priority="1"/><cfRule type="expression" dxfId="1" priority="2"/>`),
			[]model.Conditional{{Range: "A1", Rule: "expression"}}},
		{"Excel 2010's alone", newer("E2:E9", `<x14:cfRule type="iconSet" priority="1"/>`), []model.Conditional{{Range: "E2:E9", Rule: "iconSet"}}},
		{"Excel 2010's, with a format and without", newer("E2", `<x14:cfRule type="expression" priority="1"><x14:dxf/></x14:cfRule><x14:cfRule type="cellIs" priority="2"/>`),
			[]model.Conditional{{Range: "E2", Rule: "expression"}}},
		{"two of Excel 2010's rules", newer("E2", `<x14:cfRule type="iconSet"/><x14:cfRule type="dataBar"/>`),
			[]model.Conditional{{Range: "E2", Rule: "iconSet"}, {Range: "E2", Rule: "dataBar"}}},
		{"Excel 2010's beside an older one", older("A1", `<cfRule type="colorScale" priority="2"/>`) + newer("E2", `<x14:cfRule type="iconSet" priority="1"/>`),
			[]model.Conditional{{Range: "A1", Rule: "colorScale"}, {Range: "E2", Rule: "iconSet"}}},
		{"no ranges", `<conditionalFormatting><cfRule type="dataBar" priority="1"/></conditionalFormatting>` + newer("", `<x14:cfRule type="iconSet"/>`), nil},
		{"a rule without a kind", older("A1", `<cfRule priority="1"/>`), nil},
		{"a data bar in both forms", older("D3:D24", `<cfRule type="dataBar" priority="2"/>`) + newer("D3:D24", `<x14:cfRule type="dataBar"/>`),
			[]model.Conditional{{Range: "D3:D24", Rule: "dataBar"}}},
	} {
		if got := conditionalOf(t, c.after); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

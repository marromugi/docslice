package draw

import (
	"reflect"
	"strings"
	"testing"
)

// TestTheDrawingAndTheFactsShowTheSameBranch gives a sheet whose anchor and group each hold an
// mc:AlternateContent, and an anchor whose Choice holds only an ink stroke, which neither reads: the drawing draws,
// and the facts hold, the Choice that holds a shape, else the Fallback.
func TestTheDrawingAndTheFactsShowTheSameBranch(t *testing.T) {
	sp := func(id, text string) string {
		return `<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="` + id + `" name="s"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:xfrm><a:off x="0" y="0"/>` +
			`<a:ext cx="95250" cy="95250"/></a:xfrm><a:prstGeom prst="rect"/><a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill></xdr:spPr>` +
			`<xdr:txBody><a:bodyPr/><a:p><a:r><a:t>` + text + `</a:t></a:r></a:p></xdr:txBody></xdr:sp>`
	}
	drawing := `<xdr:wsDr ` + xdrNS + `>` +
		`<xdr:twoCellAnchor>` + anchorCell("from", 1, 2) + anchorCell("to", 4, 6) +
		`<mc:AlternateContent><mc:Choice Requires="a14">` + sp("3", "チョイス") + `</mc:Choice><mc:Fallback>` + sp("4", "フォールバック") +
		`</mc:Fallback></mc:AlternateContent><xdr:clientData/></xdr:twoCellAnchor>` +
		`<xdr:twoCellAnchor>` + anchorCell("from", 5, 2) + anchorCell("to", 8, 6) +
		`<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="10" name="g"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr><xdr:grpSpPr><a:xfrm><a:off x="0" y="0"/>` +
		`<a:ext cx="95250" cy="95250"/><a:chOff x="0" y="0"/><a:chExt cx="95250" cy="95250"/></a:xfrm></xdr:grpSpPr>` +
		`<mc:AlternateContent><mc:Choice Requires="a14"/><mc:Fallback>` + sp("6", "グループの控え") + `</mc:Fallback></mc:AlternateContent>` +
		`</xdr:grpSp><xdr:clientData/></xdr:twoCellAnchor>` +
		`<xdr:twoCellAnchor>` + anchorCell("from", 1, 8) + anchorCell("to", 4, 12) +
		`<mc:AlternateContent><mc:Choice Requires="xdr14"><xdr:contentPart r:id="rId9"/></mc:Choice><mc:Fallback>` + sp("7", "インクの控え") +
		`</mc:Fallback></mc:AlternateContent><xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`
	svg, page := linkedBook{change: func(parts map[string]string) { parts["xl/drawings/drawing1.xml"] = drawing }}.drawn(t, nil)
	for _, text := range []string{"チョイス", "グループの控え", "インクの控え"} {
		if !strings.Contains(svg, text) {
			t.Errorf("%s is not drawn", text)
		}
	}
	if strings.Contains(svg, "フォールバック") {
		t.Errorf("the Fallback beside a Choice is drawn")
	}
	var texts []string
	for _, s := range page.Shapes {
		texts = append(texts, s.ID+" "+s.Text)
	}
	if !reflect.DeepEqual(texts, []string{"3 チョイス", "6 グループの控え", "7 インクの控え"}) {
		t.Errorf("shapes %q", texts)
	}
}

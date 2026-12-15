package draw

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/read"
)

// chart is LibreOffice's picture of a chart.
type chart struct {
	File  string
	Clear bool // the chart has no fill, so the cells under it show
}

// charts returns LibreOffice's pictures of the workbook's charts by the chart's part of the file, made once for the
// file as it is now. None without LibreOffice or a chart, or when LibreOffice makes no page of it.
func charts(path string) (found map[string]chart, err error) {
	defer ooxml.Caught(&err)
	z, err := ooxml.Open(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	if _, err := exec.LookPath("soffice"); err != nil || !slices.ContainsFunc(z.Names(), func(n string) bool { return strings.HasPrefix(n, "xl/charts/") }) {
		return nil, nil
	}
	kept, err := fileCache(path)
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(kept, "charts")
	list := filepath.Join(folder, "charts.json")
	if data, err := os.ReadFile(list); err == nil {
		return found, json.Unmarshal(data, &found)
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	if found, err = makeCharts(path, z, folder); err != nil || found == nil {
		return nil, err
	}
	data, err := json.Marshal(found)
	if err != nil {
		return nil, err
	}
	return found, os.WriteFile(list, data, 0o644)
}

// makeCharts has LibreOffice draw the charts into the folder. LibreOffice names no chart in what it writes, so it is
// given a copy of the workbook where each chart has a sheet of its own, whose order the page keeps. When the pictures are not as
// many as the charts, which picture is whose is not known, and none is given.
func makeCharts(path string, z *ooxml.Zip, folder string) (map[string]chart, error) {
	changed, parts, err := chartsAlone(path, z)
	if err != nil {
		return nil, err
	}
	cache, err := CacheDir()
	if err != nil {
		return nil, err
	}
	alone := filepath.Join(folder, "charts"+filepath.Ext(path))
	if err := writeCopy(alone, z, changed); err != nil {
		return nil, err
	}
	defer os.Remove(alone)
	office(cache, "--convert-to", "html", "--outdir", folder, alone) // no page made is no chart drawn, seen just below
	text, err := os.ReadFile(filepath.Join(folder, "charts.html"))
	if err != nil {
		return nil, nil
	}
	found := map[string]chart{}
	pictures := webPictures(strings.ToValidUTF8(string(text), ""))
	if len(pictures) != len(parts) {
		return found, nil
	}
	for i, part := range parts {
		found[part] = chart{filepath.Join(folder, pictures[i]), hasNoFill(z, part)}
	}
	return found, nil
}

// hasNoFill reports whether a chart's part says the chart is not filled. One that cannot be read says nothing.
func hasNoFill(z *ooxml.Zip, part string) bool {
	tree, err := func() (n *ooxml.Node, err error) {
		defer ooxml.Caught(&err)
		return z.Tree(part), nil
	}()
	return err == nil && tree.Child("spPr").Child("noFill") != nil
}

// closing finds where the lists of a workbook's sheets and of its relationships end.
var closing = regexp.MustCompile(`</(?:\w+:)?(?:sheets|Relationships)\s*>`)

// overCells are the kinds of relationships of a sheet that lead to what lies over its cells. The others stay in the
// copy: the cells a chart shows can be worked out from a table or a pivot table. One missing here leaves pictures over,
// so the charts stay holes.
var overCells = []string{"drawing", "vmlDrawing", "comments", "control", "ctrlProp", "oleObject", "package", "image"}

// chartsAlone returns the parts to change or add so that nothing lies over the workbook's own sheets and each chart
// lies alone on a sheet after them, and the charts' parts in the order of those sheets. On one sheet, the
// order LibreOffice writes the pictures in hangs on the cells under each chart. The added parts are not in the list of
// types: LibreOffice does not ask for it.
func chartsAlone(path string, z *ooxml.Zip) (changed map[string]string, parts []string, err error) {
	r, err := read.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	const book = "xl/workbook.xml"
	changed = map[string]string{}
	var sheets, links strings.Builder
	rels := z.RelsOf(book)
	for i, s := range z.Tree(book).Find(ooxml.X, "sheets").Kids() {
		id, _ := s.AttrNS(ooxml.R, "id")
		rel, _ := rels.ByID(id)
		var kept strings.Builder
		for _, of := range z.RelsOf(rel.Target) {
			if !slices.Contains(overCells, of.Kind) {
				kept.WriteString(relationship(of.ID, of.Kind, of.Target))
			}
		}
		changed[relsPart(rel.Target)] = relationships(kept.String())
		page, err := r.Page(i + 1)
		if err != nil { // a sheet that cannot be read says so when it is drawn itself
			continue
		}
		for _, sh := range page.Shapes {
			if sh.Chart == "" || !z.Has(sh.Chart) {
				continue
			}
			parts = append(parts, sh.Chart)
			n := strconv.Itoa(len(parts))
			sheet, drawing := "xl/docslice/sheet"+n+".xml", "xl/docslice/drawing"+n+".xml"
			name := "docslice chart " + n
			own, rows := pivotOnCells(z.Read(sh.Chart), name)
			changed[sh.Chart] = own
			changed[sheet] = `<worksheet xmlns="` + ooxml.X + `" xmlns:r="` + ooxml.R + `"><sheetData>` + rows + `</sheetData><drawing r:id="rId1"/></worksheet>`
			changed[relsPart(sheet)] = relationships(relationship("rId1", "drawing", drawing))
			changed[drawing] = fmt.Sprintf(`<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="%s"><xdr:oneCellAnchor>`+
				`<xdr:from><xdr:col>0</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>0</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="%d" cy="%d"/>`+
				`<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="2" name="chart"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm>`+
				`<a:graphic><a:graphicData uri="%s"><c:chart xmlns:c="%[4]s" xmlns:r="%s" r:id="rId1"/></a:graphicData></a:graphic></xdr:graphicFrame><xdr:clientData/></xdr:oneCellAnchor></xdr:wsDr>`,
				ooxml.A, int(max(sh.Box.W, 1)*ooxml.EMU), int(max(sh.Box.H, 1)*ooxml.EMU), ooxml.C, ooxml.R)
			changed[relsPart(drawing)] = relationships(relationship("rId1", "chart", sh.Chart))
			fmt.Fprintf(&sheets, `<sheet xmlns="%s" xmlns:r="%s" name="%s" sheetId="%d" r:id="docslice%s"/>`, ooxml.X, ooxml.R, name, 60000+len(parts), n)
			links.WriteString(relationship("docslice"+n, "worksheet", sheet))
		}
	}
	for part, more := range map[string]string{book: sheets.String(), relsPart(book): links.String()} {
		changed[part] = closing.ReplaceAllStringFunc(string(z.Read(part)), func(end string) string { return more + end })
	}
	return changed, parts, nil
}

// relsPart returns the part that holds a part's relationships.
func relsPart(part string) string {
	i := strings.LastIndex(part, "/") + 1
	return part[:i] + "_rels/" + part[i:] + ".rels"
}

const relationsNS = "http://schemas.openxmlformats.org/package/2006/relationships"

func relationships(inner string) string {
	return `<Relationships xmlns="` + relationsNS + `">` + inner + `</Relationships>`
}

func relationship(id, kind, target string) string {
	return `<Relationship xmlns="` + relationsNS + `" Id="` + html.EscapeString(id) + `" Type="` + ooxml.R + `/` + kind + `" Target="/` + html.EscapeString(target) + `"/>`
}

// writeCopy writes the file anew, with the changed parts in place of its own.
func writeCopy(to string, z *ooxml.Zip, changed map[string]string) error {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	names := z.Names()
	for name := range changed {
		if !z.Has(name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		part, err := w.Create(name)
		if err != nil {
			return err
		}
		data, ok := changed[name]
		if !ok {
			data = string(z.Read(name))
		}
		if _, err := part.Write([]byte(data)); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	return os.WriteFile(to, b.Bytes(), 0o644)
}

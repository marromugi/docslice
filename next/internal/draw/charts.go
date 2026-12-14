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

	"github.com/marromugi/docslice/internal/model"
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
// given a copy of the workbook that makes its pictures come in the order of the charts. When the pictures are not as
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

// hiddenSheet is the mark of a sheet of the workbook that is not shown; LibreOffice leaves such a sheet out.
var hiddenSheet = regexp.MustCompile(`(<(?:\w+:)?sheet\s[^>]*?)\sstate=(?:"[^"]*"|'[^']*')`)

// defaultHidden is the mark of a sheet that hides the rows it does not list.
var defaultHidden = regexp.MustCompile(`(<(?:\w+:)?sheetFormatPr\s[^>]*?)\szeroHeight=(?:"[^"]*"|'[^']*')`)

// chartsAlone returns the parts to change so that the charts are all that lies over the cells and every sheet is
// shown, and the charts' parts in the order LibreOffice then writes their pictures. It writes a picture in its cell
// or after the sheet's table, by what lies under it; with a sheet's charts all at one cell, only the first can be in
// the cell, and the order is the drawing's either way. That cell is one that is shown: in a hidden one none is written. The rows a
// sheet does not list are shown in the copy, as the reader takes them to be. A sheet with no cell shown gives no chart.
func chartsAlone(path string, z *ooxml.Zip) (changed map[string]string, parts []string, err error) {
	r, err := read.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	const book = "xl/workbook.xml"
	changed = map[string]string{book: hiddenSheet.ReplaceAllString(string(z.Read(book)), "$1")}
	rels := z.RelsOf(book)
	for i, s := range z.Tree(book).Find(ooxml.X, "sheets").Kids() {
		id, _ := s.AttrNS(ooxml.R, "id")
		rel, _ := rels.ByID(id)
		of := z.RelsOf(rel.Target)
		at := slices.IndexFunc(of, func(r ooxml.Rel) bool { return r.Kind == "drawing" })
		changed[relsPart(rel.Target)] = relsXML(nil)
		if at < 0 {
			continue
		}
		changed[rel.Target] = defaultHidden.ReplaceAllString(string(z.Read(rel.Target)), "$1")
		drawing := of[at]
		changed[relsPart(rel.Target)] = relsXML([]ooxml.Rel{drawing})
		var its []model.Shape
		row, col := 0, 0
		if page, err := r.Page(i + 1); err == nil { // a sheet that cannot be read says so when it is drawn itself
			for _, sh := range page.Shapes {
				if sh.Chart != "" && z.Has(sh.Chart) {
					its = append(its, sh)
				}
			}
			if page.Cells != nil {
				row, col = firstShown(page.Cells.Ys), firstShown(page.Cells.Xs)
			}
			if row < 0 || col < 0 {
				its = nil
			}
		}
		var xml strings.Builder
		xml.WriteString(`<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="` + ooxml.A + `" xmlns:c="` + ooxml.C + `" xmlns:r="` + ooxml.R + `">`)
		var to []ooxml.Rel
		for k, sh := range its {
			id := "rId" + strconv.Itoa(k+1)
			to = append(to, ooxml.Rel{ID: id, Kind: "chart", Target: sh.Chart})
			parts = append(parts, sh.Chart)
			fmt.Fprintf(&xml, `<xdr:oneCellAnchor><xdr:from><xdr:col>%d</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from><xdr:ext cx="%d" cy="%d"/>`+
				`<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="%d" name="chart %d"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm>`+
				`<a:graphic><a:graphicData uri="%s"><c:chart r:id="%s"/></a:graphicData></a:graphic></xdr:graphicFrame><xdr:clientData/></xdr:oneCellAnchor>`,
				col, row, int(max(sh.Box.W, 1)*ooxml.EMU), int(max(sh.Box.H, 1)*ooxml.EMU), k+2, k+1, ooxml.C, id)
		}
		xml.WriteString(`</xdr:wsDr>`)
		changed[drawing.Target], changed[relsPart(drawing.Target)] = xml.String(), relsXML(to)
	}
	return changed, parts, nil
}

// firstShown returns the first row or column that has a size, by the edges between them; -1 when none has.
func firstShown(edges []float64) int {
	for i := 1; i < len(edges); i++ {
		if edges[i] > edges[i-1] {
			return i - 1
		}
	}
	return -1
}

// relsPart returns the part that holds a part's relationships.
func relsPart(part string) string {
	i := strings.LastIndex(part, "/") + 1
	return part[:i] + "_rels/" + part[i:] + ".rels"
}

func relsXML(rels []ooxml.Rel) string {
	var b strings.Builder
	b.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, r := range rels {
		b.WriteString(`<Relationship Id="` + html.EscapeString(r.ID) + `" Type="` + ooxml.R + `/` + r.Kind + `" Target="/` + html.EscapeString(r.Target) + `"/>`)
	}
	b.WriteString(`</Relationships>`)
	return b.String()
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

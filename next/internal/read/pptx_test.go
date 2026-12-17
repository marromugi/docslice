package read_test

import (
	"errors"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// The expected pages are what the first implementation's reader gives for testdata/slides.

func openSlides(t *testing.T, replace ...map[string]string) read.Reader {
	t.Helper()
	r, err := read.Open(zipDir(t, "slides", ".pptx", replace...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestPptxCountTitlesHidden(t *testing.T) {
	r := openSlides(t)
	if n, err := r.Count(); err != nil || n != 2 {
		t.Errorf("Count() = %d, %v; want 2", n, err)
	}
	if titles, err := r.Titles(); err != nil || titles != nil {
		t.Errorf("Titles() = %v, %v; want nil", titles, err)
	}
	if hidden, err := r.Hidden(); err != nil || len(hidden) != 0 {
		t.Errorf("Hidden() = %v, %v; want none", hidden, err)
	}
}

func TestPptxHiddenSlide(t *testing.T) {
	slide, err := os.ReadFile("testdata/slides/ppt/slides/slide2.xml")
	if err != nil {
		t.Fatal(err)
	}
	r := openSlides(t, map[string]string{"ppt/slides/slide2.xml": strings.Replace(string(slide), "<p:sld ", `<p:sld show="0" `, 1)})
	if hidden, err := r.Hidden(); err != nil || !slices.Equal(hidden, []int{2}) {
		t.Errorf("Hidden() = %v, %v; want [2]", hidden, err)
	}
}

func TestPptxNoPage(t *testing.T) {
	r := openSlides(t)
	for _, n := range []int{0, 3} {
		_, err := r.Page(n)
		var np read.NoPage
		if !errors.As(err, &np) || np != (read.NoPage{Kind: "slide", Number: n, Count: 2}) {
			t.Errorf("Page(%d) error = %v", n, err)
		}
	}
}

func TestPptxImage(t *testing.T) {
	r := openSlides(t)
	data, ok, err := r.Image("image1.png")
	if err != nil || !ok || string(data) != "not really a png" {
		t.Errorf("Image(image1.png) = %q, %v, %v", data, ok, err)
	}
	if _, ok, err := r.Image("missing.png"); ok || err != nil {
		t.Errorf("Image(missing.png) = %v, %v; want none", ok, err)
	}
}

func box(x, y, w, h float64) model.Box { return model.Box{X: x, Y: y, W: w, H: h} }

func pt(x, y float64) model.Point { return model.Point{X: x, Y: y} }

func TestPptxPage(t *testing.T) {
	r := openSlides(t)
	pg, err := r.Page(1)
	if err != nil {
		t.Fatal(err)
	}
	comparePages(t, pg, pageOne())
}

// TestPptxReadsALayoutThroughItsChosenBranch wraps the layout's title placeholder, and a group holding its logo,
// in mc:AlternateContent: slide 1 reads the same as with the layout unwrapped.
func TestPptxReadsALayoutThroughItsChosenBranch(t *testing.T) {
	data, err := os.ReadFile("testdata/slides/ppt/slideLayouts/slideLayout1.xml")
	if err != nil {
		t.Fatal(err)
	}
	layout := string(data)
	title := regexp.MustCompile(`<p:sp><p:nvSpPr><p:cNvPr id="2" name="Title"/>.*?</p:sp>`).FindString(layout)
	logo := regexp.MustCompile(`<p:sp><p:nvSpPr><p:cNvPr id="3" name="Logo"/>.*?</p:sp>`).FindString(layout)
	if title == "" || logo == "" {
		t.Fatal("the layout has no title or logo")
	}
	choice := func(inner string) string {
		return `<mc:AlternateContent><mc:Choice Requires="p14">` + inner + `</mc:Choice><mc:Fallback/></mc:AlternateContent>`
	}
	frame := `<a:off x="9525" y="19050"/><a:ext cx="952500" cy="285750"/>`
	group := `<p:grpSp><p:nvGrpSpPr><p:cNvPr id="6" name="g"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm>` + frame +
		`<a:chOff x="9525" y="19050"/><a:chExt cx="952500" cy="285750"/></a:xfrm></p:grpSpPr>` + choice(logo) + `</p:grpSp>`
	layout = strings.Replace(layout, title, choice(title), 1)
	layout = strings.Replace(layout, logo, choice(group), 1)
	layout = strings.Replace(layout, `<p:sldLayout `, `<p:sldLayout xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" `, 1)
	r, err := read.Open(zipDir(t, "slides", ".pptx", map[string]string{"ppt/slideLayouts/slideLayout1.xml": layout}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	pg, err := r.Page(1)
	if err != nil {
		t.Fatal(err)
	}
	comparePages(t, pg, pageOne())
}

// pageOne is what slide 1 of testdata/slides reads as.
func pageOne() *model.Page {
	title := box(88.0, 38.333333333333336, 1104.0, 139.166719160105) // the layout's, by type
	body := box(88.0, 191.66666666666669, 1104.0, 456.8333858267717) // the master's, by idx
	return &model.Page{
		Number: 1, Width: 1280, Height: 720,
		Paragraphs: []model.Paragraph{
			{Frame: title, Text: "Quarterly  report", Owner: "2"},
			{Frame: body, Text: "Point one", Owner: "3"},
			{Frame: body, Text: "first\nsecond", Level: 1, Owner: "3"},
			{Frame: box(96, 96, 96, 48), Text: "In group", Owner: "11"},
			{Frame: box(0, 600, 300, 40), Text: "Free text", Owner: "50"},
			{Frame: box(400, 600, 200, 40), Text: "Styled", Owner: "51"},
		},
		Tables: []model.Table{{Box: box(0, 400, 400, 80), Rows: [][]string{{"Name (full)", ""}, {"Ann", "42"}}, ID: "20"}},
		Shapes: []model.Shape{
			{ID: "2", Box: title, Kind: model.KindShape, Text: "Quarterly  report", FrameOnly: true},
			{ID: "3", Box: body, Kind: model.KindShape, Text: "Point one\nfirst\nsecond", FrameOnly: true},
			{ID: "11", Box: box(96, 96, 96, 48), Kind: model.KindShape, Text: "In group", Geometry: "rect", Group: "10"},
			{ID: "21", Box: box(500, 400, 300, 200), Kind: model.KindPicture, Geometry: "chart"},
			{ID: "30", Box: box(840, 100, 200, 100), Kind: model.KindPicture, Image: "image1.png",
				Turned: &model.Box{X: 828.3974596215561, Y: 56.698729810778076, W: 223.20508075688775, H: 186.60254037844385}},
			{ID: "50", Box: box(0, 600, 300, 40), Kind: model.KindShape, Text: "Free text", Geometry: "rect", FrameOnly: true},
			{ID: "51", Box: box(400, 600, 200, 40), Kind: model.KindShape, Text: "Styled", Geometry: "roundRect",
				Turned: &model.Box{X: 480, Y: 520, W: 40.000000000000014, H: 200}},
		},
		Lines: []model.Line{
			{ID: "13", Box: box(192, 96, 96, 48), Ends: [2]model.Point{pt(192, 96), pt(288, 144)}, Path: []model.Point{pt(192, 96), pt(288, 144)},
				Connects: [2]string{"11", "5"}, Dashed: true, Arrow: [2]bool{true, false}, Group: "10"},
			{ID: "40", Box: box(1000, 300, 200, 100), Ends: [2]model.Point{pt(1150, 450), pt(1050, 250)},
				Path: []model.Point{pt(1150, 450), pt(1150, 400), pt(1050, 400), pt(1050, 250)}, Arrow: [2]bool{false, true}},
			{ID: "52", Box: box(700, 600, 200, 40), Ends: [2]model.Point{pt(700, 640), pt(900, 600)}, Path: []model.Point{pt(700, 640), pt(900, 600)}},
		},
		PageNumberBoxes: []model.Box{box(904, 667.3333333333334, 288, 38.333333333333336), box(10, 667.3333333333334, 50, 20)},
		Backdrop:        []model.Box{box(1, 2, 100, 30), box(0, 680, 1280, 1), box(10, 0, 1, 10), box(100, 640, 200, 40)},
		BackdropTexts:   []model.BoxText{{Box: box(1, 2, 100, 30), Text: "CompanyLtd"}, {Box: box(110, 640, 100, 40), Text: "Footer"}},
	}
}

func TestPptxPageWithNoLayout(t *testing.T) {
	r := openSlides(t)
	pg, err := r.Page(2)
	if err != nil {
		t.Fatal(err)
	}
	comparePages(t, pg, &model.Page{Number: 2, Width: 1280, Height: 720,
		Shapes: []model.Shape{{ID: "2", Box: box(0, 0, 10, 10), Kind: model.KindShape, Geometry: "ellipse"}}})
}

// comparePages reports each part of a page that differs.
func comparePages(t *testing.T, got, want *model.Page) {
	t.Helper()
	g, w := reflect.ValueOf(got).Elem(), reflect.ValueOf(want).Elem()
	for i := 0; i < g.NumField(); i++ {
		a, b := g.Field(i), w.Field(i)
		if a.Kind() == reflect.Slice && a.Len() == 0 && b.Len() == 0 {
			continue
		}
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			t.Errorf("%s:\n got %+v\nwant %+v", g.Type().Field(i).Name, a.Interface(), b.Interface())
		}
	}
}

// TestPptxReadsTheChosenBranchAndLeavesOutHiddenShapes gives a slide whose shape tree and group each hold an
// mc:AlternateContent and a hidden shape: the facts hold the Choice that holds a shape, else the Fallback, and
// nothing hidden; a hidden shape with no id takes no number.
func TestPptxReadsTheChosenBranchAndLeavesOutHiddenShapes(t *testing.T) {
	sp := func(id, hidden string) string {
		return `<p:sp><p:nvSpPr><p:cNvPr id="` + id + `" name="s"` + hidden + `/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm>` +
			`<a:off x="0" y="0"/><a:ext cx="95250" cy="95250"/></a:xfrm><a:prstGeom prst="rect"/></p:spPr></p:sp>`
	}
	slide := `<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" ` +
		`xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/>` +
		`<p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>` +
		`<mc:AlternateContent><mc:Choice Requires="p14">` + sp("3", "") + `</mc:Choice><mc:Fallback>` + sp("4", "") + `</mc:Fallback></mc:AlternateContent>` +
		sp("5", ` hidden="1"`) + sp("9", ` hidden="true"`) + sp("", ` hidden="1"`) + sp("", "") +
		`<p:grpSp><p:nvGrpSpPr><p:cNvPr id="10" name="g"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm><a:off x="0" y="0"/>` +
		`<a:ext cx="95250" cy="95250"/><a:chOff x="0" y="0"/><a:chExt cx="95250" cy="95250"/></a:xfrm></p:grpSpPr>` +
		`<mc:AlternateContent><mc:Choice Requires="p14"/><mc:Fallback>` + sp("6", "") + `</mc:Fallback></mc:AlternateContent>` +
		sp("7", ` hidden="1"`) + `</p:grpSp>` +
		`<p:grpSp><p:nvGrpSpPr><p:cNvPr id="11" name="h" hidden="1"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm>` +
		`<a:off x="0" y="0"/><a:ext cx="95250" cy="95250"/><a:chOff x="0" y="0"/><a:chExt cx="95250" cy="95250"/></a:xfrm></p:grpSpPr>` +
		sp("8", "") + `</p:grpSp></p:spTree></p:cSld></p:sld>`
	r, err := read.Open(zipDir(t, "slides", ".pptx", map[string]string{"ppt/slides/slide2.xml": slide}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	pg, err := r.Page(2)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range pg.Shapes {
		ids = append(ids, s.ID)
	}
	if !reflect.DeepEqual(ids, []string{"3", "noid-1", "6"}) {
		t.Errorf("shapes %+v, want 3, noid-1 and 6", pg.Shapes)
	}
}

func TestPptxKeepsTheStrokeOfAFreeformAndABlockArrowOnTheShape(t *testing.T) {
	sp := func(id, geometry, xfrm, text string) string {
		body := ""
		if text != "" {
			body = `<p:txBody><a:bodyPr/><a:p><a:r><a:t>` + text + `</a:t></a:r></a:p></p:txBody>`
		}
		return `<p:sp><p:nvSpPr><p:cNvPr id="` + id + `" name="s"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm` + xfrm + `>` +
			`<a:off x="0" y="0"/><a:ext cx="1270000" cy="635000"/></a:xfrm>` + geometry + `</p:spPr>` + body + `</p:sp>`
	}
	free := `<a:custGeom><a:pathLst><a:path w="100" h="50" fill="none"><a:moveTo><a:pt x="0" y="0"/></a:moveTo>` +
		`<a:lnTo><a:pt x="100" y="50"/></a:lnTo></a:path></a:pathLst></a:custGeom>`
	slide := `<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">` +
		`<p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>` +
		sp("3", free, "", "") + sp("4", `<a:prstGeom prst="rightArrow"/>`, ` flipH="1"`, "") + sp("5", `<a:prstGeom prst="rect"/>`, "", "") +
		sp("6", `<a:prstGeom prst="rightArrow"/>`, "", "戻す") + `</p:spTree></p:cSld></p:sld>`
	r, err := read.Open(zipDir(t, "slides", ".pptx", map[string]string{"ppt/slides/slide2.xml": slide}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	pg, err := r.Page(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Lines) != 0 {
		t.Errorf("a freeform or block arrow read as a line of the page: %v", pg.Lines)
	}
	got := map[string]*model.Line{}
	for _, s := range pg.Shapes {
		got[s.ID] = s.Stroke
	}
	w, h := 1270000/9525.0, 635000/9525.0 // the shape's size on the page
	want := map[string][2]model.Point{"3": {{X: 0, Y: 0}, {X: w, Y: h}}, "4": {{X: w, Y: h / 2}, {X: 0, Y: h / 2}}, "6": {{X: 0, Y: h / 2}, {X: w, Y: h / 2}}}
	for id, ends := range want {
		ln := got[id]
		if ln == nil || math.Hypot(ln.Ends[0].X-ends[0].X, ln.Ends[0].Y-ends[0].Y) > 1e-6 || math.Hypot(ln.Ends[1].X-ends[1].X, ln.Ends[1].Y-ends[1].Y) > 1e-6 {
			t.Errorf("shape %s: stroke %+v, want ends %v", id, ln, ends)
		}
	}
	if got["5"] != nil {
		t.Errorf("a rectangle has a stroke: %+v", got["5"])
	}
}

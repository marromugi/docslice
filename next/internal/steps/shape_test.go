package steps

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/place"
	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/work"
)

const (
	shapedAreas = `{"areas": [{"from": "A1", "to": "L2", "kind": "title", "label": "見出し"},
		{"from": "A3", "to": "L8", "kind": "figure", "label": "絵", "reshape": "左の表を先に、\n残りを箇条書きに"}]}`
	shapedOutline = `{"outline": [{"block": "p1-1"}, {"block": "p1-2"}]}`
	// the texts of area 2 of slides.pptx: "Name (full)", "Ann", "42", "Point one", "first\nsecond", "Free text", "Styled"
	goodShape = "| Name (full) | |\n| --- | --- |\n| Ann | 42 |\n\n- **Point one**\n  - first second\n- Free　text\n- Styled\n"
)

// shapedFolder builds page 1 of slides.pptx in the areas given and returns its pieces, with the other files laid.
func shapedFolder(t *testing.T, areas string, files map[string]string) ([]Piece, work.Folder) {
	t.Helper()
	file := testFile(t, "slides.pptx")
	laid := map[string]string{"p1/areas.json": areas, "outline.json": shapedOutline}
	for name, text := range files {
		laid[name] = text
	}
	folder := work.Folder(lay(t, laid, nil))
	r, err := read.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := buildPage(r, plainDrawer{}, file, 1, folder); err != nil {
		t.Fatal(err)
	}
	found, _, err := piecesOf(r, plainDrawer{}, file, folder)
	if err != nil {
		t.Fatal(err)
	}
	return found, folder
}

func kept(t *testing.T, folder work.Folder, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(string(folder), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A shape that holds the area's texts is written in place of the area's text, after the area's picture, with the
// file's white space where the shape wrote its own.
func TestArrangeWritesAnAreaInItsShape(t *testing.T) {
	found, folder := shapedFolder(t, shapedAreas, map[string]string{"p1/shape_2.md": goodShape})
	got, err := arrangePieces(found, folder)
	if err != nil {
		t.Fatal(err)
	}
	want := "<!-- p1-1 -->\n# Quarterly  report\n\nIn group\n\n<!-- p1-2 -->\n![絵](p1/area_2.png)\n\n" + shapedMark + "\n" +
		"| Name (full) |  |\n| --- | --- |\n| Ann | 42 |\n\n- **Point one**\n  - first<br>second\n- Free text\n- Styled\n"
	if doc := kept(t, folder, "arranged.md"); doc != want {
		t.Errorf("arranged.md:\n%s\nwant\n%s", doc, want)
	}
	if len(got.Shaped) != 1 || got.Shaped[0] != "p1-2" || len(got.ShapesNotUsed) != 0 || len(got.PiecesChanged) != 0 {
		t.Errorf("%+v", got)
	}
	if said := kept(t, folder, "arranged.json"); !strings.HasSuffix(said, " \"moved\": 0,\n \"shaped\": [\n  \"p1-2\"\n ],\n \"shapes_not_used\": []\n}") {
		t.Errorf("arranged.json: %s", said)
	}
}

// A shape that is not the area's texts as they are is not used: the document is the one made with no shape, and
// the reason is said.
func TestArrangeDoesNotUseAShapeThatIsNotTheTexts(t *testing.T) {
	plain, plainFolder := shapedFolder(t, shapedAreas, nil)
	if _, err := arrangePieces(plain, plainFolder); err != nil {
		t.Fatal(err)
	}
	asItWas := kept(t, plainFolder, "arranged.md")
	if !strings.HasSuffix(asItWas, "<!-- p1-2 -->\n![絵](p1/area_2.png)\n") {
		t.Fatalf("with no shape: %s", asItWas)
	}
	cases := []struct{ name, file, shape, outline, why string }{
		{"words added", "p1/shape_2.md", goodShape + "- 以上\n", "", "not the area's"},
		{"a character changed", "p1/shape_2.md", strings.Replace(goodShape, "Styled", "Styles", 1), "", "not the area's"},
		{"a text left out", "p1/shape_2.md", strings.Replace(goodShape, "- Styled\n", "", 1), "", "left out"},
		{"a text written twice", "p1/shape_2.md", goodShape + "- Styled\n", "", "written twice"},
		{"a paragraph cut short", "p1/shape_2.md", strings.Replace(goodShape, "first second", "first\n  - second", 1), "", "cut short"},
		{"an area with no comment", "p1/shape_1.md", "# Quarterly report\n\nIn group\n", "", "no comment"},
		{"a piece made a heading", "p1/shape_2.md", goodShape, `{"outline": [{"block": "p1-1"}, {"block": "p1-2", "as": "heading", "level": 2}]}`, "a heading"},
		{"a line break inside a text", "p1/shape_2.md", strings.Replace(goodShape, "Point one", "Point<br>one", 1), "", "a line break"},
		{"a piece there is not", "p1/shape_9.md", "x\n", "", "no piece p1-9"},
	}
	for _, c := range cases {
		files := map[string]string{c.file: c.shape}
		if c.outline != "" {
			files["outline.json"] = c.outline
		}
		found, folder := shapedFolder(t, shapedAreas, files)
		got, err := arrangePieces(found, folder)
		if err != nil {
			t.Fatal(err)
		}
		piece := "p1-" + strings.TrimSuffix(strings.TrimPrefix(c.file, "p1/shape_"), ".md")
		if len(got.Shaped) != 0 || len(got.ShapesNotUsed) != 1 || got.ShapesNotUsed[0].Piece != piece || !strings.Contains(got.ShapesNotUsed[0].Why, c.why) {
			t.Errorf("%s: shaped %v, not used %+v; want %s not used for %q", c.name, got.Shaped, got.ShapesNotUsed, piece, c.why)
		}
		if doc := kept(t, folder, "arranged.md"); doc != asItWas {
			t.Errorf("%s: arranged.md:\n%s\nwant it as with no shape:\n%s", c.name, doc, asItWas)
		}
		if why, err := checkShape(found, folder, piece); c.outline == "" && piece != "p1-9" && (err != nil || !strings.Contains(why, c.why)) {
			t.Errorf("%s: shape check says %q, %v", c.name, why, err)
		}
		if said := kept(t, folder, "arranged.json"); !strings.Contains(said, `"shaped": [],`) || !strings.Contains(said, `"piece": "`+piece+`"`) {
			t.Errorf("%s: arranged.json: %s", c.name, said)
		}
	}
}

// A shape kept for a piece the outline omits is said, and the document is the one with no shape.
func TestArrangeSaysAShapeOfAnOmittedPiece(t *testing.T) {
	outline := `{"outline": [{"block": "p1-1"}], "omit": ["p1-2"]}`
	found, folder := shapedFolder(t, shapedAreas, map[string]string{"p1/shape_2.md": goodShape, "outline.json": outline})
	got, err := arrangePieces(found, folder)
	if err != nil || len(got.Shaped) != 0 || len(got.ShapesNotUsed) != 1 || got.ShapesNotUsed[0] != (ShapeNotUsed{"p1-2", "the outline omits the piece"}) {
		t.Errorf("%+v, %v", got, err)
	}
}

// A heading a shape writes is below the outline's: the levels the outline's entries are checked by stay its own.
func TestAShapeLeavesTheOutlinesLevelsAlone(t *testing.T) {
	outline := `{"outline": [{"heading": "章", "level": 1}, {"heading": "節", "level": 2}, {"block": "p1-2"}, {"heading": "項", "level": 3}, {"block": "p1-1"}]}`
	shape := "### Name (full)\n| Ann | 42 |\n\n- Point one\n- first second\n- Free text\n- Styled\n"
	found, folder := shapedFolder(t, shapedAreas, map[string]string{"p1/shape_2.md": shape, "outline.json": outline})
	got, err := arrangePieces(found, folder)
	if err != nil || len(got.Shaped) != 1 || len(got.Problems) != 0 {
		t.Errorf("%+v, %v", got, err)
	}
}

// A comment changes nothing a command wrote before there were comments: the page, its report, the list of pieces
// and the arranged document are, to the byte, those of the same areas without it.
func TestACommentAloneChangesNoFile(t *testing.T) {
	made := func(areas string) map[string]string {
		found, folder := shapedFolder(t, areas, nil)
		if _, err := arrangePieces(found, folder); err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, name := range []string{"p1/page.md", "p1/doubts.json", "arranged.md", "arranged.json"} {
			out[name] = strings.ReplaceAll(kept(t, folder, name), string(folder), "WORK")
		}
		return out
	}
	with, without := made(shapedAreas), made(strings.Replace(shapedAreas, `, "reshape": "左の表を先に、\n残りを箇条書きに"`, "", 1))
	for name, text := range without {
		if with[name] != text {
			t.Errorf("%s with a comment:\n%s\nwithout:\n%s", name, with[name], text)
		}
	}
	if strings.Contains(without["arranged.json"], "shape") {
		t.Errorf("arranged.json of a folder with no shape: %s", without["arranged.json"])
	}
}

func TestListShapesWritesWhatAShaperReads(t *testing.T) {
	found, folder := shapedFolder(t, shapedAreas, nil)
	got, err := listShapes(found, "slides.pptx", folder)
	if err != nil || got.Pieces != 1 || got.NotShaped != 0 || got.Path != filepath.Join(string(folder), "shapes.md") {
		t.Fatalf("%+v, %v", got, err)
	}
	want := `# slides.pptx の整える領域（1 個）

## p1-2 | figure | 絵

コメント: 左の表を先に、 残りを箇条書きに

領域の絵: p1/area_2.png
ページの絵: p1/page.png
領域の箱と番号の入ったページの絵: p1/areas.png
整形を書くファイル: p1/shape_2.md

文字（1 行が 1 つ。〔〕の中は領域の中で始まる位置で、文字ではない。` + "`<br>`" + ` は文字の中の改行）:

- 〔表の 1 行 1 列〕 Name (full)
- 〔表の 2 行 1 列〕 Ann
- 〔表の 2 行 2 列〕 42
- 〔左から 7% 上から 0%〕 Point one
- 〔左から 7% 上から 0%〕 first<br>second
- 〔左から 0% 上から 77%〕 Free text
- 〔左から 34% 上から 77%〕 Styled

今の書かれ方:

    ![絵](p1/area_2.png)
`
	if text := kept(t, folder, "shapes.md"); text != want {
		t.Errorf("shapes.md:\n%s\nwant\n%s", text, want)
	}
}

// A comment on an area that is not shaped is listed with why, and a shape written for it is not used.
func TestACommentOnWhatIsNotShapedIsListed(t *testing.T) {
	slide, text := &model.Page{}, []place.Text{{Text: "A"}}
	for _, c := range []struct {
		name string
		page *model.Page
		a    area
		why  string
	}{
		{"a document's page", &model.Page{Document: true}, area{reshape: "x", texts: text}, "document"},
		{"no text", slide, area{reshape: "x", texts: []place.Text{{Text: " "}}}, "no text"},
		{"a slide's area with text", slide, area{reshape: "x", texts: text}, ""},
	} {
		if got := shapeAsked(c.page, 1, c.a).Not; (got == "") != (c.why == "") || !strings.Contains(got, c.why) {
			t.Errorf("%s: %q, want %q", c.name, got, c.why)
		}
	}
	folder := work.Folder(lay(t, map[string]string{"p1/shape_2.md": "A"}, nil))
	found := []Piece{{ID: "p1-2", Page: 1, Kind: "flow", Label: "流れ", Text: "x", Shape: &Shape{Asked: "順に", Not: "it is a flow"}}}
	got, err := listShapes(found, "f.pptx", folder)
	if err != nil || got.Pieces != 0 || got.NotShaped != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
	if text := kept(t, folder, "shapes.md"); strings.Count(text, "\n## ") != 0 || !strings.Contains(text, "コメントがあり、整えない領域:\n\n- p1-2 | flow | 流れ | コメント: 順に | 整えない理由: it is a flow\n") {
		t.Errorf("shapes.md: %s", text)
	}
	if why, err := checkShape(found, folder, "p1-2"); err != nil || why != "it is a flow" {
		t.Errorf("shape check: %q, %v", why, err)
	}
}

func TestCheckShapeSaysWhatItChecked(t *testing.T) {
	found, folder := shapedFolder(t, shapedAreas, map[string]string{"p1/shape_2.md": goodShape})
	if why, err := checkShape(found, folder, "p1-2"); err != nil || why != "" {
		t.Errorf("a shape that holds the texts: %q, %v", why, err)
	}
	if why, err := checkShape(found, folder, "p1-1"); err != nil || !strings.Contains(why, "no shape is written at "+filepath.Join(string(folder), "p1", "shape_1.md")) {
		t.Errorf("a piece with no shape: %q, %v", why, err)
	}
	if _, err := checkShape(found, folder, "p9-1"); !errors.As(err, new(Refusal)) {
		t.Errorf("a piece there is not: %v", err)
	}
}

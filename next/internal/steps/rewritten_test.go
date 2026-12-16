package steps

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/work"
)

func TestHeadedAt(t *testing.T) {
	for _, c := range []struct {
		text  string
		level int
		want  string
	}{
		{"# A\n\ntext\n\n## B", 2, "## A\n\ntext\n\n### B"},
		{"### A\n#### B", 1, "# A\n## B"},
		{"# A\n###### B", 3, "### A\n###### B"},
		{"```\n# not one\n```\n# A", 2, "```\n# not one\n```\n## A"},
		{"#hash", 2, "#hash"},
	} {
		if got := headedAt(c.text, c.level); got != c.want {
			t.Errorf("headedAt(%q, %d) = %q, want %q", c.text, c.level, got, c.want)
		}
	}
}

// An outline written before page 1 was changed by hand names the pieces it had; the page stands in their place, once.
func TestArrangePlacesAPageChangedByHandWhole(t *testing.T) {
	for _, c := range []struct{ name, outline, want string }{
		{"where its first piece stood",
			`{"outline": [{"heading": "章", "level": 1}, {"block": "p1-1", "as": "heading", "level": 2}, {"heading": "間", "level": 3}, {"block": "p1-2"}, {"heading": "後", "level": 1}]}`,
			"# 章\n\n<!-- p1-page -->\n## 直した題\n\n![絵](p1/area_2.png)\n\n### 中\n\n# 後\n"},
		{"as it is when its first piece was no heading", `{"outline": [{"block": "p1-1"}, {"block": "p1-2"}]}`, "<!-- p1-page -->\n# 直した題\n\n![絵](p1/area_2.png)\n\n## 中\n"},
		{"by its own id", `{"outline": [{"block": "p1-page", "as": "heading", "level": 1}]}`, "<!-- p1-page -->\n# 直した題\n\n![絵](p1/area_2.png)\n\n## 中\n"},
		{"left out when every piece named was", `{"outline": [], "omit": ["p1-1", "p1-2"]}`, "\n"},
	} {
		_, folder := shapedFolder(t, shapedAreas, map[string]string{"p1/shape_2.md": goodShape})
		writeText(t, filepath.Join(folder.Page(1), work.PageFile), "# 直した題\n\n![絵](area_2.png)\n\n## 中\n")
		writeText(t, filepath.Join(string(folder), "outline.json"), c.outline)
		r, err := read.Open(testFile(t, "slides.pptx"))
		if err != nil {
			t.Fatal(err)
		}
		found, _, err := piecesOf(r, plainDrawer{}, testFile(t, "slides.pptx"), folder)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		done, err := arrangePieces(found, folder)
		if err != nil {
			t.Fatal(err)
		}
		if got := kept(t, folder, "arranged.md"); got != c.want {
			t.Errorf("%s:\n%q\nwant\n%q", c.name, got, c.want)
		}
		if len(done.Problems)+len(done.PiecesChanged)+len(done.NotInTheOutline) > 0 {
			t.Errorf("%s: %+v", c.name, done)
		}
		if len(done.ShapesNotUsed) != 1 || !strings.Contains(done.ShapesNotUsed[0].Why, "changed by hand") {
			t.Errorf("%s: shapes not used %v", c.name, done.ShapesNotUsed)
		}
	}
}

func TestCheckedTellsWhatARewriteLost(t *testing.T) {
	built := "はい申請書を作る\n\n| 部署 | 担当 |\n\n承認する\n\nはい\n\nはい\n"
	got := checked([]string{"はい申請書を作る", "部署", "担当", "承認する", "図の中", "はい", "はい", " "}, built,
		"flowchart TD\n a[申請書を作る]\n a -->|はい| b[承認<br>する]\n c -->|はい| d\n d -->|はい| e\n\n部署\n")
	want := &Checked{Texts: 7, Missing: []Lost{{"担当", 0, 1}}, Cut: []string{"はい申請書を作る"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v\nwant %+v", got, want)
	}
}

// A cell that is gone is missing though another cell's text holds its characters, or two others' side by side do.
func TestCheckedTellsACellFromTheOthersThatHoldItsText(t *testing.T) {
	texts := []string{"10", "100", "5", "50", "2050", "20", "申請承認", "申請", "承認", "1 0", "Purchase order"}
	built := "| 10 | 100 | 5 | 50 |\n| 2050 | 20 |\n| 申請承認 | 申請 | 承認 |\n\nPurchase order\n"
	got := checked(texts, built, "| 100 |\n\n20\n50\n\n| 申請 | 承認 |\n\nPurchase<br>order\n")
	want := []Lost{{"10", 0, 1}, {"5", 0, 1}, {"2050", 0, 1}, {"申請承認", 0, 1}}
	if !reflect.DeepEqual(got.Missing, want) || len(got.Cut) > 0 {
		t.Errorf("%+v\nwant missing %+v", got, want)
	}
}

// Outside a table a bar is a text's own, and a picture's file name is no text.
func TestCheckedReadsBarsAndPicturesOutsideATable(t *testing.T) {
	texts := []string{"件数 | 一覧", "if a || b", "x|y", "2", "7"}
	built := "# 件数 | 一覧\n\nif a || b\n\n![図](area_2.png)\n\n| x\\|y | 2 | 7 |\n"
	if got := checked(texts, built, built); len(got.Missing)+len(got.Cut) > 0 {
		t.Errorf("the page build wrote: %+v", got)
	}
	got := checked(texts, built, "![図](area_2.png)\n![7 の図](words_1_A.png)\n")
	if want := []Lost{{"件数 | 一覧", 0, 1}, {"if a || b", 0, 1}, {"x|y", 0, 1}, {"2", 0, 1}}; !reflect.DeepEqual(got.Missing, want) {
		t.Errorf("%+v\nwant missing %+v", got, want)
	}
}

// What a draft may be made of: the file's texts, whole or in part, page.md before it, and what the person wrote.
func TestUnfoundedTellsTextsOfNoSource(t *testing.T) {
	src := sourcesOf([]string{"申請書を作る", "承認する", "Rich text", "昭和62年8月11日", "2,280 円", "10", "100", "部署\n担当", "A & B", "平", "成", "x|y", "https://example.com/a", "申請(任意)", "\"はい\"", "1. 目的"},
		"見出しは「担当者」にして", "前の行")
	for draft, want := range map[string][]string{
		"# 申請書を作る\n\n- **承認する**\n1. 申請書\n> 前の行\n":                                 nil,
		"| 担当者 | 10 | 100 |\n|---|---|---|\n| 部署<br>担当 | x\\|y |  |\n":            nil,
		"申請書を作る：承認する、10\n申請書を作る承認する\n":                                            nil,
		"<table>\n<tr><td rowspan=\"2\">A &amp; B<td>部署\n</table>\n":              nil,
		"![図](area_1.png)\n![承認する](words_1_A.png)\n[承認する](https://example.com/a)": nil,
		"申請(任意)\n1. 目的\n\n---\n<!-- p1 -->\n承認する[^1]\n":                           nil,
		"Rich test\n":                   {"Rich test"},
		"昭和67年8月11日\n":                  {"昭和67年8月11日"},
		"| 2,230 円 | 100 |\n":           {"2,230"},
		"00\n":                          {"00"},
		"平成\n":                          {"平成"},
		"承認する：山田部長\n":                   {"山田部長"},
		"![山の図](area_1.png)\n":          {"山の図"},
		"[承認する](https://example.org)\n": {"example.org"},
		"```mermaid\nflowchart TD\n  a[\"申請書を作る\"] -->|\"”はい”\"| b{承認する}\n  subgraph s [部署]\n  a --> b\n  end\n  classDef x fill:#fff\n```\n": nil,
		"```mermaid\nflowchart TD\n  a[申請書を作ろ] -->|いいえ| b(承認する)\n  b -- no --> c\n  承認\n  subgraph 部門\n  end\n```\n":                          {"いいえ", "申請書を作ろ", "no", "部門", "c"},
	} {
		var got []string
		for _, u := range src.unfounded(draft) {
			got = append(got, u.Text)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %q, want %q", draft, got, want)
		}
	}
	if got := src.unfounded("昭和67年8月11日"); got[0].Near != "昭和62年8月11日" {
		t.Errorf("near %q", got[0].Near)
	}
	if got := src.unfounded("山田部長"); got[0].Near != "" {
		t.Errorf("near %q", got[0].Near)
	}
}

// Every page build writes can be sent back as its own draft, and holds the file's texts alone.
func TestCheckPageTakesTheDraft(t *testing.T) {
	file, folder := builtSheet(t)
	if err := os.Remove(filepath.Join(folder.Page(1), work.AreasFile)); err != nil { // check does not read it
		t.Fatal(err)
	}
	page, draft := filepath.Join(folder.Page(1), work.PageFile), filepath.Join(folder.Page(1), work.DraftFile)
	writeText(t, draft, "見出し\n")
	c, err := CheckPage(file, folder, "", 1, 0)
	if err != nil || len(c.Missing) == 0 || c.Taken || len(c.Unfounded) > 0 {
		t.Errorf("a page that holds one text: %+v %v", c, err)
	}
	taking(t, file, folder, `[{"page": 1, "said": "一"}]`)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(draft, old, old); err != nil {
		t.Fatal(err)
	}
	was := readText(t, page)
	if _, err := CheckPage(file, folder, "", 1, 1); err == nil || !strings.Contains(err.Error(), "was changed after") || readText(t, page) != was {
		t.Errorf("a draft older than page.md: %v", err)
	}
	writeText(t, draft, "見出し\n")
	if c, err = CheckPage(file, folder, "", 1, 1); err != nil || !c.Taken || readText(t, page) != "見出し\n" || exists(draft) {
		t.Errorf("taken: %+v %v", c, err)
	}
}

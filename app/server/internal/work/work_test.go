package work

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// testdata holds doubts.json files the CLI wrote, built with LibreOffice drawing:
//   - sheet.json: page 1 of next/internal/steps/testdata/book.xlsx, one area (A1:A2), built after PR #71
//   - before-lines.json: the same page built by the CLI at e160cc9, before PR #71
//   - chart.json: page 3 of book.xlsx, a sheet that is a chart and nothing else
//   - slide.json: page 2 of a sample deck, with a flow question

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// write writes each file, by its path under dir, making its folders.
func write(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	for p, b := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func open(t *testing.T, dir string) *Folder {
	t.Helper()
	f, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestPagesListsThePageFoldersInNumberOrder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{
		"events.jsonl":            nil,
		"p10/grid.png":            nil,
		"p2/doubts.json":          fixture(t, "sheet.json"),
		"p3/doubts.json":          fixture(t, "chart.json"),
		"p1/facts.md":             nil,
		"p0/doubts.json":          fixture(t, "sheet.json"),
		"p01/doubts.json":         fixture(t, "sheet.json"),
		"px/doubts.json":          fixture(t, "sheet.json"),
		"P4/doubts.json":          fixture(t, "sheet.json"),
		"p5.bak/grid.png":         nil,
		"p99999999999999999999/x": nil,
		"p8/doubts.json":          {}, // as while build writes it again
	})
	write(t, dir, map[string][]byte{"p6": []byte("a file, not a folder")})
	if err := os.Symlink("p2", filepath.Join(dir, "p7")); err != nil {
		t.Fatal(err)
	}
	f := open(t, dir)
	got, err := f.Pages()
	if err != nil {
		t.Fatal(err)
	}
	want := []Page{{N: 1}, {N: 2, Built: true, Doubts: 2}, {N: 3, Built: true, ChartOnly: true, Doubts: 1},
		{N: 7, Built: true, Doubts: 2}, {N: 8, Built: true, Unreadable: true}, {N: 10}}
	for _, p := range want {
		if _, err := f.Page(p.N); err != nil && !(p.Unreadable && errors.Is(err, ErrMalformed)) {
			t.Errorf("Page(%d) of a listed page: %v", p.N, err)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Pages = %+v, want %+v", got, want)
	}
}

func TestPagesOfAnEmptyFolderIsEmpty(t *testing.T) {
	got, err := open(t, t.TempDir()).Pages()
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("Pages = %#v, %v; want an empty list", got, err)
	}
}

func TestPageReadsWhatBuildWrote(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/doubts.json": fixture(t, "sheet.json"), "p1/page.md": []byte("見出し\n"), "p1/page.png": []byte("png")})
	got, err := open(t, dir).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Picture || got.Markdown == nil || *got.Markdown != "見出し\n" || got.Report == nil {
		t.Fatalf("Page = %+v, want a picture, page.md and a report", got)
	}
	r := got.Report
	if r.Size == nil || *r.Size != [2]float64{637.5, 411} {
		t.Errorf("Size = %v, want [637.5 411]", r.Size)
	}
	wantAreas := []Area{{N: 1, Kind: "text", Label: "見出し", Box: &[4]float64{0, 0, 70, 60}, Lines: &[2]int{1, 3}}}
	if !reflect.DeepEqual(r.Areas, wantAreas) {
		t.Errorf("Areas = %+v, want %+v", r.Areas, wantAreas)
	}
	wantLines := []Lines{{"note1", 5, 5}, {"note2", 7, 8}, {"note3", 10, 10}, {"loose", 12, 16}}
	if !reflect.DeepEqual(r.InNoArea, wantLines) {
		t.Errorf("InNoArea = %+v, want %+v", r.InNoArea, wantLines)
	}
	wantDoubts := []Doubt{
		{ID: "charts", What: "グラフを絵にできなかった", Areas: []int{}, Choices: []string{"accept"}},
		{ID: "loose", What: "橙の枠のものは、緑の枠のどの領域にも入っていません。どうしますか", Areas: []int{}, Choices: []string{"accept", "into", "omit"}},
	}
	if !reflect.DeepEqual(r.Doubts, wantDoubts) {
		t.Errorf("Doubts = %+v, want %+v", r.Doubts, wantDoubts)
	}
}

// Only an area build read as a flow takes a reply on a flow; a flow_N.json left from an area of another kind says nothing.
func TestPageSaysWhichFlowsWereRead(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{
		"p1/doubts.json": []byte(`{"size":[10,10],"areas":[{"n":1,"kind":"flow","label":"","box":null},{"n":2,"kind":"flow","label":"","box":null},{"n":3,"kind":"table","label":"","box":null}],"doubts":[]}`),
		"p1/flow_1.json": []byte("{}"),
		"p1/flow_3.json": []byte("{}"),
	})
	got, err := open(t, dir).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	flows := []bool{}
	for _, a := range got.Report.Areas {
		flows = append(flows, a.Flow)
	}
	if want := []bool{true, false, false}; !reflect.DeepEqual(flows, want) {
		t.Errorf("Flow of the areas = %v, want %v", flows, want)
	}
}

func TestPageReadsAFlowQuestion(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p2/doubts.json": fixture(t, "slide.json")})
	got, err := open(t, dir).Page(2)
	if err != nil {
		t.Fatal(err)
	}
	d := got.Report.Doubts[0]
	if d.ID != "flow-2-n2" || d.Within == nil || *d.Within != 2 || len(d.Options) != 3 || d.Options[1] != (Option{"線 B のラベル = 2「開始」、線 C のラベル = 1「請求」", "B=2 C=1"}) ||
		d.Write == nil || *d.Write == "" || !reflect.DeepEqual(d.Choices, []string{"accept", "set", "all"}) {
		t.Errorf("Doubts[0] = %+v, want the flow question with its within, options and write", d)
	}
	if len(got.Report.Areas) != 3 || got.Report.InNoArea == nil || len(got.Report.InNoArea) != 0 {
		t.Errorf("Areas = %+v, InNoArea = %#v; want 3 areas and no lines in no area", got.Report.Areas, got.Report.InNoArea)
	}
}

func TestPageReadsANote(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/doubts.json": []byte(`{"doubts": [{"id": "loose", "what": "w", "areas": [2], "choices": ["accept"], "note": "見た"}], "areas": [], "size": [1, 2], "page_md_lines_in_no_area": {}}`)})
	got, err := open(t, dir).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if d := got.Report.Doubts[0]; d.Note == nil || *d.Note != "見た" || !reflect.DeepEqual(d.Areas, []int{2}) || d.Options != nil {
		t.Errorf("Doubts[0] = %+v, want its note and areas, and no options", d)
	}
}

// An area areas.json or an answer leaves out is read as omitted; one build wrote before it said so is not.
func TestPageReadsWhichAreasAreOmitted(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/doubts.json": []byte(`{"doubts": [], "size": [1, 2], "areas": [
		{"n": 1, "kind": "text", "label": "l", "box": [0, 0, 1, 1], "omitted": true},
		{"n": 2, "kind": "text", "label": "l", "box": [0, 1, 1, 1], "omitted": false},
		{"n": 3, "kind": "text", "label": "l", "box": [0, 1, 1, 1]}]}`)})
	got, err := open(t, dir).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	var omitted []bool
	for _, a := range got.Report.Areas {
		omitted = append(omitted, a.Omitted)
	}
	if want := []bool{true, false, false}; !slices.Equal(omitted, want) {
		t.Errorf("areas omitted %v, want %v", omitted, want)
	}
}

func TestPageReadsMissingListsAsEmpty(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/doubts.json": []byte(`{"doubts": [{"id": "a", "what": "w", "options": []}], "areas": [{"n": 1, "kind": "text", "label": "l", "box": null, "page_md_lines": null}], "size": [1, 2], "page_md_lines_in_no_area": null}`)})
	got, err := open(t, dir).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	d := got.Report.Doubts[0]
	if d.Areas == nil || len(d.Areas) != 0 || d.Choices == nil || len(d.Choices) != 0 || d.Options == nil || len(d.Options) != 0 {
		t.Errorf("Doubts[0] = %#v, want empty areas, choices and options, not nil", d)
	}
	if a := got.Report.Areas[0]; a.Box != nil || a.Lines != nil || got.Report.InNoArea != nil {
		t.Errorf("report = %+v, want no box, no lines and no lines in no area", got.Report)
	}
	write(t, dir, map[string][]byte{"p2/doubts.json": []byte(`{"doubts": []}`)})
	if got, err := open(t, dir).Page(2); err != nil || got.Report.Doubts == nil {
		t.Errorf("Page(2) = %+v, %v; want empty doubts, not nil", got, err)
	}
}

func TestPageBuiltBeforeTheLinesWereKeptHasNone(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/doubts.json": fixture(t, "before-lines.json")})
	got, err := open(t, dir).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Picture || got.Report.InNoArea != nil || len(got.Report.Areas) != 1 || got.Report.Areas[0].Lines != nil {
		t.Errorf("Page = %+v, report %+v; want no picture, and no lines anywhere", got, got.Report)
	}
}

func TestPageOfAChartHasNoAreasAndNoSize(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p3/doubts.json": fixture(t, "chart.json"), "p3/page.md": []byte("x\n")})
	got, err := open(t, dir).Page(3)
	if err != nil {
		t.Fatal(err)
	}
	if r := got.Report; r == nil || r.Areas != nil || r.Size != nil || r.InNoArea != nil || len(r.Doubts) != 1 {
		t.Errorf("report = %+v, want one doubt and no areas, size or lines", got.Report)
	}
}

func TestPageNotBuiltHasNoReport(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/grid.png": nil})
	got, err := open(t, dir).Page(1)
	if err != nil || got.Report != nil || got.Markdown != nil || got.Picture {
		t.Errorf("Page = %+v, %v; want nothing built", got, err)
	}
}

func TestPageAndPictureOfNoSuchPage(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/page.png": []byte("png"), "p2": []byte("a file")})
	f := open(t, dir)
	for _, n := range []int{0, -1, 2, 3} {
		if _, err := f.Page(n); !errors.Is(err, ErrNoPage) {
			t.Errorf("Page(%d): %v, want ErrNoPage", n, err)
		}
		if _, err := f.Picture(n); !errors.Is(err, ErrNoPage) {
			t.Errorf("Picture(%d): %v, want ErrNoPage", n, err)
		}
	}
}

func TestPictureOpensPagePng(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/page.png": []byte("the picture"), "p2/areas.png": nil, "p3/page.png/x": nil})
	f := open(t, dir)
	for n, want := range map[int]bool{1: true, 2: false, 3: false} {
		if got, err := f.Page(n); err != nil || got.Picture != want {
			t.Errorf("Page(%d).Picture = %v, %v; want %v", n, got.Picture, err, want)
		}
	}
	file, err := f.Picture(1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if b, err := io.ReadAll(file); err != nil || string(b) != "the picture" {
		t.Errorf("Picture(1) reads %q, %v", b, err)
	}
	for _, n := range []int{2, 3} {
		if _, err := f.Picture(n); !errors.Is(err, ErrNoPicture) {
			t.Errorf("Picture(%d): %v, want ErrNoPicture", n, err)
		}
	}
}

func TestImageOpensOnlyAPictureInThePageFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/area_2.PNG": []byte("area two"), "p1/page.md": nil, "p1/sub/x.png": nil, "p1/dir.png/x": nil, "p2/grid.png": nil})
	for link, to := range map[string]string{"p1/in.png": "../p2/grid.png", "p1/out.png": "../../outside.png"} {
		if err := os.Symlink(to, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	f := open(t, dir)
	file, err := f.Image(1, "area_2.PNG")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if b, err := io.ReadAll(file); err != nil || string(b) != "area two" {
		t.Errorf("Image(1, area_2.PNG) reads %q, %v", b, err)
	}
	for _, name := range []string{"", "page.md", "missing.png", "sub/x.png", "../p2/grid.png", "dir.png", ".png", "/p2/grid.png", "in.png", "out.png", "\x00.png", strings.Repeat("x", 300) + ".png"} {
		if _, err := f.Image(1, name); !errors.Is(err, ErrNoImage) {
			t.Errorf("Image(1, %q): %v, want ErrNoImage", name, err)
		}
	}
	if _, err := f.Image(9, "area_2.PNG"); !errors.Is(err, ErrNoPage) {
		t.Errorf("Image(9, …): %v, want ErrNoPage", err)
	}
}

func TestPageReportsAMalformedReport(t *testing.T) {
	for name, data := range map[string]string{
		"empty":                       "",
		"not JSON":                    "{",
		"no doubts":                   `{"areas": []}`,
		"a doubt without id":          `{"doubts": [{"what": "w"}]}`,
		"a doubt without what":        `{"doubts": [{"id": "a"}]}`,
		"areas without size":          `{"doubts": [], "areas": []}`,
		"a size of one":               `{"doubts": [], "areas": [], "size": [5]}`,
		"an area without n":           `{"doubts": [], "areas": [{"kind": "k", "label": "l"}], "size": [1, 1]}`,
		"an area without kind":        `{"doubts": [], "areas": [{"n": 1, "label": "l"}], "size": [1, 1]}`,
		"an area without label":       `{"doubts": [], "areas": [{"n": 1, "kind": "k"}], "size": [1, 1]}`,
		"a box of two":                `{"doubts": [], "areas": [{"n": 1, "kind": "k", "label": "l", "box": [1, 2]}], "size": [1, 1]}`,
		"lines of one":                `{"doubts": [], "areas": [{"n": 1, "kind": "k", "label": "l", "page_md_lines": [3]}], "size": [1, 1]}`,
		"lines not an object":         `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": []}`,
		"lines not a pair":            `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": {"loose": "x"}}`,
		"lines of one, no area":       `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": {"loose": [4]}}`,
		"null lines, no area":         `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": {"loose": null}}`,
		"a null in size":              `{"doubts": [], "areas": [], "size": [5, null]}`,
		"a null in a box":             `{"doubts": [], "areas": [{"n": 1, "kind": "k", "label": "l", "box": [1, 2, null, 4]}], "size": [1, 1]}`,
		"a null in lines":             `{"doubts": [], "areas": [{"n": 1, "kind": "k", "label": "l", "page_md_lines": [null, 3]}], "size": [1, 1]}`,
		"a null, no area":             `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": {"loose": [4, null]}}`,
		"a size of three":             `{"doubts": [], "areas": [], "size": [1, 2, 3]}`,
		"a box of five":               `{"doubts": [], "areas": [{"n": 1, "kind": "k", "label": "l", "box": [1, 2, 3, 4, 5]}], "size": [1, 1]}`,
		"lines of three":              `{"doubts": [], "areas": [{"n": 1, "kind": "k", "label": "l", "page_md_lines": [1, 2, 3]}], "size": [1, 1]}`,
		"lines of three, no area":     `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": {"loose": [4, 5, 6]}}`,
		"a fraction, no area":         `{"doubts": [], "areas": [], "size": [1, 1], "page_md_lines_in_no_area": {"loose": [4, 5.5]}}`,
		"a null in a doubt's areas":   `{"doubts": [{"id": "a", "what": "w", "areas": [1, null]}]}`,
		"a null in a doubt's choices": `{"doubts": [{"id": "a", "what": "w", "choices": ["accept", null]}]}`,
		"a null option":               `{"doubts": [{"id": "a", "what": "w", "options": [null]}]}`,
		"an option without says":      `{"doubts": [{"id": "a", "what": "w", "options": [{"value": "v"}]}]}`,
		"a within not a number":       `{"doubts": [{"id": "a", "what": "w", "within": "x"}]}`,
		"an n not a number":           `{"doubts": [], "areas": [{"n": "1", "kind": "k", "label": "l"}], "size": [1, 1]}`,
		"an option without value":     `{"doubts": [{"id": "a", "what": "w", "options": [{"says": "s"}]}]}`,
	} {
		dir := t.TempDir()
		write(t, dir, map[string][]byte{"p1/doubts.json": []byte(data)})
		f := open(t, dir)
		if _, err := f.Page(1); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: Page = %v, want ErrMalformed", name, err)
		}
		if got, err := f.Pages(); err != nil || !reflect.DeepEqual(got, []Page{{N: 1, Built: true, Unreadable: true}}) {
			t.Errorf("%s: Pages = %+v, %v; want page 1 built and unreadable", name, got, err)
		}
	}
}

// Links that lead out of WORK are not followed: a page folder, doubts.json, page.md or page.png elsewhere is not read.
func TestNothingOutsideTheFolderIsRead(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, map[string][]byte{"p1/doubts.json": fixture(t, "sheet.json"), "p1/page.md": []byte("secret"), "p1/page.png": []byte("secret")})
	for _, c := range []struct {
		link, target string
		n            int
		listFails    bool
	}{
		{"p1", filepath.Join(outside, "p1"), 1, true},
		{"p2/doubts.json", filepath.Join(outside, "p1", "doubts.json"), 2, true},
		{"p3/page.md", filepath.Join(outside, "p1", "page.md"), 3, false},
		{"p4/page.png", filepath.Join(outside, "p1", "page.png"), 4, false},
	} {
		dir := t.TempDir()
		if c.n != 1 {
			write(t, dir, map[string][]byte{filepath.Dir(c.link) + "/grid.png": nil})
		}
		if err := os.Symlink(c.target, filepath.Join(dir, c.link)); err != nil {
			t.Fatal(err)
		}
		f := open(t, dir)
		if pages, err := f.Pages(); (err != nil) != c.listFails {
			t.Errorf("%s: Pages = %+v, %v; want an error: %v", c.link, pages, err, c.listFails)
		}
		if got, err := f.Page(c.n); err == nil || errors.Is(err, ErrNoPage) {
			t.Errorf("%s: Page(%d) = %+v, %v; want an error", c.link, c.n, got, err)
		}
		if file, err := f.Picture(c.n); err == nil {
			file.Close()
			t.Errorf("%s: Picture(%d) opened a file", c.link, c.n)
		}
	}
}

func TestPageReportsAMalformedCheck(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/doubts.json": fixture(t, "sheet.json"), "p1/page.md": []byte("x\n"), "p1/check.json": []byte("{")})
	if _, err := open(t, dir).Page(1); !errors.Is(err, ErrMalformed) {
		t.Errorf("Page = %v, want ErrMalformed", err)
	}
}

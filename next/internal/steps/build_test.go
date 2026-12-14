package steps

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/work"
)

func TestPageLines(t *testing.T) {
	cases := []struct {
		name     string
		blocks   []block
		markdown string
		want     map[string][2]int
	}{
		{"none", nil, "\n", map[string][2]int{}},
		{"one line", []block{{"1", "# Title"}}, "# Title\n", map[string][2]int{"1": {1, 1}}},
		{"pieces joined by a blank line", []block{{"1", "# Title"}, {"2", "a\nb\n\nc"}, {"loose", "x"}}, "# Title\n\na\nb\n\nc\n\nx\n",
			map[string][2]int{"1": {1, 1}, "2": {3, 6}, "loose": {8, 8}}},
		{"white space dropped at the end", []block{{"1", "a"}, {"note1", "b\n  "}}, "a\n\nb\n", map[string][2]int{"1": {1, 1}, "note1": {3, 3}}},
	}
	for _, c := range cases {
		if got := pageLines(c.blocks, c.markdown); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestWrittenGivesEachAreaItsLines(t *testing.T) {
	p := placed{areas: []area{{n: 1, kind: "title"}, {n: 2, kind: "text", omitted: true}, {n: 3, kind: "text"}},
		blocks:   []block{{"1", "# T"}, {"3", "a\nb"}, {"note1", "> n"}, {"loose", "x"}},
		markdown: "# T\n\na\nb\n\n> n\n\nx\n"}
	data := []byte(pyjson.Dump(written(p, nil, &canvas.Canvas{W: 4, H: 2, Px: make([]byte, 24), Scale: 2})))
	var got struct {
		Areas []struct {
			N     int    `json:"n"`
			Lines *[]int `json:"page_md_lines"`
		} `json:"areas"`
		Elsewhere json.RawMessage `json:"page_md_lines_in_no_area"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	lines := map[int]any{}
	for _, a := range got.Areas {
		lines[a.N] = nil
		if a.Lines != nil {
			lines[a.N] = *a.Lines
		}
	}
	if want := map[int]any{1: []int{1, 1}, 2: nil, 3: []int{3, 4}}; !reflect.DeepEqual(lines, want) {
		t.Errorf("areas' lines %v, want %v", lines, want)
	}
	if want := `{"note1": [6, 6], "loose": [8, 8]}`; string(got.Elsewhere) != want {
		t.Errorf("lines in no area %s, want %s", got.Elsewhere, want)
	}
}

// plainDrawer draws every page as a grey picture the page's size, and finds no text drawn on it.
type plainDrawer struct{}

func (plainDrawer) Picture(path string, number int) (*canvas.Canvas, error) {
	r, err := read.Open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	p, err := r.Page(number)
	if err != nil {
		return nil, err
	}
	w, h := int(p.Width), int(p.Height)
	if p.Cells != nil {
		w, h = int(p.Cells.Xs[len(p.Cells.Xs)-1]), int(p.Cells.Ys[len(p.Cells.Ys)-1])
	}
	return &canvas.Canvas{W: w, H: h, Px: bytes.Repeat([]byte{200}, w*h*3), Scale: 1}, nil
}

func (plainDrawer) TextLines(string, int) ([]draw.TextLine, error) { return nil, nil }
func (plainDrawer) Undrawn(string, int) (int, error)               { return 0, nil }
func (plainDrawer) ChartPicture(string, int) (string, error)       { return "", nil }

// placesDrawer draws a page whose every pixel says where it is.
type placesDrawer struct{ plainDrawer }

func (d placesDrawer) Picture(path string, number int) (*canvas.Canvas, error) {
	c, err := d.plainDrawer.Picture(path, number)
	if err != nil {
		return nil, err
	}
	for i := range c.W * c.H {
		x, y := i%c.W, i/c.W
		c.Px[i*3], c.Px[i*3+1], c.Px[i*3+2] = byte(x), byte(y), byte(x>>8|y>>8<<4)
	}
	return c, nil
}

// A page built keeps page.png, its picture with nothing drawn over it, the size of areas.png; and in doubts.json, for
// each piece of page.md, the lines it is written on.
func TestBuildKeepsEachPiecesLinesAndThePlainPicture(t *testing.T) {
	cases := []struct {
		name, file, areas string
		pieces            []string // to be sure each kind of piece is there
	}{
		{"slides", "slides.pptx", `{"areas": [{"from": "A1", "to": "L2", "kind": "title", "label": "見出し"},
			{"from": "A3", "to": "D5", "kind": "text", "label": "本文"}, {"from": "E4", "to": "H6", "kind": "figure", "label": "絵"},
			{"from": "K7", "to": "L8", "kind": "text", "label": "空き"}]}`, []string{"1", "2", "3", "loose"}},
		{"a sheet", "book.xlsx", `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}]}`, []string{"1", "note1", "note2", "note3", "loose"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			file := testFile(t, c.file)
			dir := lay(t, map[string]string{"p1/areas.json": c.areas}, nil)
			r, err := read.Open(file)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if _, err := buildPage(r, plainDrawer{}, file, 1, work.Folder(dir)); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "p1")

			pic, err := plainDrawer{}.Picture(file, 1)
			if err != nil {
				t.Fatal(err)
			}
			kept, err := os.ReadFile(filepath.Join(out, "page.png")) // the name the skill docs and the app read
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(kept, pic.PNG()) {
				t.Error("page.png is not the page's picture as drawn")
			}
			if a, p := pngSize(t, filepath.Join(out, work.AreasPicture)), pngSize(t, filepath.Join(out, "page.png")); a != p {
				t.Errorf("%s is %v, page.png is %v", work.AreasPicture, a, p)
			}

			_, p, _, err := placePage(r, plainDrawer{}, file, 1, work.Folder(dir), func() (int, error) { return 0, nil })
			if err != nil {
				t.Fatal(err)
			}
			md, err := os.ReadFile(filepath.Join(out, work.PageFile))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(md), "\n")
			data, err := os.ReadFile(filepath.Join(out, work.ReportFile))
			if err != nil {
				t.Fatal(err)
			}
			var rep struct {
				Areas []struct {
					N     int     `json:"n"`
					Lines *[2]int `json:"page_md_lines"`
				} `json:"areas"`
				Elsewhere map[string][2]int `json:"page_md_lines_in_no_area"`
			}
			if err := json.Unmarshal(data, &rep); err != nil {
				t.Fatal(err)
			}
			said := map[string][2]int{}
			for _, a := range rep.Areas {
				if a.Lines != nil {
					said[strconv.Itoa(a.N)] = *a.Lines
				}
			}
			for k, r := range rep.Elsewhere {
				said[k] = r
			}
			var keys []string
			for _, b := range p.blocks {
				keys = append(keys, b.key)
			}
			if !reflect.DeepEqual(keys, c.pieces) {
				t.Errorf("the pieces are %v, want %v", keys, c.pieces)
			}
			if len(said) != len(p.blocks) {
				t.Errorf("doubts.json gives lines for %d pieces; page.md has %d", len(said), len(p.blocks))
			}
			for _, b := range p.blocks {
				r, ok := said[b.key]
				if !ok {
					t.Errorf("piece %s: no lines", b.key)
					continue
				}
				got := strings.Join(lines[r[0]-1:r[1]], "\n")
				if strings.TrimRight(got, " \n") != strings.TrimRight(b.markdown, " \n") {
					t.Errorf("piece %s: lines %d-%d of page.md are\n%s\nwant\n%s", b.key, r[0], r[1], got, b.markdown)
				}
			}
		})
	}
}

// A picture areas.json ties to a cell is kept as the file its footnote names, cut from the page's picture where the
// picture lies; one an earlier build kept is gone, and the joined document finds it in the page's folder.
func TestBuildKeepsThePictureOfANote(t *testing.T) {
	file := testFile(t, "book.xlsx")
	r, err := read.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	page, err := r.Page(1)
	if err != nil {
		t.Fatal(err)
	}
	var pic model.Shape
	for _, s := range page.Shapes {
		if s.Kind == model.KindPicture {
			pic = s
			break
		}
	}
	if pic.ID == "" {
		t.Fatal("no picture on the sheet")
	}
	at, _ := covered(page, model.Box{X: pic.Box.Centre().X, Y: pic.Box.Centre().Y, W: 1, H: 1}, 0)
	dir := lay(t, map[string]string{"p1/note_99.png": "old",
		"p1/areas.json": `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}], "notes": [{"range": "` + at + `", "on": "A1"}]}`}, nil)
	if _, err := buildPage(r, placesDrawer{}, file, 1, work.Folder(dir)); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "p1")
	md, err := os.ReadFile(filepath.Join(out, work.PageFile))
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`\[\^1-1\]: !\[注釈\]\((note_[0-9]+\.png)\)`).FindStringSubmatch(string(md))
	if named == nil {
		t.Fatalf("no footnote that is a picture in\n%s", md)
	}
	kept, err := os.Open(filepath.Join(out, named[1]))
	if err != nil {
		t.Fatal(err)
	}
	defer kept.Close()
	img, err := png.Decode(kept)
	if err != nil {
		t.Fatal(err)
	}
	for _, corner := range []model.Point{{}, {X: pic.Box.W - 1, Y: pic.Box.H - 1}} {
		red, green, blue, _ := img.At(int(corner.X), int(corner.Y)).RGBA()
		x, y := int(red>>8|(blue>>8&15)<<8), int(green>>8|(blue>>12)<<8)
		if wantX, wantY := int(pic.Box.X+corner.X), int(pic.Box.Y+corner.Y); max(x-wantX, wantX-x) > 1 || max(y-wantY, wantY-y) > 1 {
			t.Errorf("%s has at %v what the page has at %d,%d; want %d,%d", named[1], corner, x, y, wantX, wantY)
		}
	}
	if got, want := img.Bounds().Size(), [2]int{int(pic.Box.W), int(pic.Box.H)}; got.X != want[0] || got.Y != want[1] {
		t.Errorf("%s is %v, the picture %v", named[1], got, want)
	}
	if exists(filepath.Join(out, "note_99.png")) {
		t.Error("a picture of an earlier build is left")
	}
	if joined := inFolder(string(md), 1); !strings.Contains(joined, "](p1/"+named[1]+")") {
		t.Errorf("the document does not reach %s:\n%s", named[1], joined)
	}
}

// Each picture said is kept, the rest of the page's files with them; one that cannot be kept fails the build.
func TestBuildKeepsEveryPictureOfANote(t *testing.T) {
	file := testFile(t, "book.xlsx")
	r, err := read.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	page, err := r.Page(1)
	if err != nil {
		t.Fatal(err)
	}
	areas := `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}], "notes": [{"range": "A1:XFD999", "on": "A1"}]}`
	pictures := 0
	for _, s := range page.Shapes {
		if s.Kind == model.KindPicture {
			pictures++
		}
	}
	dir := lay(t, map[string]string{"p1/areas.json": areas}, nil)
	if _, err := buildPage(r, plainDrawer{}, file, 1, work.Folder(dir)); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "p1", work.PageFile))
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`note_[0-9]+\.png`).FindAllString(string(md), -1)
	if pictures < 2 || len(named) != pictures {
		t.Fatalf("%d pictures on the sheet, named %v", pictures, named)
	}
	for _, n := range append(named, "doubts.json", "areas.png") {
		if !exists(filepath.Join(dir, "p1", n)) {
			t.Errorf("no %s", n)
		}
	}

	made, err := os.ReadDir(filepath.Join(dir, "p1"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range made { // a folder that takes no new file, with nothing in it a build would remove first
		if madeByBuild.MatchString(f.Name()) {
			if err := os.Remove(filepath.Join(dir, "p1", f.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.Chmod(filepath.Join(dir, "p1"), 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(filepath.Join(dir, "p1"), 0o755)
	if _, err := buildPage(r, plainDrawer{}, file, 1, work.Folder(dir)); err == nil || !strings.Contains(err.Error(), "open ") || !strings.Contains(err.Error(), named[0]) {
		t.Errorf("%v; want %s not saved", err, named[0])
	}
}

// Notes of the wrong form are refused with the page and the file that hold them.
func TestNotesOfTheWrongFormNameTheirPage(t *testing.T) {
	for _, name := range []string{"book.xlsx", "slides.pptx"} {
		file := testFile(t, name)
		r, err := read.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		dir := lay(t, map[string]string{"p1/areas.json": `{"areas": [], "notes": {}}`}, nil)
		if _, err := buildPage(r, plainDrawer{}, file, 1, work.Folder(dir)); err == nil || !strings.HasPrefix(err.Error(), "p1 areas.json: ") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A slide has no cells to tie a note to, so an areas.json that says so is refused, not read without it.
func TestNotesOnASlideAreRefused(t *testing.T) {
	file := testFile(t, "slides.pptx")
	r, err := read.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	dir := lay(t, map[string]string{"p1/areas.json": `{"areas": [], "notes": [{"range": "A1", "on": "B2"}]}`}, nil)
	_, err = buildPage(r, plainDrawer{}, file, 1, work.Folder(dir))
	if err == nil || !strings.Contains(err.Error(), "p1 areas.json: notes tie a note to a cell of a sheet") {
		t.Errorf("not refused: %v", err)
	}
}

func TestBuildFailsWhenPagePngCannotBeSaved(t *testing.T) {
	file := testFile(t, "book.xlsx")
	dir := lay(t, map[string]string{"p1/areas.json": `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}]}`}, nil)
	if err := os.Mkdir(filepath.Join(dir, "p1", work.PagePicture), 0o755); err != nil { // a folder where the file goes
		t.Fatal(err)
	}
	r, err := read.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := buildPage(r, plainDrawer{}, file, 1, work.Folder(dir)); err == nil {
		t.Error("built, with page.png not saved")
	}
}

func pngSize(t *testing.T, path string) [2]int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return [2]int{c.Width, c.Height}
}

func (plainDrawer) Mark(string) (draw.Mark, error) {
	return draw.Mark{Drawer: "plain", Sum: "plain"}, nil
}

package work

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// testdata holds doubts.json files the CLI wrote, built with LibreOffice drawing:
//   - sheet.json: page 1 of next/internal/steps/testdata/book.xlsx, one area (A1:A2), built after PR #71
//   - chart.json: page 3 of book.xlsx, a sheet that is a chart and nothing else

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
	want := []Page{{N: 1}, {N: 2, Built: true}, {N: 3, Built: true, ChartOnly: true},
		{N: 7, Built: true}, {N: 8, Built: true, Unreadable: true}, {N: 10}}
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
	if got.Report.ChartOnly {
		t.Error("a sheet with areas reads as a chart and nothing else")
	}
}

func TestPageOfAChartSaysSo(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p3/doubts.json": fixture(t, "chart.json"), "p3/page.md": []byte("x\n")})
	got, err := open(t, dir).Page(3)
	if err != nil {
		t.Fatal(err)
	}
	if got.Report == nil || !got.Report.ChartOnly {
		t.Errorf("report = %+v, want a chart and nothing else", got.Report)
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
		"empty":            "",
		"not JSON":         "{",
		"no doubts":        `{"areas": []}`,
		"areas not a list": `{"doubts": [], "areas": 1}`,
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

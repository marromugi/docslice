package steps

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/work"
)

const slideAreas = `{"areas": [{"from": "A1", "to": "L2", "kind": "title", "label": "見出し"}, {"from": "A3", "to": "D5", "kind": "text", "label": "本文"}]}`

const sheetAreas = `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}]}`

const handWritten = "# 手で直した\n"

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeText(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func handEditedOrFail(t *testing.T, out string) bool {
	t.Helper()
	e, err := work.HandEdited(out)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAPageMdChangedByHandIsToldFromTheBuiltOne(t *testing.T) {
	file := testFile(t, "slides.pptx")
	dir := lay(t, map[string]string{"p1/areas.json": slideAreas}, nil)
	out := filepath.Join(dir, "p1")
	if handEditedOrFail(t, out) {
		t.Error("a page not built yet is hand-edited")
	}
	r, err := read.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := buildPage(r, plainDrawer{}, file, 1, work.Folder(dir)); err != nil {
		t.Fatal(err)
	}
	if handEditedOrFail(t, out) {
		t.Error("the page.md build wrote is hand-edited")
	}
	built := readText(t, filepath.Join(out, work.PageFile))
	writeText(t, filepath.Join(out, work.PageFile), handWritten)
	if !handEditedOrFail(t, out) {
		t.Error("a page.md changed by hand is not hand-edited")
	}
	writeText(t, filepath.Join(out, work.PageFile), built)
	if handEditedOrFail(t, out) {
		t.Error("a page.md put back as build wrote it is hand-edited")
	}
}

func TestAPageBuiltBeforeTheMarkIsNotHandEdited(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no mark":                      {"p1/page.md": handWritten, "p1/doubts.json": `{"doubts": []}`},
		"the mark build empties first": {"p1/page.md": handWritten, "p1/" + work.PageMarkFile: ""},
	} {
		if handEditedOrFail(t, filepath.Join(lay(t, files, nil), "p1")) {
			t.Errorf("%s: hand-edited", name)
		}
	}
}

func TestBuildAndAnswerLeaveAPageMdChangedByHand(t *testing.T) {
	file := testFile(t, "book.xlsx")
	needDrawer(t, file)
	dir := lay(t, map[string]string{"p1/areas.json": sheetAreas}, nil)
	folder := work.Folder(dir)
	build := func(edited string) error {
		return Build(BuildAsk{File: file, Work: folder, Pages: "1", Edited: edited}, func(Chosen) {}, func(BuiltPage) {})
	}
	if err := build(""); err != nil {
		t.Fatal(err)
	}
	md := filepath.Join(dir, "p1", work.PageFile)
	built := readText(t, md)
	writeText(t, md, handWritten)

	var refusal Refusal
	err := Build(BuildAsk{File: file, Work: folder, Pages: "1", Forms: []work.Form{{Kind: "table", Parts: []string{"picture"}}}}, func(Chosen) {}, func(BuiltPage) {})
	if forms, ferr := folder.Forms(); ferr != nil || forms != nil {
		t.Errorf("a refused build kept the forms: %v %v", forms, ferr)
	}
	if !errors.As(err, &refusal) || !strings.HasPrefix(err.Error(), "p1 page.md: changed by hand") || !strings.Contains(err.Error(), "--edited overwrite") {
		t.Errorf("build over a page.md changed by hand: %v; want it refused, naming p1 and --edited overwrite", err)
	}
	if got := readText(t, md); got != handWritten {
		t.Errorf("a refused build wrote page.md:\n%s", got)
	}
	_, err = Answer(AnswerAsk{File: file, Work: folder, Page: 1, Doubt: "loose", Choice: "1"})
	if !errors.As(err, &refusal) || !strings.HasPrefix(err.Error(), "p1 page.md: changed by hand") {
		t.Errorf("an answer on a page.md changed by hand: %v; want it refused", err)
	}
	if _, err := keepSaid(file, folder, "", 1, "loose", "見て"); !errors.As(err, &refusal) {
		t.Errorf("a note on a page.md changed by hand: %v; want it refused", err)
	}
	if got := readText(t, md); got != handWritten {
		t.Errorf("a refused answer wrote page.md:\n%s", got)
	}

	if err := build(EditedOverwrite); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, md); got != built {
		t.Errorf("--edited overwrite left page.md:\n%s\nwant what build writes:\n%s", got, built)
	}
}

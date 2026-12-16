package steps

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/work"
)

// nothingDraws puts programs that do nothing where the drawers look for theirs: each drawer can be had, and none draws.
func nothingDraws(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo", "browser"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("DOCSLICE_BROWSER", filepath.Join(dir, "browser"))
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	t.Setenv("DOCSLICE_DRAW", "")
}

// builtFolder is a work folder whose page 1 was built, with a flow and one doubt open; mark is its drawing.json, "" for none.
func builtFolder(t *testing.T, mark string) work.Folder {
	t.Helper()
	files := map[string]string{
		"p1/areas.json":  `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}]}`,
		"p1/doubts.json": `{"page": 1, "areas": [], "doubts": [{"id": "loose"}]}`,
		"p1/page.md":     "見出し\n",
	}
	if mark != "" {
		files[work.DrawingFile] = mark
	}
	return work.Folder(lay(t, files, nil))
}

// everyStep runs each step that makes pages or takes what was said of them, by the drawer of the name.
func everyStep(file string, folder work.Folder, name string) map[string]func() error {
	replies := func(data string) func() error {
		return func() error {
			_, err := TakeReplies(file, folder, name, []byte(data))
			return err
		}
	}
	return map[string]func() error{
		"grid": func() error {
			return Grid(GridAsk{File: file, Work: folder, Pages: "1", Hidden: work.HiddenSkip, Draw: name}, func(Chosen) {}, func(GridPage) {})
		},
		"build": func() error {
			return Build(BuildAsk{File: file, Work: folder, Pages: "1", Hidden: work.HiddenSkip, Draw: name,
				Forms: []work.Form{{Kind: "table", Parts: []string{"picture"}}}}, func(Chosen) {}, func(BuiltPage) {})
		},
		"answer": func() error {
			_, err := Answer(AnswerAsk{File: file, Work: folder, Page: 1, Doubt: "loose", Choice: "1", Draw: name})
			return err
		},
		"answer --from": replies(`[{"page": 1, "said": "a line is wrong"}]`),
		"words with a box": func() error {
			box := pyjson.Object{{Key: "at", Value: []any{0.0, 0.0, 1.0, 1.0}}}
			_, err := saidOfPage(file, folder, name, 1, pyjson.Object{{Key: "page", Value: 1}, {Key: "said", Value: "split it"}, {Key: "boxes", Value: []any{box}}})
			return err
		},
	}
}

// stopsUnchanged runs every step and wants each to fail in these words, with the work folder as it was.
func stopsUnchanged(t *testing.T, file string, folder work.Folder, name, words string, refusal bool) {
	t.Helper()
	before := filesOf(t, string(folder))
	for what, run := range everyStep(file, folder, name) {
		err := run()
		if err == nil || !strings.Contains(err.Error(), words) {
			t.Errorf("%s: %v; want %q", what, err, words)
		} else if got := errors.As(err, new(Refusal)); got != refusal {
			t.Errorf("%s: a refusal %v, want %v: %v", what, got, refusal, err)
		}
		if after := filesOf(t, string(folder)); !reflect.DeepEqual(after, before) {
			t.Fatalf("%s changed the work folder: %v, was %v", what, after, before)
		}
	}
}

// On a folder of another drawing, every step stops with the reason before it keeps anything it was told.
func TestEveryStepStopsBeforeKeepingAnything(t *testing.T) {
	nothingDraws(t)
	book := testFile(t, "book.xlsx")
	stopsUnchanged(t, book, builtFolder(t, `{"drawer": "own", "sum": "of another file"}`), "own",
		"no longer fit the drawing: the file, or the programs that draw its charts (libreoffice) and its EMF images (libreoffice), changed since they were drawn by own", true)
	stopsUnchanged(t, book, builtFolder(t, `{"drawer": "libreoffice", "sum": "any"}`), "own",
		"were drawn by libreoffice and are now drawn by own", true)
}

// A drawing.json that is no mark stops every step, and the error names the file.
func TestAMarkThatCannotBeReadStopsEveryStep(t *testing.T) {
	nothingDraws(t)
	for _, mark := range []string{`{"drawer": `, `{"drawer": "own"}`, `{"sum": "any"}`} {
		stopsUnchanged(t, testFile(t, "book.xlsx"), builtFolder(t, mark), "own", work.DrawingFile, false)
	}
}

// A drawing whose mark cannot be taken is an error of every step, not a drawing that changed.
func TestADrawingThatCannotBeMarkedIsAnError(t *testing.T) {
	nothingDraws(t)
	stopsUnchanged(t, testFile(t, "book.xlsx"), builtFolder(t, `{"drawer": "libreoffice", "sum": "any"}`), "libreoffice",
		"the libreoffice drawer handles", false)
}

// Each step draws with the drawer it is told, in a folder with no mark too.
func TestEachStepAsksForTheDrawerItIsTold(t *testing.T) {
	nothingDraws(t)
	book, folder := testFile(t, "book.xlsx"), builtFolder(t, "")
	const unknown = "unknown drawer 'paint'"
	for what, run := range everyStep(book, folder, "paint") {
		if what == "answer --from" { // words with no box draw nothing; those that draw are below
			continue
		}
		if err := run(); err == nil || !strings.Contains(err.Error(), unknown) {
			t.Errorf("%s: %v", what, err)
		}
	}
	for _, reply := range []string{`{"page": 1, "id": "loose", "answer": "1"}`,
		`{"page": 1, "boxes": [{"at": [0, 0, 1, 1]}], "said": "split it"}`} {
		var taken struct{ Refused []string }
		var err error
		if strings.Contains(reply, "said") {
			var t *TakenWords
			if t, err = TakeWords(book, folder, "paint", []byte("["+reply+"]")); err == nil {
				taken.Refused = t.Refused
			}
		} else {
			var t *Taken
			if t, err = TakeReplies(book, folder, "paint", []byte("["+reply+"]")); err == nil {
				taken.Refused = t.Refused
			}
		}
		said := ""
		if err != nil {
			said = err.Error()
		} else {
			said = strings.Join(taken.Refused, "\n")
		}
		if !strings.Contains(said, unknown) {
			t.Errorf("the reply %s: %q, %v", reply, said, err)
		}
	}
	if _, err := TakeReplies(book, builtFolder(t, `{"drawer": "own", "sum": "any"}`), "paint", []byte("[]")); err == nil || !strings.Contains(err.Error(), unknown) {
		t.Errorf("replies to a folder with a mark: %v", err)
	}
}

// What was said of the hidden sheets and cannot be kept is an error. The link leads into a folder that is not there.
func TestHiddenThatCannotBeKeptIsAnError(t *testing.T) {
	nothingDraws(t)
	folder := builtFolder(t, "")
	if err := os.Symlink(filepath.Join(t.TempDir(), "none", "hidden.json"), filepath.Join(string(folder), "hidden.json")); err != nil {
		t.Fatal(err)
	}
	steps := everyStep(testFile(t, "book.xlsx"), folder, "own")
	for _, what := range []string{"grid", "build"} {
		if err := steps[what](); err == nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "hidden.json") {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// Words that cannot be kept are an error, not words lost.
func TestWordsThatCannotBeKeptAreAnError(t *testing.T) {
	nothingDraws(t)
	folder := builtFolder(t, "")
	if err := os.Symlink(filepath.Join(t.TempDir(), "none", work.WordsFile), filepath.Join(folder.Page(1), work.WordsFile)); err != nil {
		t.Fatal(err)
	}
	for _, reply := range []string{`{"page": 1, "said": "a line is wrong"}`} {
		taken, err := TakeWords(testFile(t, "book.xlsx"), folder, "own", []byte("["+reply+"]"))
		if err == nil && (len(taken.Words) > 0 || len(taken.Refused) != 1 || !strings.Contains(taken.Refused[0], work.WordsFile)) {
			t.Errorf("%s: %+v", reply, taken)
		}
	}
}

// grid that fails before a page is drawn keeps no mark: another drawer can still make the folder's pages.
func TestGridThatDrawsNoPageKeepsNoMark(t *testing.T) {
	nothingDraws(t)
	folder := work.Folder(t.TempDir())
	for _, ask := range []GridAsk{
		{File: testFile(t, "slides.pptx"), Work: folder, Pages: "1", Cols: 12, Draw: "own"},
		{File: testFile(t, "book.xlsx"), Work: folder, Pages: "99", Draw: "own"},
	} {
		if err := Grid(ask, func(Chosen) {}, func(GridPage) {}); err == nil {
			t.Fatalf("grid of %s page %s drew a page", ask.File, ask.Pages)
		}
		if _, kept, err := folder.DrawnSaid(); kept || err != nil {
			t.Errorf("grid of %s page %s, which drew nothing, kept a mark: %v", ask.File, ask.Pages, err)
		}
	}
}

// grid of a sheet that is a chart alone draws nothing either, though it does not fail.
func TestGridOfAChartAloneKeepsNoMark(t *testing.T) {
	nothingDraws(t)
	folder := work.Folder(t.TempDir())
	var made []GridPage
	if err := Grid(GridAsk{File: wideBook(t), Work: folder, Pages: "3", Draw: "own"}, func(Chosen) {}, func(p GridPage) { made = append(made, p) }); err != nil {
		t.Fatal(err)
	}
	if len(made) != 1 || !made[0].ChartOnly {
		t.Fatalf("made %+v; want the chart sheet", made)
	}
	if _, kept, err := folder.DrawnSaid(); kept || err != nil {
		t.Errorf("a grid that drew nothing kept a mark: %v", err)
	}
}

// Replies that draw nothing are taken without the drawer's programs in a folder with no mark.
func TestRepliesInAFolderWithNoMarkNeedNoDrawer(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	folder := builtFolder(t, "")
	taken, err := TakeWords(testFile(t, "slides.pptx"), folder, "libreoffice", []byte(`[{"page": 1, "said": "a line is wrong"}]`))
	if err != nil || len(taken.Words) != 1 {
		t.Errorf("words with no box: %+v, %v", taken, err)
	}
}

// A file docslice does not read is refused in the reader's words, not the drawer's.
func TestAFileOfAnotherFormatIsRefusedByTheReader(t *testing.T) {
	nothingDraws(t)
	file := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(file, []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := everyStep(file, builtFolder(t, `{"drawer": "libreoffice", "sum": "any"}`), "libreoffice")
	for _, what := range []string{"grid", "build", "answer", "words with a box"} {
		if err := steps[what](); err == nil || !strings.Contains(err.Error(), "no reader for .txt; one of: .docx, .pptx, .xlsx, .xlsm") {
			t.Errorf("%s of a text file: %v", what, err)
		}
	}
}

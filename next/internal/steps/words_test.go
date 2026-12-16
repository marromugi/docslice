package steps

import (
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/work"
)

// builtSheet is a work folder with page 1 of book.xlsx built, which has the doubts charts and loose.
func builtSheet(t *testing.T) (string, work.Folder) {
	t.Helper()
	file := testFile(t, "book.xlsx")
	needDrawer(t, file)
	folder := work.Folder(lay(t, map[string]string{"p1/areas.json": sheetAreas}, nil))
	rebuild(t, file, folder)
	return file, folder
}

func rebuild(t *testing.T, file string, folder work.Folder) {
	t.Helper()
	if err := Build(BuildAsk{File: file, Work: folder, Pages: "1", Edited: EditedOverwrite}, func(Chosen) {}, func(BuiltPage) {}); err != nil {
		t.Fatal(err)
	}
}

func taking(t *testing.T, file string, folder work.Folder, replies string) *Taken {
	t.Helper()
	got, err := TakeReplies(file, folder, "", []byte(replies))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func wordsOf(t *testing.T, folder work.Folder) []work.Words {
	t.Helper()
	kept, err := work.PageWords(folder.Page(1))
	if err != nil {
		t.Fatal(err)
	}
	return kept
}

func TestWordsOnAPageAreKeptWithWhereTheyAreAbout(t *testing.T) {
	file, folder := builtSheet(t)
	built := readText(t, filepath.Join(folder.Page(1), work.PageFile))
	for _, hand := range []bool{false, true} { // a page changed by hand takes them too
		if hand {
			writeText(t, filepath.Join(folder.Page(1), work.PageFile), handWritten)
			built = handWritten
		}
		got := taking(t, file, folder, `[{"page": 1, "said": " A と B は別の文 ", "boxes": [{"at": [0, 0, 1, 1]}, {"at": [0, 0, 0.01, 0.01], "said": " これは題 "}]}, {"page": 1, "said": "題を足す"}, {"page": 1, "boxes": [{"at": [0, 0, 1, 1], "said": "枠だけ"}]}]`)
		if len(got.Words) != 3 || len(got.Refused) > 0 {
			t.Fatalf("hand %v: %+v", hand, got)
		}
		kept := wordsOf(t, folder)
		if len(kept) != 3 || kept[0].Said != "A と B は別の文" || kept[0].Followed || len(kept[0].Boxes) != 2 || kept[0].Boxes[0].Range != "A1:M21" || kept[0].Boxes[1].Letter != "B" || kept[0].Boxes[0].Said != "" || kept[0].Boxes[1].Said != "これは題" || kept[2].Said != "" || kept[2].Boxes[0].Said != "枠だけ" || kept[1].Said != "題を足す" {
			t.Errorf("hand %v: kept %+v", hand, kept)
		}
		if !exists(filepath.Join(folder.Page(1), kept[0].Picture)) || kept[1].Picture != "" {
			t.Errorf("hand %v: pictures %q %q", hand, kept[0].Picture, kept[1].Picture)
		}
		size := func(name string) (int, int) {
			f, err := os.Open(filepath.Join(folder.Page(1), name))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			c, err := png.DecodeConfig(f)
			if err != nil {
				t.Fatal(err)
			}
			return c.Width, c.Height
		}
		w, h := size(work.PagePicture)
		if aw, ah := size(kept[0].Boxes[0].Picture); aw != w || ah != h {
			t.Errorf("hand %v: the box over the page is cut to %d by %d, the page is %d by %d", hand, aw, ah, w, h)
		}
		if bw, bh := size(kept[0].Boxes[1].Picture); bw > w/50 || bh > h/50 {
			t.Errorf("hand %v: the small box is cut to %d by %d of a page of %d by %d", hand, bw, bh, w, h)
		}
		if now := readText(t, filepath.Join(folder.Page(1), work.PageFile)); now != built {
			t.Errorf("hand %v: taking words changed page.md", hand)
		}
		if want := []WordsLeft{{1, kept[2].N}}; !reflect.DeepEqual(got.Document.WordsLeft, want) {
			t.Errorf("hand %v: left %v, want %v", hand, got.Document.WordsLeft, want)
		}
	}
}

// What a person wrote may not be lost without a word of it.
func TestWordsThatCannotBeKeptAreRefused(t *testing.T) {
	file, folder := builtSheet(t)
	for reply, why := range map[string]string{
		`{"page": 1, "said": " ", "boxes": [{"at": [0, 0, 1, 1]}]}`: "nothing was written",
		`{"page": 1}`:                         "nothing was written",
		`{"page": 2, "said": "x"}`:            "page.md",
		`{"page": "x", "said": "x"}`:          "not a number",
		`{"page": 1, "flow": 3, "said": "x"}`: "no flow",
		`{"page": 1, "said": "x", "boxes": [{"at": [0, 0, 1, 1], "kind": "table"}]}`:        "no kind",
		`{"page": 1, "said": "x", "boxes": [{"at": [0, 0, 1]}]}`:                            "box A",
		`{"page": 1, "said": "x", "boxes": [{"at": [0, 0, 1, 1]}, {"at": [0, 0, 1, 1.1]}]}`: "box B",
		`{"page": 1, "said": "x", "boxes": 1}`:                                              "a list",
	} {
		got := taking(t, file, folder, "["+reply+"]")
		if len(got.Words) != 0 || len(got.Refused) != 1 || !strings.Contains(got.Refused[0], why) {
			t.Errorf("%s: %+v; want it refused for %q", reply, got, why)
		}
	}
	if kept := wordsOf(t, folder); kept != nil {
		t.Errorf("refused words were kept: %+v", kept)
	}
}

func TestWordsSentAgainAreKeptOnceAndFollowedAgain(t *testing.T) {
	file, folder := builtSheet(t)
	taking(t, file, folder, `[{"page": 1, "said": "一"}, {"page": 1, "said": "二"}]`)
	if _, err := CheckPage(file, folder, "", 1, 2); err != nil {
		t.Fatal(err)
	}
	taking(t, file, folder, `[{"page": 1, "said": "一"}]`)
	kept := wordsOf(t, folder)
	if len(kept) != 2 || kept[0].Said != "二" || !kept[0].Followed || kept[1].Said != "一" || kept[1].Followed || kept[1].N != 3 {
		t.Errorf("%+v", kept)
	}
}

// An answer to a doubt of a page changed by hand is kept as words, and the doubt goes once they are followed.
func TestAnAnswerOnAPageChangedByHandIsKeptAsWords(t *testing.T) {
	file, folder := builtSheet(t)
	out := folder.Page(1)
	writeText(t, filepath.Join(out, work.PageFile), handWritten)
	for _, c := range []struct{ reply, said string }{
		{`{"page": 1, "id": "loose", "said": "表に入れて"}`, "表に入れて"},
		{`{"page": 1, "id": "loose", "answer": "omit"}`, "文書に出さない"},
		{`{"page": 1, "id": "loose", "answer": "accept"}`, "今のままでよい"},
		{`{"page": 1, "id": "loose", "answer": "into", "area": 1}`, "「見出し」の所（"},
	} {
		got := taking(t, file, folder, "["+c.reply+"]")
		if len(got.Refused) > 0 || len(got.Words) != 1 || got.Words[0].Doubt == nil || got.Words[0].Doubt.ID != "loose" || got.Words[0].Doubt.What == "" || !strings.HasPrefix(got.Words[0].Said, c.said) {
			t.Errorf("%s: %+v", c.reply, got)
		}
	}
	got := taking(t, file, folder, `[{"page": 1, "id": "loose", "answer": "merge"}, {"page": 1, "id": "loose", "answer": "into", "area": 9}, {"page": 1, "id": "gone", "answer": "accept"}, {"page": 1, "id": "loose"}]`)
	if len(got.Refused) != 3 || got.LeftOpen != 1 || len(got.Words) != 0 {
		t.Errorf("answers the doubt does not take: %+v", got)
	}
	if now := readText(t, filepath.Join(out, work.PageFile)); now != handWritten {
		t.Errorf("page.md was changed: %q", now)
	}
	if _, err := CheckPage(file, folder, "", 1, 4); err != nil {
		t.Fatal(err)
	}
	open, err := openDoubts(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, dd := range open {
		if dd.Text("id") == "loose" {
			t.Error("the doubt is open after the words on it were followed")
		}
	}
	if len(open) == 0 {
		t.Error("the other doubt was settled too")
	}
}

// A page built again holds nothing of what was asked, so the words are to be followed again.
func TestBuildOverwritingAPageOpensItsWordsAgain(t *testing.T) {
	file, folder := builtSheet(t)
	taking(t, file, folder, `[{"page": 1, "said": "一"}]`)
	writeText(t, filepath.Join(folder.Page(1), work.PageFile), handWritten)
	if c, err := CheckPage(file, folder, "", 1, 1); err != nil || c.WordsLeft != 0 || len(c.Missing) == 0 {
		t.Fatalf("%+v %v", c, err)
	}
	if kept := readText(t, filepath.Join(folder.Page(1), work.CheckFile)); !strings.Contains(kept, work.PageMark(handWritten)) || !strings.Contains(kept, `"built": 1`) {
		t.Errorf("check kept %s", kept)
	}
	rebuild(t, file, folder)
	if kept := wordsOf(t, folder); len(kept) != 1 || kept[0].Followed {
		t.Errorf("words after a build: %+v", kept)
	}
	if exists(filepath.Join(folder.Page(1), work.CheckFile)) {
		t.Error("what check found of the page.md before is kept")
	}
}

// A page built before build kept marks is known to be changed by hand once its words are followed.
func TestWordsMarkAPageBuiltWithNoMark(t *testing.T) {
	file, folder := builtSheet(t)
	if err := os.Remove(filepath.Join(folder.Page(1), work.PageMarkFile)); err != nil {
		t.Fatal(err)
	}
	taking(t, file, folder, `[{"page": 1, "said": "一"}]`)
	if handEditedOrFail(t, folder.Page(1)) {
		t.Error("a page is hand-edited before the agent changed it")
	}
	writeText(t, filepath.Join(folder.Page(1), work.PageFile), handWritten)
	if !handEditedOrFail(t, folder.Page(1)) {
		t.Error("a page the agent changed is not hand-edited")
	}
}

// What a person writes freely beside a doubt is kept as words on the page, not read as an answer, and the doubt stays
// open until they are followed.
func TestWordsBesideADoubtAreNotAnAnswer(t *testing.T) {
	folder := builtFolder(t, "")
	got, err := TakeReplies(testFile(t, "book.xlsx"), folder, "", []byte(`[{"page": 1, "id": "loose", "said": "この文字は表の注記"}]`))
	if err != nil || len(got.Words) != 1 || len(got.Refused) != 0 {
		t.Fatalf("%+v, %v", got, err)
	}
	if words := wordsOf(t, folder); len(words) != 1 || words[0].Said != "この文字は表の注記" || words[0].Doubt == nil || words[0].Doubt.ID != "loose" {
		t.Errorf("kept %+v", words)
	}
	if answers, err := work.Saved(folder.Page(1)); err != nil || len(answers.Keys) != 0 {
		t.Errorf("answers %v, %v; want none", answers.Keys, err)
	}
	if open, err := openDoubts(folder.Page(1)); err != nil || len(open) != 1 {
		t.Errorf("open doubts %v, %v", open, err)
	}
}

// A note beside a doubt that is closed, or whose id another doubt has now, is kept with the doubt as the person read it,
// and following it closes no other doubt.
func TestWordsBesideAClosedDoubtAreKept(t *testing.T) {
	folder := builtFolder(t, "")
	file := testFile(t, "book.xlsx")
	open, err := openDoubts(folder.Page(1))
	if err != nil || len(open) != 1 {
		t.Fatalf("open doubts %v, %v", open, err)
	}
	what := open[0].Text("what")
	taking(t, file, folder, `[{"page": 1, "id": "loose", "said": "開"}]`)
	replies := `[{"page": 1, "id": "loose", "said": "別", "what": "前の質問"}, {"page": 1, "id": "gone-1", "said": "閉"}]`
	for range 2 { // sent again, they take the place of those kept
		if got := taking(t, file, folder, replies); len(got.Words) != 2 || len(got.Refused) != 0 {
			t.Fatalf("%+v", got)
		}
	}
	var on []work.Asked
	for _, w := range wordsOf(t, folder) {
		on = append(on, *w.Doubt)
	}
	if want := []work.Asked{{ID: "loose", What: what, Picture: "doubt_loose.png"}, {ID: "loose", What: "前の質問"}, {ID: "gone-1"}}; !slices.Equal(on, want) {
		t.Errorf("kept on %+v, want %+v", on, want)
	}
	if err := work.KeepWords(folder.Page(1), wordsOf(t, folder)[1:]); err != nil {
		t.Fatal(err)
	}
	if err := followedUpTo(folder.Page(1), 5); err != nil {
		t.Fatal(err)
	}
	if open, err := openDoubts(folder.Page(1)); err != nil || len(open) != 1 {
		t.Errorf("open doubts %v, %v; want the other one still open", open, err)
	}
	if got := taking(t, file, folder, `[{"page": 1, "id": "loose", "said": "同じ", "what": `+strconv.Quote(what)+`}]`); got.Words[0].Doubt.Picture != "doubt_loose.png" {
		t.Errorf("on the open doubt: %+v", got.Words[0].Doubt)
	}
	if err := followedUpTo(folder.Page(1), 6); err != nil {
		t.Fatal(err)
	}
	if open, err := openDoubts(folder.Page(1)); err != nil || len(open) != 0 {
		t.Errorf("open doubts %v, %v; want none", open, err)
	}
}

// Null is nothing written, and a page holds as many boxes as the app draws on one.
func TestWordsThatHoldNothingOrTooManyBoxesAreRefused(t *testing.T) {
	box := `{"at": [0, 0, 0.5, 0.5], "said": "x"}`
	for reply, why := range map[string]string{
		`{"page": 1, "said": null}`: "nothing was written",
		`{"page": 1, "said": "", "boxes": [{"at": [0, 0, 1, 1], "said": null}]}`:         "nothing was written",
		`{"page": 1, "said": "x", "boxes": [` + strings.Repeat(box+",", 52) + box + `]}`: "52 boxes at most",
	} {
		got, err := TakeReplies(testFile(t, "book.xlsx"), builtFolder(t, ""), "", []byte("["+reply+"]"))
		if err != nil || len(got.Words) > 0 || len(got.Refused) != 1 || !strings.Contains(got.Refused[0], why) {
			t.Errorf("%.60s: %+v, %v", reply, got, err)
		}
	}
}

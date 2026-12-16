package review

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

const reviewed = "# 題\n\n<!-- from: p1s1 -->\n- 増やす[^1]\n- 減らす <!-- from: p1s2 -->\n\n[^1]: 費用は？ <!-- from: p1s2 -->\n"

func workOf(t *testing.T) (Work, string) {
	t.Helper()
	w := Work(t.TempDir())
	if err := w.Keep([]Page{{N: 1, Width: 200, Height: 100, Shapes: []model.Box{{X: 20, Y: 10, W: 100, H: 20}, {X: 20, Y: 50, W: 100, H: 20}}}}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(w.Dir(1), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.Document(1), []byte(reviewed), 0o644); err != nil {
		t.Fatal(err)
	}
	return w, w.Document(1)
}

func TestAMarkIsFoundOnItsPage(t *testing.T) {
	sheet := Page{N: 1, Width: 100, Height: 50, Xs: []float64{0, 10, 30, 100}, Ys: []float64{0, 10, 50}, Merged: []model.Span{{R1: 1, C1: 1, R2: 1, C2: 2}}}
	slide := Page{N: 2, Width: 120, Height: 60, Shapes: []model.Box{{X: 12, Y: 6, W: 60, H: 30}}}
	for mark, want := range map[string]Spot{
		"p1 A1:B1": {1, 0, 0, 0.3, 0.2}, "p1B2": {1, 0.1, 0.2, 0.9, 0.8}, "p2s1": {2, 0.1, 0.1, 0.5, 0.5},
	} {
		if got, ok := SpotOf([]Page{sheet, slide}, mark); !ok || got != want {
			t.Errorf("%s lies at %v %v, not %v", mark, got, ok, want)
		}
	}
	for _, mark := range []string{"p1", "p2s2", "p3 A1", "p0 A1", "x"} {
		if got, ok := SpotOf([]Page{sheet, slide}, mark); ok {
			t.Errorf("%s lies at %v", mark, got)
		}
	}
}

func TestAViewHoldsTheLinesWhereTheyStand(t *testing.T) {
	w, doc := workOf(t)
	v, err := w.View(1)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Spot{{1, 0.1, 0.1, 0.5, 0.2}}; !reflect.DeepEqual(v.Spots[3], want) {
		t.Errorf("line 4 lies at %v, not %v", v.Spots[3], want)
	}
	if strings.Count(v.Body, "\n") != strings.Count(reviewed, "\n") || len(v.Notes) != 1 || v.Notes[0].Line != 7 {
		t.Errorf("lines moved: %q, notes %v", v.Body, v.Notes)
	}
	if _, err := Take(doc, []Comment{{From: 5, To: 5, Said: "x"}}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doc, []byte("# 題\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, err := w.View(1); err != nil || !reflect.DeepEqual(v.Places, map[string]Spot{"p1s2": {1, 0.1, 0.5, 0.5, 0.2}}) {
		t.Errorf("a comment whose lines are gone lies at %v %v", v.Places, err)
	}
}

func TestWhatAPersonSaysIsKeptSentAndAnswered(t *testing.T) {
	w, doc := workOf(t)
	if _, err := Take(doc, []Comment{{From: 4, To: 5, Quote: "増やす", Said: "数を書く"}, {Said: "日付が無い"}, {From: 1, To: 1, Said: "  "}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Take(doc, []Comment{{From: 4, To: 99, Said: "x"}}); err == nil {
		t.Error("lines the document does not have are taken")
	}
	if said, _, err := w.Unanswered(); err != nil || !strings.Contains(said, "無い") {
		t.Errorf("a draft is told of: %s %v", said, err)
	}
	if n, err := w.Send(); err != nil || n != 2 {
		t.Fatalf("sent %d %v", n, err)
	}
	said, _, err := w.Unanswered()
	if err != nil || !strings.Contains(said, "コメント 1: 4-5 行目（p1s1, p1s2）\n- 選んだ文字: 増やす\n- コメント: 数を書く") || !strings.Contains(said, "コメント 2: 文書全体\n- コメント: 日付が無い") {
		t.Errorf("told: %s %v", said, err)
	}
	if err := Answer(doc, "1", "done", "3 台と書いた"); err != nil {
		t.Fatal(err)
	}
	if err := Answer(doc, "9", "done", ""); err == nil {
		t.Error("a comment nobody made is answered")
	}
	all, err := Take(doc, []Comment{{From: 1, To: 1, Said: "題が違う"}})
	if err != nil || len(all) != 3 || all[0].Result != "done" || all[0].Answer != "3 台と書いた" || all[2].ID != 3 || all[2].Sent {
		t.Errorf("kept %v %v", all, err)
	}
	if said, _, _ := w.Unanswered(); !strings.HasPrefix(said, "# コメント 1 件") {
		t.Errorf("one answered is told of again: %s", said)
	}
}

func TestAQuestionAskedBackIsAnswered(t *testing.T) {
	w, doc := workOf(t)
	if _, err := Take(doc, []Comment{{Said: "見やすく"}, {Said: "題が違う"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if err := Answer(doc, "1", "asked", "どこが？"); err != nil {
		t.Fatal(err)
	}
	if _, err := Take(doc, []Comment{{Reply: 2, Said: "x"}}); err == nil {
		t.Error("a comment nothing was asked about is answered")
	}
	if _, err := Take(doc, []Comment{{Reply: 1, Said: "表"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if said, _, err := w.Unanswered(); err != nil || !strings.Contains(said, "コメント 3: コメント 1 への質問の答え\n- 元のコメント: 見やすく\n- 質問: どこが？\n- 答え: 表") {
		t.Errorf("told: %s %v", said, err)
	}
}

func TestAQuestionOfTheAgentsIsAnswered(t *testing.T) {
	w, doc := workOf(t)
	if _, err := Ask(doc, "4-99", "x", nil); err == nil {
		t.Error("a question of lines the document does not have is kept")
	}
	if n, err := Ask(doc, "4-5", "どちらの費用？", []string{"今年", "来年"}); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	v, err := w.View(1)
	if want := []Question{{1, 4, 5, []string{"p1s1", "p1s2"}, "どちらの費用？", []string{"今年", "来年"}}}; err != nil || !reflect.DeepEqual(v.Asked, want) {
		t.Errorf("asked %v %v", v.Asked, err)
	}
	if _, err := Take(doc, []Comment{{Ask: 2, Said: "今年"}}); err == nil {
		t.Error("a question nobody asked is answered")
	}
	if _, err := Take(doc, []Comment{{Ask: 1, Said: "今年"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if said, _, err := w.Unanswered(); err != nil || !strings.Contains(said, "コメント 1: 質問 1 の答え\n- 質問: どちらの費用？\n- 答え: 今年") {
		t.Errorf("told: %s %v", said, err)
	}
}

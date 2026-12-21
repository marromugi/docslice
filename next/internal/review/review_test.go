package review

import (
	"errors"
	"os"
	"reflect"
	"strconv"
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

// shown is the mark of a document as a person has it before them now.
func shown(t *testing.T, doc string) string {
	t.Helper()
	data, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	return markOf(data)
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
	if _, err := Take(doc, shown(t, doc), []Comment{{From: 5, To: 5, Said: "x"}}); err != nil {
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
	if _, err := Take(doc, shown(t, doc), []Comment{{From: 4, To: 5, Quote: "増やす", Said: "数を書く"}, {Said: "日付が無い"}, {From: 1, To: 1, Said: "  "}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Take(doc, shown(t, doc), []Comment{{From: 4, To: 99, Said: "x"}}); err == nil {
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
	all, err := Take(doc, shown(t, doc), []Comment{{From: 1, To: 1, Said: "題が違う"}})
	if err != nil || len(all) != 3 || all[0].Result != "done" || all[0].Answer != "3 台と書いた" || all[2].ID != 3 || all[2].Sent {
		t.Errorf("kept %v %v", all, err)
	}
	if said, _, _ := w.Unanswered(); !strings.HasPrefix(said, "# コメント 1 件") {
		t.Errorf("one answered is told of again: %s", said)
	}
}

func TestAQuestionAskedBackIsAnswered(t *testing.T) {
	w, doc := workOf(t)
	if _, err := Take(doc, shown(t, doc), []Comment{{Said: "見やすく"}, {Said: "題が違う"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if err := Answer(doc, "1", "asked", "どこが？"); err != nil {
		t.Fatal(err)
	}
	if _, err := Take(doc, shown(t, doc), []Comment{{Reply: 1, Said: "表"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if said, _, err := w.Unanswered(); err != nil || !strings.Contains(said, "コメント 3: コメント 1 への返信\n- これまでのやりとり:\n  - コメント 1: 見やすく\n  - コメント 1 への返事（asked）: どこが？\n- 返信: 表") {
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
	if _, err := Take(doc, shown(t, doc), []Comment{{Ask: 2, Said: "今年"}}); err == nil {
		t.Error("a question nobody asked is answered")
	}
	if _, err := Take(doc, shown(t, doc), []Comment{{Ask: 1, Said: "今年"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if said, _, err := w.Unanswered(); err != nil || !strings.Contains(said, "コメント 1: 質問 1 の答え（p1s1, p1s2）\n- 質問: どちらの費用？\n- 答え: 今年") {
		t.Errorf("told: %s %v", said, err)
	}
}

func TestACommentBegunBeforeARewriteIsNotPutOnOtherLines(t *testing.T) {
	_, doc := workOf(t)
	before := shown(t, doc)
	kept, err := Take(doc, before, []Comment{{From: 5, To: 5, Quote: "減らす", Said: "どれだけ？"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doc, []byte("# 題\n\n- 別の行 <!-- from: p1s1 -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Take(doc, before, append(kept, Comment{From: 1, To: 1, Said: "題が違う"})); !errors.Is(err, ErrRewritten) {
		t.Errorf("a comment on lines since rewritten: %v", err)
	}
	if now, err := Comments(doc); err != nil || !reflect.DeepEqual(now, kept) {
		t.Errorf("refusing one changed the others: %v %v", now, err)
	}
	kept[0].Said, kept[0].Marks = "何台？", nil
	now, err := Take(doc, before, append(kept, Comment{Said: "見やすく"}))
	if err != nil || len(now) != 2 || now[0].Said != "何台？" || !reflect.DeepEqual(now[0].Marks, []string{"p1s2"}) || now[1].Said != "見やすく" {
		t.Errorf("one kept before, and one on the whole document: %v %v", now, err)
	}
}

// send keeps and sends one comment more.
func send(t *testing.T, w Work, doc string, m Comment) {
	t.Helper()
	if _, err := Take(doc, shown(t, doc), []Comment{m}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
}

func respond(t *testing.T, doc, id, result, said string) {
	t.Helper()
	if err := Answer(doc, id, result, said); err != nil {
		t.Fatal(err)
	}
}

// heard is the threads of a document, each turn written as its comment's number, with a after it for an answer.
func heard(t *testing.T, doc string) (said []string, open int) {
	t.Helper()
	all, err := Comments(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, thread := range Threads(all) {
		line := ""
		for _, turn := range thread {
			line += strconv.Itoa(turn.Comment.ID)
			if turn.Answer {
				line += "a"
			}
			line += " "
		}
		said, open = append(said, strings.TrimSpace(line)), open+len(Open(thread))
	}
	return said, open
}

func TestARepliedCommentGoesOnAsOneThread(t *testing.T) {
	w, doc := workOf(t)
	send(t, w, doc, Comment{From: 4, To: 4, Quote: "増やす", Said: "数を書く"})
	respond(t, doc, "1", "done", "3 台と書いた")
	send(t, w, doc, Comment{Said: "ほかの話"})
	if err := os.WriteFile(doc, []byte("# 題\n"), 0o644); err != nil { // the lines it was about are gone
		t.Fatal(err)
	}
	send(t, w, doc, Comment{Reply: 1, Said: "単位も\nお願い"})
	said, n, err := w.Unanswered()
	want := "コメント 3: コメント 1 への返信（p1s1）\n- 選んだ文字: 増やす\n- これまでのやりとり:\n  - コメント 1: 数を書く\n  - コメント 1 への返事（done）: 3 台と書いた\n- 返信: 単位も\n  お願い\n"
	if err != nil || n != 2 || !strings.HasSuffix(said, want) {
		t.Errorf("told: %s %v", said, err)
	}
	respond(t, doc, "3", "kept", "資料に無い")
	send(t, w, doc, Comment{Reply: 3, Said: "では戻して"})
	if got, open := heard(t, doc); !reflect.DeepEqual(got, []string{"1 1a 3 3a 4", "2"}) || open != 0 {
		t.Errorf("threads %q, %d open", got, open)
	}
	if said, _, _ := w.Unanswered(); !strings.Contains(said, "  - コメント 3 への返事（kept）: 資料に無い\n- 返信: では戻して") {
		t.Errorf("told: %s", said)
	}
	if err := Answer(doc, "1", "done", "戻した"); err == nil {
		t.Error("an answer replied to is written over")
	}
	respond(t, doc, "4", "done", "")
	respond(t, doc, "4", "done", "戻した")
}

func TestAReplyBeforeTheAnswerComesBeforeIt(t *testing.T) {
	w, doc := workOf(t)
	send(t, w, doc, Comment{Said: "見やすく"})
	if _, err := Take(doc, shown(t, doc), []Comment{{Reply: 2, Said: "x"}}); !errors.Is(err, ErrNotSent) {
		t.Errorf("a reply to a comment not sent: %v", err)
	}
	send(t, w, doc, Comment{Reply: 1, Said: "表だけ"})
	respond(t, doc, "1", "asked", "どの表？")
	if got, open := heard(t, doc); got[0] != "1 2 1a" || open != 1 {
		t.Errorf("thread %q, %d open", got, open)
	}
	if _, err := Take(doc, shown(t, doc), []Comment{{Reply: 1, Said: "上の"}}); err != nil {
		t.Fatal(err)
	}
	if got, open := heard(t, doc); got[0] != "1 2 1a 3" || open != 1 {
		t.Errorf("thread %q, %d open before the reply is sent", got, open)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if got, open := heard(t, doc); got[0] != "1 2 1a 3" || open != 0 {
		t.Errorf("thread %q, %d open", got, open)
	}
}

func TestARecordWithoutTheOrderOfAnswersIsRead(t *testing.T) {
	_, doc := workOf(t)
	for what, text := range map[string]string{
		"comments": `[{"id":1,"said":"見やすく","sent":true},{"id":2,"said":"表","sent":true,"reply":1},{"id":3,"said":"題","sent":true}]`,
		"answers":  `{"1":{"result":"asked","said":"どこが？"},"3":{"result":"asked","said":"どの題？"}}`,
	} {
		if err := os.WriteFile(beside(doc, what), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, open := heard(t, doc); !reflect.DeepEqual(got, []string{"1 1a 2", "3 3a"}) || open != 1 {
		t.Errorf("threads %q, %d open", got, open)
	}
}

func TestOnlyAPageThereAndUnwrittenIsLeftOut(t *testing.T) {
	w, _ := workOf(t)
	if err := w.Keep([]Page{{N: 1}, {N: 2}}); err != nil {
		t.Fatal(err)
	}
	if err := w.Leave(2); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.Left(2)); err != nil {
		t.Errorf("page 2 is not marked left: %v", err)
	}
	for _, n := range []int{1, 3} {
		if err := w.Leave(n); err == nil {
			t.Errorf("page %d was left out", n)
		}
		if _, err := os.Stat(w.Left(n)); err == nil {
			t.Errorf("page %d is marked left", n)
		}
	}
}

func TestAPageNotWrittenTakesCommentsOfAllOfIt(t *testing.T) {
	w, _ := workOf(t)
	if err := w.Keep([]Page{{N: 1}, {N: 2}, {N: 3}, {N: 4, Hidden: true}}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{3, 4} { // as pages makes them
		if err := os.MkdirAll(w.Dir(n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Leave(2); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{2, 3, 4} {
		doc := w.Document(n)
		if _, err := Take(doc, "", []Comment{{From: 1, To: 1, Said: "x"}}); !errors.Is(err, ErrNoLine) {
			t.Errorf("page %d takes a comment of a line it has not: %v", n, err)
		}
		if _, err := Ask(doc, "1", "x", nil); !errors.Is(err, ErrNoLine) {
			t.Errorf("page %d is asked of a line it has not: %v", n, err)
		}
		if _, err := Take(doc, "", []Comment{{Said: "page " + strconv.Itoa(n)}}); err != nil {
			t.Fatalf("page %d: %v", n, err)
		}
		if _, err := Ask(doc, "0", "書く？", nil); err != nil {
			t.Fatalf("page %d: %v", n, err)
		}
		v, err := w.View(n)
		if err != nil || v.Written || v.Mark != "" || v.Body != "" || len(v.Comments) != 1 || len(v.Asked) != 1 {
			t.Errorf("page %d shows %+v %v", n, v, err)
		}
	}
	if v, err := w.View(1); err != nil || !v.Written || v.Mark == "" {
		t.Errorf("a page written shows %+v %v", v, err)
	}
	if n, err := w.Send(); err != nil || n != 3 {
		t.Fatalf("sent %d %v", n, err)
	}
	said, n, err := w.Unanswered()
	for _, want := range []string{"p2/document.md（文書なし: 外したページ） のコメント 1: 文書全体", "p3/document.md（文書なし: まだ書かれていない） のコメント 1", "p4/document.md（文書なし: 資料で隠してあるページ） のコメント 1"} {
		if !strings.Contains(said, want) {
			t.Errorf("not told %q: %s", want, said)
		}
	}
	if n != 3 || err != nil {
		t.Errorf("%d told, %v", n, err)
	}
	if err := Answer(w.Document(2), "1", "done", ""); err != nil {
		t.Error(err)
	}
	if err := os.Symlink("document.md", w.Document(3)); err != nil { // a document that cannot be read is not one not written
		t.Fatal(err)
	}
	if _, _, err := w.Unanswered(); err == nil {
		t.Error("a page whose document cannot be read is told of")
	}
	if _, err := w.View(3); err == nil {
		t.Error("a page whose document cannot be read shows")
	}
	if _, err := Take(w.Document(3), "", []Comment{{Said: "y"}}); err == nil {
		t.Error("a page whose document cannot be read takes a comment")
	}
}

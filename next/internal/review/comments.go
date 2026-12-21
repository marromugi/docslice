package review

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/document"
)

// Comment is what a person says of a piece of a document: of the words they chose, or of a whole block when Quote is
// empty, or of the whole document when From is 0.
type Comment struct {
	ID     int      `json:"id"`
	From   int      `json:"from"` // lines of the document, from 1
	To     int      `json:"to"`
	What   string   `json:"what"` // what the block is, for a person: chart, table
	Quote  string   `json:"quote"`
	Nth    int      `json:"nth"` // which of the places that hold those words, from 0
	Said   string   `json:"said"`
	Marks  []string `json:"marks"` // where in the file those lines come from
	Sent   bool     `json:"sent"`
	Reply  int      `json:"reply"` // the comment sent before that this replies to; 0 for none
	Ask    int      `json:"ask"`   // the agent's own question this answers; 0 for none
	Result string   `json:"result"`
	Answer string   `json:"answer"`
	After  int      `json:"after"` // the last comment sent when it was answered; 0 when that was not recorded
}

// answer is what was done about a comment: done, kept as it was, or asked back; with the words that go with it.
type answer struct {
	Result string `json:"result"`
	Said   string `json:"said"`
	After  int    `json:"after"` // as a Comment's
}

// Question is what the agent asks the person of a piece of a document.
type Question struct {
	ID      int      `json:"id"`
	From    int      `json:"from"` // as a Comment's
	To      int      `json:"to"`
	Marks   []string `json:"marks"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

// Questions reads what the agent asked of a document.
func Questions(doc string) ([]Question, error) {
	all := []Question{}
	return all, read(beside(doc, "questions"), &all)
}

// Ask keeps a question of lines of a document, written 4 or 4-6, or 0 for all of it, and returns its number. Of a page
// not written, only 0.
func Ask(doc, lines, text string, options []string) (int, error) {
	if strings.TrimSpace(text) == "" {
		return 0, errors.New("質問が空")
	}
	_, sources, err := linesOf(doc)
	if err != nil {
		return 0, err
	}
	first, last, ranged := strings.Cut(lines, "-")
	if !ranged {
		last = first
	}
	from, err1 := strconv.Atoi(first)
	to, err2 := strconv.Atoi(last)
	if err1 != nil || err2 != nil || from < 0 || to < from || to > len(sources) {
		return 0, fmt.Errorf("%w: %s", ErrNoLine, lines)
	}
	all, err := Questions(doc)
	if err != nil {
		return 0, err
	}
	if options == nil {
		options = []string{}
	}
	all = append(all, Question{len(all) + 1, from, to, marksOf(sources, from, to), text, options})
	return len(all), keep(beside(doc, "questions"), all)
}

// marksOf are the marks of lines from to to, each once.
func marksOf(sources [][]string, from, to int) []string {
	marks := []string{}
	for l := max(from, 1); l <= to; l++ {
		for _, mark := range sources[l-1] {
			if !slices.Contains(marks, mark) {
				marks = append(marks, mark)
			}
		}
	}
	return marks
}

// linesOf reads a page's document and the marks of each of its lines: none, and no text, when it was not written.
func linesOf(doc string) ([]byte, [][]string, error) {
	data, err := os.ReadFile(doc)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return data, document.Sources(strings.ReplaceAll(string(data), "\r\n", "\n")), nil
}

func beside(doc, what string) string {
	return strings.TrimSuffix(doc, filepath.Ext(doc)) + "." + what + ".json"
}

// Comments reads the comments on a document with what was done about each.
func Comments(doc string) ([]Comment, error) {
	all, answers := []Comment{}, map[string]answer{}
	if err := errors.Join(read(beside(doc, "comments"), &all), read(beside(doc, "answers"), &answers)); err != nil {
		return nil, err
	}
	for i := range all {
		a := answers[strconv.Itoa(all[i].ID)]
		all[i].Result, all[i].Answer, all[i].After = a.Result, a.Said, a.After
	}
	return all, nil
}

// Take puts what a person has written so far in place of what they had not sent. mark is the Mark of the document they
// had before them: a new comment on a document rewritten since is refused, for its lines name something else there.
// One kept before stays as it is. A page not written takes comments of the whole of it.
func Take(doc, mark string, drafts []Comment) ([]Comment, error) {
	data, sources, err := linesOf(doc)
	if err != nil {
		return nil, err
	}
	all, err := Comments(doc)
	if err != nil {
		return nil, err
	}
	asked, err := Questions(doc)
	if err != nil {
		return nil, err
	}
	kept := map[int]Comment{}
	for _, m := range all {
		if !m.Sent {
			kept[m.ID] = m
		}
	}
	all = slices.DeleteFunc(all, func(m Comment) bool { return !m.Sent })
	last := 0
	for _, m := range all {
		last = max(last, m.ID)
	}
	for _, m := range drafts {
		if strings.TrimSpace(m.Said) == "" {
			continue
		}
		before, again := kept[m.ID]
		if again {
			before.Said = m.Said
			m = before
		} else if data != nil && markOf(data) != mark && m.From > 0 {
			return nil, ErrRewritten
		} else if m.From < 0 || m.To < m.From || m.To > len(sources) {
			return nil, fmt.Errorf("%w: %d-%d", ErrNoLine, m.From, m.To)
		}
		if m.Reply != 0 && !slices.ContainsFunc(all, func(q Comment) bool { return q.ID == m.Reply && q.Sent }) {
			return nil, fmt.Errorf("%w: %d", ErrNotSent, m.Reply)
		}
		if m.Ask != 0 && !slices.ContainsFunc(asked, func(q Question) bool { return q.ID == m.Ask }) {
			return nil, fmt.Errorf("%w: 質問 %d", ErrNotAsked, m.Ask)
		}
		if !again {
			m.Marks = marksOf(sources, m.From, m.To)
		}
		last++
		m.ID, m.Sent, m.Result, m.Answer, m.After = last, false, "", "", 0
		all = append(all, m)
	}
	return all, keep(beside(doc, "comments"), all)
}

var (
	ErrNoLine    = errors.New("文書に無い行")
	ErrNotSent   = errors.New("送られていないコメント")
	ErrNotAsked  = errors.New("質問していない番号")
	ErrRewritten = errors.New("文書が書き直されている")
)

// Send closes the drafts on every page's document, and returns how many there were.
func (w Work) Send() (int, error) {
	pages, err := w.Pages()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, p := range pages {
		all, err := Comments(w.Document(p.N))
		if err != nil {
			return n, err
		}
		now := 0
		for i := range all {
			if !all[i].Sent {
				all[i].Sent = true
				now++
			}
		}
		if now == 0 {
			continue
		}
		if err := keep(beside(w.Document(p.N), "comments"), all); err != nil {
			return n, err
		}
		n += now
	}
	return n, nil
}

// Unanswered says the comments sent that nothing was done about yet, for the one who is to act on them, and how many.
func (w Work) Unanswered() (said string, count int, err error) {
	pages, err := w.Pages()
	if err != nil {
		return "", 0, err
	}
	out, n := "", 0
	for _, p := range pages {
		doc := w.Document(p.N)
		all, err := Comments(doc)
		if err != nil {
			return "", 0, err
		}
		var now []Comment
		for _, m := range all {
			if m.Sent && m.Result == "" {
				now = append(now, m)
			}
		}
		if len(now) > 0 {
			asked, err := Questions(doc)
			if err != nil {
				return "", 0, err
			}
			where, err := w.unwritten(p)
			if err != nil {
				return "", 0, err
			}
			out, n = out+told(doc+where, now, all, asked), n+len(now)
		}
	}
	if n == 0 {
		return "# 返事をしていないコメントは無い\n", 0, nil
	}
	return fmt.Sprintf("# コメント %d 件\n%s", n, out), n, nil
}

// unwritten says what stands in place of a page's document when it has none, and nothing when it has one.
func (w Work) unwritten(p Page) (string, error) {
	for _, at := range []struct{ path, said string }{{w.Document(p.N), ""}, {w.Left(p.N), "（文書なし: 外したページ）"}} {
		_, err := os.Stat(at.path)
		if err == nil {
			return at.said, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	if p.Hidden {
		return "（文書なし: 資料で隠してあるページ）", nil
	}
	return "（文書なし: まだ書かれていない）", nil
}

// Answer keeps what was done about a comment, for the person who wrote it. An answer somebody replied to since stays as
// it is.
func Answer(doc, id, result, said string) error {
	switch {
	case result != "done" && result != "kept" && result != "asked":
		return fmt.Errorf("%q ではなく、done（直した）、kept（そのままにした）、asked（聞き返す）のどれか", result)
	case result != "done" && said == "":
		return fmt.Errorf("%s には、理由か質問も書く", result)
	}
	all, err := Comments(doc)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(all, func(m Comment) bool { return strconv.Itoa(m.ID) == id && m.Sent }) {
		return fmt.Errorf("%s に、送られたコメント %s は無い", doc, id)
	}
	after := 0
	for _, m := range all {
		if m.Sent {
			after = max(after, m.ID)
		}
	}
	for _, thread := range Threads(all) {
		answered := false
		for _, t := range thread {
			answered = answered || t.Answer && strconv.Itoa(t.Comment.ID) == id
			if answered && !t.Answer && t.Comment.Sent {
				return fmt.Errorf("コメント %s への返事には、もう返信 %d が付いている。返事は %d に書く", id, t.Comment.ID, t.Comment.ID)
			}
		}
	}
	answers := map[string]answer{}
	if err := read(beside(doc, "answers"), &answers); err != nil {
		return err
	}
	answers[id] = answer{result, said, after}
	return keep(beside(doc, "answers"), answers)
}

func indent(s, by string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n"+by)
}

// told is the comments sent, for the one who is to act on them, each with what was said in its thread before. all and
// asked hold that.
func told(where string, now, all []Comment, asked []Question) string {
	threads := Threads(all)
	var b strings.Builder
	for _, m := range now {
		thread := threads[slices.IndexFunc(threads, func(turns []Turn) bool {
			return slices.ContainsFunc(turns, func(t Turn) bool { return t.Comment.ID == m.ID })
		})]
		first := thread[0].Comment // what the thread is about
		q := slices.IndexFunc(asked, func(q Question) bool { return first.Ask != 0 && q.ID == first.Ask })
		marks := first.Marks
		if q >= 0 {
			marks = asked[q].Marks
		}
		at, label := "文書全体", "コメント"
		if m.Reply != 0 {
			at, label = fmt.Sprintf("コメント %d への返信", m.Reply), "返信"
		} else if m.Ask != 0 {
			at, label = fmt.Sprintf("質問 %d の答え", m.Ask), "答え"
		} else if m.From > 0 {
			at = fmt.Sprintf("%d 行目", m.From)
			if m.To > m.From {
				at = fmt.Sprintf("%d-%d 行目", m.From, m.To)
			}
		}
		fmt.Fprintf(&b, "\n## %s のコメント %d: %s", where, m.ID, at)
		if len(marks) > 0 {
			fmt.Fprintf(&b, "（%s）", strings.Join(marks, ", "))
		}
		b.WriteString("\n")
		if first.Quote != "" {
			fmt.Fprintf(&b, "- 選んだ文字: %s\n", indent(first.Quote, "  "))
		} else if first.What != "" {
			fmt.Fprintf(&b, "- 選んだもの: %s\n", first.What)
		}
		if q >= 0 {
			fmt.Fprintf(&b, "- 質問: %s\n", indent(asked[q].Text, "  "))
		}
		if first.ID != m.ID {
			b.WriteString("- これまでのやりとり:\n")
			for _, t := range thread {
				if t.Comment.ID >= m.ID {
					continue
				}
				if t.Answer {
					fmt.Fprintf(&b, "  - コメント %d への返事（%s）: %s\n", t.Comment.ID, t.Comment.Result, indent(t.Comment.Answer, "    "))
				} else {
					fmt.Fprintf(&b, "  - コメント %d: %s\n", t.Comment.ID, indent(t.Comment.Said, "    "))
				}
			}
		}
		fmt.Fprintf(&b, "- %s: %s\n", label, indent(m.Said, "  "))
	}
	return b.String()
}

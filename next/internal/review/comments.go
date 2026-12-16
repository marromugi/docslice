package review

import (
	"errors"
	"fmt"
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
	Reply  int      `json:"reply"` // the comment whose question this answers; 0 for none
	Ask    int      `json:"ask"`   // the agent's own question this answers; 0 for none
	Result string   `json:"result"`
	Answer string   `json:"answer"`
}

// answer is what was done about a comment: done, kept as it was, or asked back; with the words that go with it.
type answer struct {
	Result string `json:"result"`
	Said   string `json:"said"`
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

// Ask keeps a question of lines of a document, written 4 or 4-6, or 0 for all of it, and returns its number.
func Ask(doc, lines, text string, options []string) (int, error) {
	if strings.TrimSpace(text) == "" {
		return 0, errors.New("質問が空")
	}
	data, err := os.ReadFile(doc)
	if err != nil {
		return 0, err
	}
	sources := document.Sources(strings.ReplaceAll(string(data), "\r\n", "\n"))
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
		all[i].Result, all[i].Answer = a.Result, a.Said
	}
	return all, nil
}

// Take puts what a person has written so far in place of what they had not sent. mark is the Mark of the document they
// had before them: a new comment on a document rewritten since is refused, for its lines name something else there.
// One kept before stays as it is.
func Take(doc, mark string, drafts []Comment) ([]Comment, error) {
	data, err := os.ReadFile(doc)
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
	sources := document.Sources(strings.ReplaceAll(string(data), "\r\n", "\n"))
	for _, m := range drafts {
		if strings.TrimSpace(m.Said) == "" {
			continue
		}
		before, again := kept[m.ID]
		if again {
			before.Said = m.Said
			m = before
		} else if markOf(data) != mark && m.From > 0 {
			return nil, ErrRewritten
		} else if m.From < 0 || m.To < m.From || m.To > len(sources) {
			return nil, fmt.Errorf("%w: %d-%d", ErrNoLine, m.From, m.To)
		}
		if m.Reply != 0 && !slices.ContainsFunc(all, func(q Comment) bool { return q.ID == m.Reply && q.Sent && q.Result == "asked" }) {
			return nil, fmt.Errorf("%w: %d", ErrNotAsked, m.Reply)
		}
		if m.Ask != 0 && !slices.ContainsFunc(asked, func(q Question) bool { return q.ID == m.Ask }) {
			return nil, fmt.Errorf("%w: 質問 %d", ErrNotAsked, m.Ask)
		}
		if !again {
			m.Marks = marksOf(sources, m.From, m.To)
		}
		last++
		m.ID, m.Sent, m.Result, m.Answer = last, false, "", ""
		all = append(all, m)
	}
	return all, keep(beside(doc, "comments"), all)
}

var (
	ErrNoLine    = errors.New("文書に無い行")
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
			out, n = out+told(doc, now, all, asked), n+len(now)
		}
	}
	if n == 0 {
		return "# 返事をしていないコメントは無い\n", 0, nil
	}
	return fmt.Sprintf("# コメント %d 件\n%s", n, out), n, nil
}

// Answer keeps what was done about a comment, for the person who wrote it.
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
	answers := map[string]answer{}
	if err := read(beside(doc, "answers"), &answers); err != nil {
		return err
	}
	answers[id] = answer{result, said}
	return keep(beside(doc, "answers"), answers)
}

// told is the comments sent, for the one who is to act on them. all holds what they may answer.
func told(where string, now, all []Comment, asked []Question) string {
	var b strings.Builder
	for _, m := range now {
		at := "文書全体"
		if m.Reply != 0 {
			at = fmt.Sprintf("コメント %d への質問の答え", m.Reply)
		} else if m.Ask != 0 {
			at = fmt.Sprintf("質問 %d の答え", m.Ask)
		} else if m.From > 0 {
			at = fmt.Sprintf("%d 行目", m.From)
			if m.To > m.From {
				at = fmt.Sprintf("%d-%d 行目", m.From, m.To)
			}
		}
		fmt.Fprintf(&b, "\n## %s のコメント %d: %s", where, m.ID, at)
		if len(m.Marks) > 0 {
			fmt.Fprintf(&b, "（%s）", strings.Join(m.Marks, ", "))
		}
		b.WriteString("\n")
		indent := func(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n  ") }
		if i := slices.IndexFunc(all, func(q Comment) bool { return q.ID == m.Reply }); i >= 0 {
			fmt.Fprintf(&b, "- 元のコメント: %s\n- 質問: %s\n", indent(all[i].Said), indent(all[i].Answer))
		}
		if i := slices.IndexFunc(asked, func(q Question) bool { return q.ID == m.Ask }); i >= 0 {
			fmt.Fprintf(&b, "- 質問: %s\n", indent(asked[i].Text))
		}
		if m.Quote != "" {
			fmt.Fprintf(&b, "- 選んだ文字: %s\n", indent(m.Quote))
		} else if m.What != "" {
			fmt.Fprintf(&b, "- 選んだもの: %s\n", m.What)
		}
		label := "コメント"
		if m.Reply != 0 || m.Ask != 0 {
			label = "答え"
		}
		fmt.Fprintf(&b, "- %s: %s\n", label, indent(m.Said))
	}
	return b.String()
}

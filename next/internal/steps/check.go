package steps

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/work"
)

// Lost is a text the file has that a draft holds fewer times than the page.md before it.
type Lost struct {
	Text       string
	Now, Built int
}

// Checked is what comparing a draft with the file's texts and with page.md found.
type Checked struct {
	Texts   int      // how many texts the file has on the page
	Missing []Lost   // in page.md and not, or fewer times, in the draft: it may be meant to go
	Cut     []string // in the draft in pieces, as a text taken apart is

	Unfounded []Unfounded // in the draft and in no source: page.md is not written with any

	Taken     bool // the draft is page.md now
	WordsLeft int  // the number of the last of the page's words not followed yet; 0 when every one is
}

// CheckPage compares the draft of a page's page.md with the texts the file has on the page, with page.md, and with what
// people wrote of the page. followed says that the draft follows the page's words up to that number, and puts it in the
// place of page.md unless it holds a text of no source; 0 only compares. What was missing is kept for the screen.
func CheckPage(file string, folder work.Folder, drawerName string, number, followed int) (*Checked, error) {
	out := folder.Page(number)
	page, draft := filepath.Join(out, work.PageFile), filepath.Join(out, work.DraftFile)
	was, err := readFile(page)
	if err != nil {
		return nil, err
	}
	text, err := readFile(draft)
	if err != nil {
		return nil, err
	}
	words, err := work.PageWords(out)
	if err != nil {
		return nil, err
	}
	texts, beside, err := fileTexts(file, folder, drawerName, number)
	if err != nil {
		return nil, err
	}
	done := checked(texts, string(was), string(text))
	others := append(beside, unitsOf(string(was))...)
	for _, w := range words {
		others = append(others, w.Said)
		for _, b := range w.Boxes {
			others = append(others, b.Said)
		}
		for _, l := range w.Lines {
			others = append(others, l.Said)
		}
	}
	done.Unfounded = sourcesOf(texts, others...).unfounded(string(text))
	if followed > 0 && len(done.Unfounded) == 0 {
		if err := takeDraft(out, string(text), followed, done); err != nil {
			return nil, err
		}
	}
	done.WordsLeft, err = work.WordsLeft(out)
	return done, err
}

// takeDraft puts a draft in the place of page.md and marks the words it follows.
func takeDraft(out, text string, followed int, done *Checked) error {
	kept, err := work.PageWords(out)
	if err != nil {
		return err
	}
	if err := markFollowed(kept, followed); err != nil {
		return err
	}
	page, draft := filepath.Join(out, work.PageFile), filepath.Join(out, work.DraftFile)
	before, err := os.Stat(page)
	if err != nil {
		return err
	}
	written, err := os.Stat(draft)
	if err != nil {
		return err
	}
	if before.ModTime().After(written.ModTime()) {
		return refuse("%s was changed after %s was written; write the draft again from it", work.PageFile, work.DraftFile)
	}
	missing := make([]any, len(done.Missing))
	for i, m := range done.Missing {
		missing[i] = pyjson.Object{{Key: "text", Value: m.Text}, {Key: "now", Value: m.Now}, {Key: "built", Value: m.Built}}
	}
	if err := work.WriteJSON(filepath.Join(out, work.CheckFile), pyjson.Object{{Key: "page_md", Value: work.PageMark(text)}, {Key: "missing", Value: missing}}); err != nil {
		return err
	}
	if err := os.Rename(draft, page); err != nil {
		return err
	}
	done.Taken = true
	return work.KeepWords(out, kept)
}

// fileTexts returns every text the file has on a page, and what it has beside them: the page's name, the text of its
// layout, and the text of each shape as one.
func fileTexts(file string, folder work.Folder, drawerName string, number int) (texts, beside []string, err error) {
	r, err := openBuiltToRead(drawerName, file, folder)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	page, err := r.Page(number)
	if err != nil {
		return nil, nil, err
	}
	beside = []string{page.Name}
	for _, s := range page.Shapes {
		beside = append(beside, s.Text)
	}
	for _, b := range page.BackdropTexts {
		beside = append(beside, b.Text)
	}
	return textsOf(page), beside, nil
}

// textsOf returns every text the file has on a page: its paragraphs, and the cells of its tables and of its sheet.
func textsOf(page *model.Page) []string {
	var out []string
	for _, p := range page.Paragraphs {
		out = append(out, p.Text)
	}
	for _, t := range page.Tables {
		for _, row := range t.Rows {
			out = append(out, row...)
		}
	}
	if page.Cells != nil {
		for _, c := range page.Cells.Text.Keys() {
			t, _ := page.Cells.Text.Get(c)
			out = append(out, t)
		}
	}
	return out
}

// unmarked is a text as it is looked for in Markdown: without the marks that can stand in one, and without white space
// but between two numbers or two Latin words, which would read as one.
func unmarked(s string) string {
	s = strings.NewReplacer("<br>", " ", "<br/>", " ", "*", "", "\\", "", "|", "", "／", "").Replace(s)
	var out []rune
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && len(out) > 0 && latin(r) != 0 && latin(r) == latin(out[len(out)-1]) {
			out = append(out, ' ')
		}
		out, space = append(out, r), false
	}
	return string(out)
}

// latin tells ASCII digits (1) and letters (2) from everything else (0).
func latin(r rune) int {
	switch {
	case '0' <= r && r <= '9':
		return 1
	case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z':
		return 2
	}
	return 0
}

// apart stands in Markdown where no text goes on: between two cells, and where a text already found was.
const apart = "\x00"

// pictureFile is where a picture of Markdown names its file, which is no text of the page.
var pictureFile = regexp.MustCompile(`(!\[[^\]]*\])\([^()\s]*\)`)

// unmarkedPage is page.md as the texts are looked for in it. No text runs from one cell of a table into the next.
func unmarkedPage(markdown string) string {
	lines := strings.Split(pictureFile.ReplaceAllString(markdown, "$1"), "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			lines[i] = strings.ReplaceAll(strings.ReplaceAll(line, `\|`, ""), "|", apart)
		}
	}
	return unmarked(strings.Join(lines, "\n"))
}

// checked looks for the texts from the longest to the shortest and takes each out where it is found, so that "10" is
// not found in the "100" of another cell.
func checked(texts []string, built, now string) *Checked {
	built, now = unmarkedPage(built), unmarkedPage(now)
	out := &Checked{}
	times, first := map[string]int{}, map[string]string{}
	var order []string
	for _, t := range texts {
		b := unmarked(t)
		if b == "" {
			continue
		}
		out.Texts++
		if times[b]++; times[b] == 1 {
			order, first[b] = append(order, b), t
		}
	}
	longest := slices.Clone(order)
	slices.SortStableFunc(longest, func(a, b string) int { return len(b) - len(a) })
	was, is := map[string]int{}, map[string]int{}
	for _, b := range longest {
		was[b], is[b] = min(times[b], strings.Count(built, b)), strings.Count(now, b)
		built, now = strings.Replace(built, b, apart, times[b]), strings.Replace(now, b, apart, times[b])
	}
	for _, b := range order {
		switch {
		case is[b] >= was[b]:
		case is[b] == 0 && inPieces(b, now):
			out.Cut = append(out.Cut, first[b])
		case was[b] > 0:
			out.Missing = append(out.Missing, Lost{first[b], is[b], was[b]})
		}
	}
	return out
}

// inPieces says whether text, cut in two to four pieces of two characters or more, is in now.
func inPieces(text, now string) bool {
	rest := []rune(text)
	for n := 0; n < 4; n++ {
		k := len(rest)
		for k > 1 && !strings.Contains(now, string(rest[:k])) {
			k--
		}
		if k < 2 {
			return false
		}
		if rest = []rune(strings.TrimPrefix(string(rest[k:]), " ")); len(rest) == 0 {
			return true
		}
	}
	return false
}

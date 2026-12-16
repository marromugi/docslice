package steps

import (
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/work"
	"github.com/marromugi/docslice/internal/write"
)

// Lost is a text the file has that page.md holds fewer times than the one build writes.
type Lost struct {
	Text       string
	Now, Built int
}

// Checked is what comparing a page.md with the file's texts found. It is for whoever wrote page.md again to look at:
// a text may be gone because it was meant to go.
type Checked struct {
	Texts    int      // how many texts the file has on the page
	Missing  []Lost   // in build's page.md and not, or fewer times, in this one
	Cut      []string // in this one in pieces, as a text taken apart is
	NotBuilt []string // in neither: the document shows them in a picture, or leaves them out

	WordsLeft int // the number of the last of the page's words not followed yet; 0 when every one is
}

// CheckPage compares the page.md a page has now with the texts the file has on the page, and with the page.md build
// writes of it, and keeps what is missing for the screen to show. followed says that the agent has followed the page's
// words up to that number; 0 says nothing. The doubts those words answered are then settled.
func CheckPage(file string, folder work.Folder, drawerName string, number, followed int) (*Checked, error) {
	out := folder.Page(number)
	text, err := readFile(filepath.Join(out, work.PageFile))
	if err != nil {
		return nil, err
	}
	done, err := compared(file, folder, drawerName, number, string(text))
	if err != nil {
		return nil, err
	}
	missing := make([]any, len(done.Missing))
	for i, m := range done.Missing {
		missing[i] = pyjson.Object{{Key: "text", Value: m.Text}, {Key: "now", Value: m.Now}, {Key: "built", Value: m.Built}}
	}
	if err := work.WriteJSON(filepath.Join(out, work.CheckFile), pyjson.Object{{Key: "page_md", Value: work.PageMark(string(text))}, {Key: "missing", Value: missing}}); err != nil {
		return nil, err
	}
	if followed > 0 {
		if err := followedUpTo(out, followed); err != nil {
			return nil, err
		}
	}
	done.WordsLeft, err = work.WordsLeft(out)
	return done, err
}

func compared(file string, folder work.Folder, drawerName string, number int, text string) (*Checked, error) {
	out := folder.Page(number)
	r, d, err := openBuilt(drawerName, file, folder)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if !exists(filepath.Join(out, work.AreasFile)) { // a sheet that is a chart: build writes no text of the file
		return &Checked{}, nil
	}
	page, p, _, err := placePage(r, d, file, number, folder, func() (int, error) { return 0, nil })
	if err != nil {
		return nil, err
	}
	return checked(textsOf(page), p.markdown, text), nil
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

// unmarked is Markdown or a text as the two are compared: without white space and the marks that can stand in a text.
func unmarked(s string) string {
	return write.Bare(strings.NewReplacer("<br>", "", "<br/>", "", "*", "", "\\", "").Replace(s))
}

func checked(texts []string, built, now string) *Checked {
	built, now = unmarked(built), unmarked(now)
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
	for _, b := range order {
		was, is := min(times[b], strings.Count(built, b)), strings.Count(now, b)
		switch {
		case is >= max(was, 1):
		case is == 0 && inPieces(b, now):
			out.Cut = append(out.Cut, first[b])
		case was == 0:
			out.NotBuilt = append(out.NotBuilt, first[b])
		default:
			out.Missing = append(out.Missing, Lost{first[b], is, was})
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
		if rest = rest[k:]; len(rest) == 0 {
			return true
		}
	}
	return false
}

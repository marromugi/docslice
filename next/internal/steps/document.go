package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/work"
)

// Count is how much of the file's text went one way.
type Count struct {
	What string
	N    int
}

// Document is what joining the built pages made.
type Document struct {
	Pages      int
	NotBuilt   []int
	LeftOut    []int // hidden sheets that are not read
	Doubts     int
	DoubtPages int
	Flows      int
	Text       []Count // where the file's text went, over the whole file
	WordsLeft  []WordsLeft
}

// WordsLeft is a page a person's words are not followed on yet, up to the one numbered Last.
type WordsLeft struct{ Page, Last int }

// pictures are the pictures a page's Markdown names, which the document reaches through the page's folder.
var pictures = regexp.MustCompile(`(!\[[^\]]*\]\()((?:(?:area|note)_[0-9]+\.png|chart\.png|flow_[0-9]+\.svg)\))`)

func inFolder(markdown string, number int) string {
	return pictures.ReplaceAllString(markdown, fmt.Sprintf("${1}p%d/${2}", number))
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// report reads a page's doubts.json.
func report(out string) (pyjson.Object, error) {
	data, err := os.ReadFile(filepath.Join(out, work.ReportFile))
	if err != nil {
		return nil, err
	}
	v, err := pyjson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(out, work.ReportFile), err)
	}
	obj, ok := v.(pyjson.Object)
	if !ok {
		return nil, fmt.Errorf("%s is not an object", filepath.Join(out, work.ReportFile))
	}
	return obj, nil
}

func doubtful(report pyjson.Object) map[int]bool {
	out := map[int]bool{}
	for _, d := range report.List("doubts") {
		dd, _ := d.(pyjson.Object)
		for _, n := range dd.List("areas") {
			if k, ok := n.(int); ok {
				out[k] = true
			}
		}
	}
	return out
}

// MakeDocument joins the built pages into WORK/document.md and WORK/doubts.json.
// A page that is not built, or whose areas are newer than its document, is named and not passed over.
func MakeDocument(file string, folder work.Folder, hidden, drawer string) (*Document, error) {
	r, err := openBuiltToRead(drawer, file, folder)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if hidden != "" {
		if err := folder.SayHidden(hidden); err != nil {
			return nil, err
		}
	}
	chosen, err := choose(r, folder, "")
	if err != nil {
		return nil, err
	}
	titles, err := r.Titles()
	if err != nil {
		return nil, err
	}
	doc := &Document{Pages: len(chosen.Pages), LeftOut: chosen.LeftOut}
	var md []string
	var left []pyjson.Object
	totals := pyjson.Object{}
	for _, n := range chosen.Pages {
		out := folder.Page(n)
		md = append(md, fmt.Sprintf("<!-- page %d -->", n))
		if titles != nil {
			md = append(md, "", fmt.Sprintf("# シート %d: %s", n, titles[n-1]))
		}
		built, errBuilt := os.Stat(filepath.Join(out, work.PageFile))
		said, errSaid := os.Stat(filepath.Join(out, work.AreasFile))
		if errBuilt != nil || errSaid == nil && said.ModTime().After(built.ModTime()) {
			doc.NotBuilt = append(doc.NotBuilt, n)
			md = append(md, "", "（このページはまだ作られていない）", "")
			continue
		}
		last, err := work.WordsLeft(out)
		if err != nil {
			return nil, err
		}
		if last > 0 {
			doc.WordsLeft = append(doc.WordsLeft, WordsLeft{n, last})
		}
		text, err := os.ReadFile(filepath.Join(out, work.PageFile))
		if err != nil {
			return nil, err
		}
		page := string(text)
		if titles != nil {
			page = strings.ReplaceAll(page, "\n## ", "\n### ")
		}
		md = append(md, "", strings.Trim(inFolder(page, n), "\n"), "")
		rep, err := report(out)
		if err != nil {
			return nil, err
		}
		for _, d := range rep.List("doubts") {
			dd, _ := d.(pyjson.Object)
			left = append(left, dd.Set("page", n).Set("picture", fmt.Sprintf("p%d/doubt_%s.png", n, dd.Text("id"))))
		}
		for _, v := range rep.List("areas") { // a sheet that is a chart and nothing else has none (docslice#3)
			a, _ := v.(pyjson.Object)
			k, _ := a.Int("n")
			if exists(filepath.Join(out, fmt.Sprintf("flow_%d.json", k))) {
				doc.Flows++
			}
		}
		counts, _ := rep.Lookup("text").(pyjson.Object)
		for _, m := range counts { // where the file's text went, over the whole file
			v, _ := m.Value.(int)
			had, _ := totals.Int(m.Key)
			totals = totals.Set(m.Key, had+v)
		}
	}
	dir := string(folder)
	if err := os.WriteFile(filepath.Join(dir, "document.md"), []byte(strings.TrimRight(strings.Join(md, "\n"), "\n")+"\n"), 0o644); err != nil {
		return nil, err
	}
	ints := func(ns []int) []int {
		if ns == nil {
			return []int{}
		}
		return ns
	}
	doubts := make([]any, len(left))
	onPages := map[any]bool{}
	for i, dd := range left {
		doubts[i], onPages[dd.Lookup("page")] = dd, true
	}
	if err := work.WriteJSON(filepath.Join(dir, work.ReportFile), pyjson.Object{{Key: "pages", Value: doc.Pages}, {Key: "not_built", Value: ints(doc.NotBuilt)},
		{Key: "hidden_sheets_left_out", Value: ints(doc.LeftOut)}, {Key: "text", Value: totals}, {Key: "doubts", Value: doubts}}); err != nil {
		return nil, err
	}
	doc.Doubts, doc.DoubtPages = len(left), len(onPages)
	for _, m := range totals {
		n, _ := m.Value.(int)
		doc.Text = append(doc.Text, Count{m.Key, n})
	}
	return doc, nil
}

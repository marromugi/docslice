package main

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	slash "path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/review"
)

// fileLink is where Markdown or HTML names another file.
var fileLink = regexp.MustCompile(`(\]\()([^)\s]+)(\))|((?:src|href)=")([^"]+)(")`)

// joiner writes the documents of a file's pages as one, with the files they name beside it.
type joiner struct {
	dir    string
	notes  int
	copied map[string]string // what each file taken is called beside the joined document
	taken  map[string]string // the file each of those names holds
}

// joinPages joins the documents of a work folder's pages, in the file's order, and returns where the whole is. A page
// with no document is not skipped: a hidden comment stands in its place and says what the folder records of it. It joins
// nothing while a comment sent has no answer: the whole is written only once every comment is settled.
func joinPages(w review.Work) (string, error) {
	pages, err := w.Pages()
	if err != nil {
		return "", err
	}
	said, n, err := w.Unanswered()
	if err != nil {
		return "", err
	}
	if n > 0 {
		return "", fmt.Errorf("返事をしていないコメントが %d 件あるので、つながない。どれにも docslice answer で返事を残してから、もう一度つなぐ\n\n%s", n, said)
	}
	var parts []part
	written := 0
	for _, p := range pages {
		if _, err := os.Stat(w.Document(p.N)); err == nil {
			parts = append(parts, part{doc: w.Document(p.N)})
			written++
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		mark, err := unwritten(w, p)
		if err != nil {
			return "", err
		}
		parts = append(parts, part{mark: mark})
	}
	if written == 0 {
		return "", fmt.Errorf("%s に、ページの文書が無い", w)
	}
	return w.Whole(), join(w.Whole(), parts)
}

// part is one page of the whole: its document, or the mark standing where a page has none.
type part struct {
	doc  string
	mark string
}

// unwritten is the hidden comment for a page with no document: what the work folder records of it, and nothing more.
func unwritten(w review.Work, p review.Page) (string, error) {
	at := fmt.Sprintf("p%d", p.N)
	if p.Name != "" {
		at += " 「" + p.Name + "」"
	}
	why, err := absence(w, p)
	if err != nil {
		return "", err
	}
	if why != "" {
		why = "（" + why + "）"
	}
	return "<!-- " + at + ": 文書なし" + why + " -->", nil
}

// absence is why a page has no document, as the work folder records it: "" when it records nothing.
func absence(w review.Work, p review.Page) (string, error) {
	if _, err := os.Stat(w.Left(p.N)); err == nil {
		return "書くことが無いとして外した", nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if p.Hidden {
		return "非表示", nil
	}
	return "", nil
}

// join puts documents one after another. Notes are numbered anew through all of them, and a file whose name another has
// taken gets one of its own.
func join(out string, parts []part) error {
	j := joiner{dir: filepath.Dir(out), copied: map[string]string{}, taken: map[string]string{}}
	for _, p := range parts {
		if p.doc == "" {
			continue
		}
		a, err := filepath.Abs(p.doc)
		if err != nil {
			return err
		}
		if b, err := filepath.Abs(out); err != nil || a == b {
			return fmt.Errorf("%s は、つなぐ文書の 1 つになっている。-o は別の場所にする", out)
		}
	}
	var texts []string
	for i, p := range parts {
		if p.doc == "" {
			texts = append(texts, p.mark)
			continue
		}
		data, err := os.ReadFile(p.doc)
		if err != nil {
			return err
		}
		text := strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
		if text == "" {
			return fmt.Errorf("%s は空", p.doc)
		}
		text, err = j.files(j.renumbered(text), filepath.Dir(p.doc), i+1)
		if err != nil {
			return err
		}
		texts = append(texts, text)
	}
	if err := os.MkdirAll(j.dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, []byte(strings.Join(texts, "\n\n")+"\n"), 0o644)
}

// renumbered gives the notes of one document the numbers after those of the documents before it.
func (j *joiner) renumbered(text string) string {
	n := document.ReadNotes(text)
	names := map[string]string{}
	give := func(name string) {
		if _, ok := names[name]; !ok {
			j.notes++
			names[name] = strconv.Itoa(j.notes)
		}
	}
	for _, name := range n.Names {
		give(name)
	}
	for _, m := range document.NoteMark.FindAllStringSubmatch(text, -1) { // one without its words, or the other way round: still its own
		give(m[1])
	}
	return document.NoteMark.ReplaceAllStringFunc(text, func(mark string) string {
		return "[^" + names[document.NoteMark.FindStringSubmatch(mark)[1]] + "]"
	})
}

// files copies the files a text names beside the joined document, and names them as they are called there.
func (j *joiner) files(text, from string, nth int) (string, error) {
	var failed error
	text = fileLink.ReplaceAllStringFunc(text, func(link string) string {
		m := fileLink.FindStringSubmatch(link)
		open, name, end := m[1]+m[4], m[2]+m[5], m[3]+m[6]
		u, err := url.Parse(name)
		if failed != nil || err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || slash.IsAbs(u.Path) {
			return link
		}
		if !filepath.IsLocal(filepath.FromSlash(u.Path)) {
			return link
		}
		src := filepath.Join(from, filepath.FromSlash(u.Path))
		if _, err := os.Stat(src); os.IsNotExist(err) {
			failed = fmt.Errorf("%s が示すファイル %s が無い", from, u.Path)
			return link
		}
		to, err := j.take(src, u.Path, nth)
		if err != nil {
			failed = err
			return link
		}
		if to == u.Path {
			return link
		}
		return open + (&url.URL{Path: to, RawQuery: u.RawQuery, Fragment: u.Fragment}).String() + end
	})
	return text, failed
}

// take copies one file under its own name, or under one with the document's place before it when that is taken.
func (j *joiner) take(src, name string, nth int) (string, error) {
	if to, ok := j.copied[src]; ok {
		return to, nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(strings.ToLower(name), ".html") { // it names its own pictures, from where it lies
		text, err := j.files(string(data), filepath.Dir(src), nth)
		if err != nil {
			return "", err
		}
		data = []byte(text)
	}
	to := name
	for n := 0; j.held(to, data); n++ {
		before := strconv.Itoa(nth) + "_"
		if n > 0 {
			before += strconv.Itoa(n) + "_"
		}
		to = slash.Join(slash.Dir(name), before+slash.Base(name))
	}
	j.copied[src], j.taken[strings.ToLower(to)] = to, src
	at := filepath.Join(j.dir, filepath.FromSlash(to))
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return "", err
	}
	return to, os.WriteFile(at, data, 0o644)
}

// held says whether another file was given a name already, in any case of its letters, and is not the same file.
func (j *joiner) held(name string, data []byte) bool {
	if _, ok := j.taken[strings.ToLower(name)]; !ok {
		return false
	}
	have, err := os.ReadFile(filepath.Join(j.dir, filepath.FromSlash(name)))
	return err != nil || !bytes.Equal(have, data)
}

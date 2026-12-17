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

// joinPages joins the documents of a work folder's pages, in the file's order, and returns where the whole is. It joins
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
	var docs []string
	for _, p := range pages {
		if _, err := os.Stat(w.Document(p.N)); err == nil {
			docs = append(docs, w.Document(p.N))
		}
	}
	if len(docs) == 0 {
		return "", fmt.Errorf("%s に、ページの文書が無い", w)
	}
	return w.Whole(), join(w.Whole(), docs)
}

// join puts documents one after another. Notes are numbered anew through all of them, and a file whose name another has
// taken gets one of its own.
func join(out string, docs []string) error {
	j := joiner{dir: filepath.Dir(out), copied: map[string]string{}, taken: map[string]string{}}
	for _, d := range docs {
		a, err := filepath.Abs(d)
		if err != nil {
			return err
		}
		if b, err := filepath.Abs(out); err != nil || a == b {
			return fmt.Errorf("%s は、つなぐ文書の 1 つになっている。-o は別の場所にする", out)
		}
	}
	var parts []string
	for i, d := range docs {
		data, err := os.ReadFile(d)
		if err != nil {
			return err
		}
		text := strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
		if text == "" {
			return fmt.Errorf("%s は空", d)
		}
		text, err = j.files(j.renumbered(text), filepath.Dir(d), i+1)
		if err != nil {
			return err
		}
		parts = append(parts, text)
	}
	if err := os.MkdirAll(j.dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, []byte(strings.Join(parts, "\n\n")+"\n"), 0o644)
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

// Package places looks whether what a tidying points at is on the pages: that the page has a document, and that it holds
// the words given.
package places

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// Pages reads the pages of documents, each once, their white space made even.
type Pages struct {
	docs []store.Document
	read map[string]string
}

func New(docs []store.Document) Pages { return Pages{docs, map[string]string{}} }

func even(s string) string { return strings.Join(strings.Fields(s), " ") }

// CheckWords is Check for a place that has to give words.
func (w Pages) CheckWords(at string, p store.Place) []error {
	wrong := w.Check(at, p)
	if len(p.Words) == 0 {
		wrong = append(wrong, fmt.Errorf("%s: no words are given of page %d", at, p.Page))
	}
	return wrong
}

// Check says what is wrong with a place that the thing named at gives. One with no words is the whole page.
func (w Pages) Check(at string, p store.Place) []error {
	i := slices.IndexFunc(w.docs, func(d store.Document) bool { return d.ID == p.Document })
	if i < 0 {
		return []error{fmt.Errorf("%s: document %d is not in this tidying", at, p.Document)}
	}
	path := review.Work(w.docs[i].Work).Document(p.Page)
	text, known := w.read[path]
	if !known {
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			return []error{fmt.Errorf("%s: %s has no document of page %d", at, w.docs[i].Name, p.Page)}
		}
		if err != nil {
			return []error{fmt.Errorf("%s: %w", at, err)}
		}
		text = even(string(data))
		w.read[path] = text
	}
	var wrong []error
	for _, words := range p.Words {
		if s := even(words); s == "" || !strings.Contains(text, s) {
			wrong = append(wrong, fmt.Errorf("%s: %s page %d has no %q", at, w.docs[i].Name, p.Page, words))
		}
	}
	return wrong
}

// CheckOwn says all that is wrong with the places of the changes a person asks for in documents docs.
func CheckOwn(docs []store.Document, own []store.Own) error {
	pages := New(docs)
	var wrong []error
	for i, o := range own {
		for _, p := range o.Places {
			wrong = append(wrong, pages.Check(fmt.Sprintf("own %d", i+1), p)...)
		}
	}
	return errors.Join(wrong...)
}

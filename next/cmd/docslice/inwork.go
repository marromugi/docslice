package main

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/marromugi/docslice/internal/review"
)

// What a work folder already tells is not asked of the command line: the file it was opened from, and the page a
// document in it is of.

var pageFolder = regexp.MustCompile(`^p([1-9]\d*)$`)

// placeOf is the work folder a document lies in, and its page's number; "" for the whole document.
func placeOf(doc string) (review.Work, string, error) {
	abs, err := filepath.Abs(doc)
	if err != nil {
		return "", "", err
	}
	folder := filepath.Dir(abs)
	if m := pageFolder.FindStringSubmatch(filepath.Base(folder)); m != nil {
		return review.Work(filepath.Dir(folder)), m[1], nil
	}
	return review.Work(folder), "", nil
}

func isDocument(path string) bool { return strings.EqualFold(filepath.Ext(path), ".md") }

// complete fills in what the command line of check or render left to the work folder.
func complete(name string, s *said) error {
	switch {
	case name == "check" && len(s.places) == 2 && isDocument(s.places[0]) && !isDocument(s.places[1]):
		s.places[0], s.places[1] = s.places[1], s.places[0]
	case name == "check" && len(s.places) == 1 && isDocument(s.places[0]):
		doc := s.places[0]
		work, page, err := placeOf(doc)
		if err != nil {
			return err
		}
		file, err := work.Source()
		if err != nil || file == "" {
			return err
		}
		s.places = []string{file, doc}
		s.also = append(s.also, work.SourceRecord())
		if page != "" && filepath.Base(doc) == "document.md" && s.values["--pages"] == "" {
			s.values["--pages"] = page
		}
	case name == "render" && len(s.places) > 0 && s.values["-o"] == "":
		work, page, err := placeOf(s.places[0])
		if err != nil {
			return err
		}
		file, err := work.Source()
		if err != nil || file == "" || page == "" {
			return err
		}
		s.values["-o"] = filepath.Join(filepath.Dir(s.places[0]), "render")
	}
	return nil
}

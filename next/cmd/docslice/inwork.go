package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/review"
)

// What a work folder already tells is not asked of the command line: the file it was opened from, and the page a
// document in it is of.

var pageFolder = regexp.MustCompile(`^p([1-9]\d*)$`)

// placeOf is the work folder a document lies in, the number of the page whose folder it is under ("" for none) and
// the file the folder was opened from; all empty for a document in no work folder.
func placeOf(doc string) (work review.Work, page, file string, err error) {
	abs, err := filepath.Abs(doc)
	if err != nil {
		return "", "", "", err
	}
	for folder := filepath.Dir(abs); ; folder = filepath.Dir(folder) {
		if file, err = review.Work(folder).Source(); err != nil || file != "" {
			return review.Work(folder), page, file, err
		}
		if m := pageFolder.FindStringSubmatch(filepath.Base(folder)); m != nil {
			page = m[1]
		}
		if filepath.Dir(folder) == folder {
			return "", "", "", nil
		}
	}
}

func isDocument(path string) bool { return strings.EqualFold(filepath.Ext(path), ".md") }

// complete fills in what the command line of check or render left to the work folder.
func complete(name string, s *said) error {
	switch {
	case name == "check" && len(s.places) == 2 && isDocument(s.places[0]) && !isDocument(s.places[1]):
		s.places[0], s.places[1] = s.places[1], s.places[0]
	case name == "check" && len(s.places) == 1 && isDocument(s.places[0]):
		doc := s.places[0]
		work, page, file, err := placeOf(doc)
		if err != nil || file == "" {
			return err
		}
		if _, err := os.Stat(file); err != nil {
			c, _ := commandNamed(name)
			return c.lacking(fmt.Sprintf("FILE: %s, which WORK was opened from, is not there", file))
		}
		s.places = []string{file, doc}
		s.also = append(s.also, work.SourceRecord())
		if page != "" && s.values["--pages"] == "" && isPageDocument(work, page, doc) {
			s.values["--pages"] = page
		}
	case name == "pack" && len(s.places) > 0:
		s.also = append(s.also, review.Work(s.places[0]).SourceRecord())
		if file, err := review.Work(s.places[0]).Source(); err == nil && file != "" && s.flags["--source"] {
			s.also = append(s.also, file)
		}
	case name == "render" && len(s.places) > 0 && s.values["-o"] == "":
		work, page, file, err := placeOf(s.places[0])
		if err != nil || file == "" || page == "" {
			return err
		}
		s.values["-o"] = filepath.Join(work.Dir(must(strconv.Atoi(page))), "render")
		s.also = append(s.also, work.SourceRecord())
	}
	return nil
}

// isPageDocument says whether doc is what was written of the page, and not a part tried out beside it.
func isPageDocument(work review.Work, page, doc string) bool {
	abs, err := filepath.Abs(doc)
	return err == nil && abs == work.Document(must(strconv.Atoi(page)))
}

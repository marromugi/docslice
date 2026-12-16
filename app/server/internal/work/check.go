package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
)

// CheckFile is what `docslice check` found of a page's page.md.
const CheckFile = "check.json"

// Missing is a text of the file page.md holds fewer times than the one build wrote.
type Missing struct {
	Text  string `json:"text"`
	Now   int    `json:"now"`
	Built int    `json:"built"`
}

// Check is what `docslice check` found of a page.md.
type Check struct {
	Missing []Missing
	Current bool // page.md is still the one checked
}

// check reads page n's check.json, its page.md being markdown; nil when it is not there.
func (f *Folder) check(n int, markdown string) (*Check, error) {
	data, err := fs.ReadFile(f.root.FS(), pageDir(n)+"/"+CheckFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read page %d's %s in %s: %w", n, CheckFile, f.root.Name(), err)
	}
	var kept struct {
		PageMD  string    `json:"page_md"`
		Missing []Missing `json:"missing"`
	}
	if err := json.Unmarshal(data, &kept); err != nil {
		return nil, fmt.Errorf("page %d's %s in %s: %w: %w", n, CheckFile, f.root.Name(), ErrMalformed, err)
	}
	return &Check{kept.Missing, kept.PageMD == PageMark(markdown)}, nil
}

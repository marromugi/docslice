package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/marromugi/docslice/app/internal/places"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/tidying"
)

const tidyUsage = `usage: docslice-app [-db PATH] tidy new [--model haiku|sonnet] FOLDER|WORK [WISH]
       docslice-app [-db PATH] tidy written ID WRITTEN.json...
       docslice-app [-db PATH] tidy answer ID ANSWERS.json
       docslice-app [-db PATH] tidy result ID N made|undone [TEXT]
       docslice-app [-db PATH] tidy show ID
       docslice-app [-db PATH] tidy list
       docslice-app [-db PATH] tidy drop ID`

// shownTidy is a tidying as the command prints it.
type shownTidy struct {
	ID        int64             `json:"id"`
	State     store.TidyState   `json:"state"`
	Folder    string            `json:"folder"`
	Wish      string            `json:"wish"`
	Model     string            `json:"model"`
	Handed    bool              `json:"handed"` // the app handed it to a pane in herdr that is not done with it
	Documents []shownDocument   `json:"documents"`
	LeftOut   []tidying.LeftOut `json:"left_out,omitempty"`
	Pages     []store.TidyPage  `json:"pages"`
	Noticed   []store.Noticed   `json:"noticed"`
}

type shownDocument struct {
	Document int64  `json:"document"`
	Name     string `json:"name"`
	Work     string `json:"work"`
	File     string `json:"file"`
	Reviewed bool   `json:"reviewed"`
}

// tidy runs one of the commands tidyUsage tells of, args without the word tidy, and prints the tidying it leaves, or, with
// list, one line for each: its ID, its state, when it was started, its folder, and its documents.
func tidy(ctx context.Context, dbPath string, cli tidying.CLI, args []string, out io.Writer) error {
	usage := errors.New(tidyUsage)
	listing := len(args) == 1 && args[0] == "list"
	if len(args) < 2 && !listing {
		return usage
	}
	do, rest := args[0], args[1:]
	st, _, err := openStore(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	if listing {
		return listTidies(ctx, st, out)
	}
	if do == "new" {
		model := store.Haiku
		if len(rest) > 2 && rest[0] == "--model" {
			model, rest = rest[1], rest[2:]
		}
		t, left, err := startTidy(ctx, st, cli, rest[0], strings.Join(rest[1:], " "), model)
		if err != nil {
			return err
		}
		return printTidy(ctx, st, out, t, left)
	}
	id, err := strconv.ParseInt(rest[0], 10, 64)
	if err != nil {
		return fmt.Errorf("%s is no tidying's ID\n%w", rest[0], usage)
	}
	var t store.Tidy
	switch {
	case do == "show" && len(rest) == 1:
		t, err = st.Tidy(ctx, id)
	case do == "drop" && len(rest) == 1:
		t, err = tidying.Drop(ctx, st, cli, id, time.Now())
	case do == "written" && len(rest) >= 2:
		t, err = written(ctx, st, cli, id, rest[1:])
	case do == "answer" && len(rest) == 2:
		var said struct {
			Answers []store.Answer `json:"answers"`
		}
		if err := readJSON(rest[1], &said); err != nil {
			return err
		}
		t, err = tidying.Answer(ctx, st, cli, id, said.Answers, time.Now())
	case do == "result" && len(rest) >= 3:
		n, err2 := strconv.Atoi(rest[1])
		if err2 != nil {
			return fmt.Errorf("%s is no page's number in it\n%w", rest[1], usage)
		}
		t, err = result(ctx, st, cli, id, n, rest[2], strings.Join(rest[3:], " "))
	default:
		return usage
	}
	if err != nil {
		return err
	}
	return printTidy(ctx, st, out, t, nil)
}

func listTidies(ctx context.Context, st *store.Store, out io.Writer) error {
	all, err := st.Tidies(ctx)
	if err != nil {
		return err
	}
	lines := "ID\tstate\tstarted\tfolder\tdocuments\n"
	for _, t := range all {
		names := []string{}
		for _, d := range t.Documents {
			names = append(names, strconv.Quote(d.Name))
		}
		lines += fmt.Sprintf("%d\t%s\t%s\t%s\t%s\n", t.ID, t.State, t.StartedAt.Local().Format(time.DateTime), strconv.Quote(t.Folder), strings.Join(names, " "))
	}
	_, err = fmt.Fprint(out, lines)
	return err
}

func printTidy(ctx context.Context, st *store.Store, out io.Writer, t store.Tidy, left []tidying.LeftOut) error {
	j, ok, err := st.CurrentTidy(ctx, t.ID)
	if err != nil {
		return err
	}
	handed := ok && (j.State == store.JobQueued || j.State == store.JobStarting || j.State == store.JobPrompted)
	s := shownTidy{t.ID, t.State, t.Folder, t.Wish, t.Model, handed, []shownDocument{}, left, t.Pages, t.Noticed}
	for _, d := range t.Documents {
		s.Documents = append(s.Documents, shownDocument{d.ID, d.Name, d.Work, d.File, d.Reviewed})
	}
	e := json.NewEncoder(out)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	return e.Encode(s)
}

// startTidy starts tidying the documents filed in the folder named target, or the one whose WORK folder it is. Those not
// marked reviewed, and those with a comment nothing was done about yet, are left out; with none left it fails.
func startTidy(ctx context.Context, st *store.Store, cli tidying.CLI, target, wish, model string) (store.Tidy, []tidying.LeftOut, error) {
	docs, err := st.Documents(ctx)
	if err != nil {
		return store.Tidy{}, nil, err
	}
	name, folder := norm.NFC.String(strings.TrimSpace(target)), ""
	var of []store.Document
	for _, d := range docs {
		if name != "" && norm.NFC.String(d.Folder) == name {
			of, folder = append(of, d), d.Folder
		}
	}
	if len(of) == 0 {
		work, err := filepath.Abs(target)
		if err != nil {
			return store.Tidy{}, nil, err
		}
		if _, err := os.Stat(work); err == nil {
			if work, err = recordedPath(ctx, st, work); err != nil {
				return store.Tidy{}, nil, err
			}
		}
		if i := slices.IndexFunc(docs, func(d store.Document) bool { return d.Work == work }); i >= 0 {
			of = docs[i : i+1]
		}
	}
	if len(of) == 0 {
		return store.Tidy{}, nil, fmt.Errorf("%q is no folder on the screen and no recorded document's WORK; docslice-app list shows both", target)
	}
	t, left, err := tidying.Start(ctx, st, cli, of, folder, wish, model, time.Now())
	var busy *store.TidyStateError
	if errors.As(err, &busy) {
		return store.Tidy{}, nil, fmt.Errorf("%w: what the person asked for is being made; docslice-app tidy show %d tells how far it is, and tidy drop %d gives it up", err, busy.ID, busy.ID)
	}
	if err != nil {
		return store.Tidy{}, nil, fmt.Errorf("tidy %q: %w", target, err)
	}
	return t, left, nil
}

// readJSON fills v from the file at path, and takes no field v has no place for.
func readJSON(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("read %s: something follows the JSON", path)
	}
	return nil
}

// written records the clean copy of tidying id: every page that is not as it was before, each with what the files at
// paths tell of it and what docslice compare finds. When they leave one out, or point at words no page has, it records
// nothing and tells of all that is wrong at once.
func written(ctx context.Context, st *store.Store, cli tidying.CLI, id int64, paths []string) (store.Tidy, error) {
	type writing struct {
		Pages []struct {
			Document int64        `json:"document"`
			Page     int          `json:"page"`
			What     string       `json:"what"`
			Look     []store.Look `json:"look"`
		} `json:"pages"`
		Noticed []store.Noticed `json:"noticed"`
	}
	var said writing
	for _, path := range paths {
		var one writing
		if err := readJSON(path, &one); err != nil {
			return store.Tidy{}, err
		}
		said.Pages, said.Noticed = append(said.Pages, one.Pages...), append(said.Noticed, one.Noticed...)
	}
	t, err := st.Tidy(ctx, id)
	if err != nil {
		return store.Tidy{}, err
	}
	if t.State != store.TidyWriting {
		return store.Tidy{}, &store.TidyStateError{ID: id, State: t.State}
	}
	if err := tidying.SetAside(ctx, cli, t); err != nil {
		return store.Tidy{}, err
	}
	changed, err := tidying.Changed(t)
	if err != nil {
		return store.Tidy{}, err
	}
	on := places.New(t.Documents)
	var pages []store.TidyPage
	var wrong []error
	for _, c := range changed {
		d := t.Documents[slices.IndexFunc(t.Documents, func(d store.Document) bool { return d.ID == c.Document })]
		p := store.TidyPage{Document: c.Document, Page: c.Page, Look: []store.Look{}}
		for _, s := range said.Pages {
			if s.Document == c.Document && s.Page == c.Page {
				p.What, p.Look = s.What, append(p.Look, s.Look...)
			}
		}
		at := fmt.Sprintf("document %d page %d", c.Document, c.Page)
		if strings.TrimSpace(p.What) == "" {
			wrong = append(wrong, fmt.Errorf("%s was changed, and what is not told", at))
		}
		for _, l := range p.Look {
			if strings.TrimSpace(l.Said) == "" {
				wrong = append(wrong, fmt.Errorf("%s: said is empty", at))
			}
			wrong = append(wrong, on.Check(at, store.Place{Document: c.Document, Page: c.Page, Words: l.Words})...)
		}
		if p.Compared, err = tidying.Compared(ctx, cli, d, c.Page, id); err != nil {
			return store.Tidy{}, err
		}
		pages = append(pages, p)
	}
	for i, n := range said.Noticed {
		at := fmt.Sprintf("noticed %d", i+1)
		if strings.TrimSpace(n.Said) == "" {
			wrong = append(wrong, fmt.Errorf("%s: said is empty", at))
		}
		wrong = append(wrong, on.Check(at, n.Place)...)
	}
	if err := errors.Join(wrong...); err != nil {
		return store.Tidy{}, fmt.Errorf("nothing was recorded:\n%w", err)
	}
	return st.Written(ctx, id, pages, said.Noticed, time.Now())
}

// result records what became of the change asked for on page n of tidying id, with what docslice compare finds now.
func result(ctx context.Context, st *store.Store, cli tidying.CLI, id int64, n int, became, said string) (store.Tidy, error) {
	t, err := st.Tidy(ctx, id)
	if err != nil {
		return t, err
	}
	compared := []string{}
	for _, p := range t.Pages {
		i := slices.IndexFunc(t.Documents, func(d store.Document) bool { return d.ID == p.Document })
		if p.N != n || i < 0 {
			continue
		}
		if compared, err = tidying.Compared(ctx, cli, t.Documents[i], p.Page, id); err != nil {
			return t, err
		}
	}
	return st.TidyResult(ctx, id, n, became, said, compared, time.Now())
}

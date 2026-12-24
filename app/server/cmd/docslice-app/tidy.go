package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

const tidyUsage = `usage: docslice-app [-db PATH] tidy new FOLDER|WORK [WISH]
       docslice-app [-db PATH] tidy propose ID PROPOSALS.json
       docslice-app [-db PATH] tidy answer ID ANSWERS.json
       docslice-app [-db PATH] tidy result ID N made|undone [TEXT]
       docslice-app [-db PATH] tidy show ID
       docslice-app [-db PATH] tidy list
       docslice-app [-db PATH] tidy drop ID`

// shownTidy is a tidying as the command prints it.
type shownTidy struct {
	ID        int64            `json:"id"`
	State     store.TidyState  `json:"state"`
	Folder    string           `json:"folder"`
	Wish      string           `json:"wish"`
	Documents []shownDocument  `json:"documents"`
	LeftOut   []leftOut        `json:"left_out,omitempty"`
	Proposals []store.Proposal `json:"proposals"`
	Noticed   []store.Noticed  `json:"noticed"`
}

type shownDocument struct {
	Document int64  `json:"document"`
	Name     string `json:"name"`
	Work     string `json:"work"`
	File     string `json:"file"`
	Reviewed bool   `json:"reviewed"`
}

// leftOut is a document of the folder that is not tidied, and why.
type leftOut struct {
	Name string `json:"name"`
	Why  string `json:"why"`
}

// tidy runs one of the commands tidyUsage tells of, args without the word tidy, and prints the tidying it leaves, or, with
// list, one line for each: its ID, its state, when it was started, its folder, and its documents.
func tidy(ctx context.Context, dbPath string, args []string, out io.Writer) error {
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
		t, left, err := startTidy(ctx, st, rest[0], strings.Join(rest[1:], " "))
		if err != nil {
			return err
		}
		return printTidy(out, t, left)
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
		if err := st.DropTidy(ctx, id, time.Now()); err != nil {
			return err
		}
		t, err = st.Tidy(ctx, id)
	case do == "propose" && len(rest) == 2:
		t, err = propose(ctx, st, id, rest[1])
	case do == "answer" && len(rest) == 2:
		var said struct {
			Answers []store.Answer `json:"answers"`
			Own     []store.Own    `json:"own"`
		}
		if err := readJSON(rest[1], &said); err != nil {
			return err
		}
		if err := checkOwn(ctx, st, id, said.Own); err != nil {
			return err
		}
		t, err = st.AnswerTidy(ctx, id, said.Answers, said.Own, time.Now())
	case do == "result" && len(rest) >= 3:
		n, err2 := strconv.Atoi(rest[1])
		if err2 != nil {
			return fmt.Errorf("%s is no proposal's number\n%w", rest[1], usage)
		}
		t, err = st.TidyResult(ctx, id, n, rest[2], strings.Join(rest[3:], " "), time.Now())
	default:
		return usage
	}
	if err != nil {
		return err
	}
	return printTidy(out, t, nil)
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

// checkOwn looks that the places the person's own changes name are pages with a document, and hold the words given.
func checkOwn(ctx context.Context, st *store.Store, id int64, own []store.Own) error {
	t, err := st.Tidy(ctx, id)
	if err != nil {
		return err
	}
	pages := pageWords{docs: t.Documents, read: map[string]string{}}
	var wrong []error
	for i, o := range own {
		for _, p := range o.Places {
			wrong = append(wrong, pages.check(fmt.Sprintf("own %d", i+1), p)...)
		}
	}
	if err := errors.Join(wrong...); err != nil {
		return fmt.Errorf("nothing was recorded:\n%w", err)
	}
	return nil
}

func printTidy(out io.Writer, t store.Tidy, left []leftOut) error {
	s := shownTidy{t.ID, t.State, t.Folder, t.Wish, []shownDocument{}, left, t.Proposals, t.Noticed}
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
func startTidy(ctx context.Context, st *store.Store, target, wish string) (store.Tidy, []leftOut, error) {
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
	var ids []int64
	var left []leftOut
	for _, d := range of {
		why := ""
		if !d.Reviewed {
			why = "not marked reviewed"
		} else if _, err := os.Stat(d.Work); errors.Is(err, fs.ErrNotExist) {
			why = "its WORK folder is gone"
		} else if _, n, err := review.Work(d.Work).Unanswered(); err != nil {
			return store.Tidy{}, nil, fmt.Errorf("read the comments on %s: %w", d.Name, err)
		} else if n > 0 {
			why = fmt.Sprintf("%d comments have no answer yet", n)
		}
		if why != "" {
			left = append(left, leftOut{d.Name, why})
			continue
		}
		ids = append(ids, d.ID)
	}
	if len(ids) == 0 {
		var said strings.Builder
		for _, l := range left {
			fmt.Fprintf(&said, "\n%s: %s", l.Name, l.Why)
		}
		return store.Tidy{}, nil, fmt.Errorf("no document of %q can be tidied:%s", target, said.String())
	}
	t, err := st.StartTidy(ctx, folder, ids, wish, time.Now())
	var busy *store.TidyStateError
	if errors.As(err, &busy) {
		return store.Tidy{}, nil, fmt.Errorf("%w: what was taken of it is being made; docslice-app tidy show %d tells how far it is, and tidy drop %d gives it up", err, busy.ID, busy.ID)
	}
	return t, left, err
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

// propose records the proposals in the file at path, once every place they name holds the words they give. Otherwise it
// records nothing and tells of all that is wrong at once.
func propose(ctx context.Context, st *store.Store, id int64, path string) (store.Tidy, error) {
	var said struct {
		Proposals []store.Proposal `json:"proposals"`
		Noticed   []store.Noticed  `json:"noticed"`
	}
	if err := readJSON(path, &said); err != nil {
		return store.Tidy{}, err
	}
	if said.Proposals == nil {
		return store.Tidy{}, fmt.Errorf("%s has no proposals; when there are none, give an empty list", path)
	}
	t, err := st.Tidy(ctx, id)
	if err != nil {
		return store.Tidy{}, err
	}
	pages := pageWords{docs: t.Documents, read: map[string]string{}}
	var wrong []error
	for i, p := range said.Proposals {
		at := fmt.Sprintf("proposal %d", i+1)
		if strings.TrimSpace(p.What) == "" || strings.TrimSpace(p.Why) == "" {
			wrong = append(wrong, fmt.Errorf("%s: what and why are both needed", at))
		}
		if len(p.Options) == 1 {
			wrong = append(wrong, fmt.Errorf("%s: one option is no choice", at))
		}
		for _, o := range p.Options {
			if strings.TrimSpace(o.Name) == "" {
				wrong = append(wrong, fmt.Errorf("%s: an option has no name", at))
			}
		}
		if len(p.Places) == 0 {
			wrong = append(wrong, fmt.Errorf("%s: no place is given", at))
		}
		for _, place := range p.Places {
			wrong = append(wrong, pages.checkWords(at, place)...)
		}
	}
	for i, n := range said.Noticed {
		at := fmt.Sprintf("noticed %d", i+1)
		if strings.TrimSpace(n.Said) == "" {
			wrong = append(wrong, fmt.Errorf("%s: said is empty", at))
		}
		wrong = append(wrong, pages.checkWords(at, n.Place)...)
	}
	if err := errors.Join(wrong...); err != nil {
		return store.Tidy{}, fmt.Errorf("nothing was recorded:\n%w", err)
	}
	return st.Propose(ctx, id, said.Proposals, said.Noticed, time.Now())
}

// pageWords reads the pages' documents, each once, their white space made even.
type pageWords struct {
	docs []store.Document
	read map[string]string
}

func even(s string) string { return strings.Join(strings.Fields(s), " ") }

// checkWords is check for a place that has to give words.
func (w pageWords) checkWords(at string, p store.Place) []error {
	wrong := w.check(at, p)
	if len(p.Words) == 0 {
		wrong = append(wrong, fmt.Errorf("%s: no words are given of page %d", at, p.Page))
	}
	return wrong
}

// check says what is wrong with a place that the thing named at gives. One with no words is the whole page.
func (w pageWords) check(at string, p store.Place) []error {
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

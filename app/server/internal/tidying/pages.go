package tidying

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// A CLI runs docslice with args, and returns what it printed and its exit code.
type CLI func(ctx context.Context, args ...string) (string, int, error)

// Beside runs the docslice that lies beside this program, which a release puts there under the same kind of name.
func Beside(ctx context.Context, args ...string) (string, int, error) {
	self, err := os.Executable()
	if err != nil {
		return "", 0, err
	}
	if real, err := filepath.EvalSymlinks(self); err == nil {
		self = real
	}
	name := strings.Replace(filepath.Base(self), "docslice-app", "docslice", 1)
	var out, wrong strings.Builder
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(self), name), args...)
	cmd.Stdout, cmd.Stderr = &out, &wrong
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && wrong.Len() == 0 {
		return out.String(), 1, nil
	}
	if err != nil {
		return "", 0, fmt.Errorf("docslice %s: %w\n%s", args[0], err, wrong.String())
	}
	return out.String(), 0, nil
}

// Before is page n of a WORK folder as it was before tidying id.
func Before(work string, n int, id int64) string {
	return filepath.Join(review.Work(work).Dir(n), "work", fmt.Sprintf("before-%d.md", id))
}

// keepBefore keeps every page of t's documents as it is.
func keepBefore(t store.Tidy) error {
	for _, d := range t.Documents {
		pages, err := review.Work(d.Work).Pages()
		if err != nil {
			return err
		}
		had := []string{}
		for _, p := range pages {
			text, err := os.ReadFile(review.Work(d.Work).Document(p.N))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			to := Before(d.Work, p.N, t.ID)
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(to, text, 0o644); err != nil {
				return err
			}
			had = append(had, strconv.Itoa(p.N))
		}
		if err := os.WriteFile(kept(d.Work, t.ID), []byte(strings.Join(had, " ")+"\n"), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// SetAside moves the documents written of pages that had none before t to pN/work, and joins the rest anew: the person
// never read those pages, so they are no clean copy. Which had one is
// told by the list made at the start, for the writer can leave an earlier version of its own making.
func SetAside(ctx context.Context, cli CLI, t store.Tidy) error {
	for _, d := range t.Documents {
		if !d.Reviewed {
			continue
		}
		pages, err := review.Work(d.Work).Pages()
		if err != nil {
			return err
		}
		had, err := os.ReadFile(kept(d.Work, t.ID))
		if err != nil {
			return err
		}
		moved := false
		for _, p := range pages {
			if slices.Contains(strings.Fields(string(had)), strconv.Itoa(p.N)) {
				continue
			}
			from, to := review.Work(d.Work).Document(p.N), filepath.Join(review.Work(d.Work).Dir(p.N), "work", fmt.Sprintf("added-%d.md", t.ID))
			if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return err
			}
			if err := os.Rename(from, to); err != nil {
				return err
			}
			moved = true
		}
		if moved {
			if _, _, err := cli(ctx, "join", d.Work); err != nil {
				return err
			}
		}
	}
	return nil
}

// kept is the file naming the pages of a WORK folder that had a document before tidying id.
func kept(work string, id int64) string {
	return filepath.Join(work, fmt.Sprintf("tidy-%d.pages", id))
}

// Changed lists the pages that had a document before t and are not as they were, in the order of its documents.
func Changed(t store.Tidy) ([]store.Place, error) {
	var out []store.Place
	for _, d := range t.Documents {
		pages, err := review.Work(d.Work).Pages()
		if err != nil {
			return nil, err
		}
		list, err := os.ReadFile(kept(d.Work, t.ID))
		if err != nil {
			return nil, err
		}
		had := strings.Fields(string(list))
		for _, p := range pages {
			now, err := os.ReadFile(review.Work(d.Work).Document(p.N))
			gone := errors.Is(err, fs.ErrNotExist)
			if err != nil && !gone {
				return nil, err
			}
			before, err := os.ReadFile(Before(d.Work, p.N, t.ID))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if gone && !slices.Contains(had, strconv.Itoa(p.N)) {
				continue
			}
			if gone || string(now) != string(before) {
				out = append(out, store.Place{Document: d.ID, Page: p.N})
			}
		}
	}
	return out, nil
}

// Compared tells what page n of d lost or gained since before tidying id: the lines of docslice compare that fail it.
func Compared(ctx context.Context, cli CLI, d store.Document, n int, id int64) ([]string, error) {
	said, code, err := cli(ctx, "compare", Before(d.Work, n, id), review.Work(d.Work).Document(n))
	if err != nil {
		return nil, err
	}
	lines := []string{}
	if code == 0 {
		return lines, nil
	}
	failing, _, _ := strings.Cut(said, "\n# 知らせ")
	about := ""
	for _, l := range strings.Split(failing, "\n") {
		if rest, ok := strings.CutPrefix(l, "## "); ok {
			about, _, _ = strings.Cut(rest, ": ")
		} else if rest, ok := strings.CutPrefix(l, "- "); ok {
			lines = append(lines, about+": "+rest)
		}
	}
	return lines, nil
}

// putBack writes the pages of t that are named as they were before it, and joins their documents anew. A document no
// longer reviewed is left as it is: the person commented on it since, and pages may have been mended.
func putBack(ctx context.Context, cli CLI, t store.Tidy, pages []store.Place) error {
	for _, d := range t.Documents {
		put := false
		for _, p := range pages {
			if p.Document != d.ID || !d.Reviewed {
				continue
			}
			text, err := os.ReadFile(Before(d.Work, p.Page, t.ID))
			if err != nil {
				return err
			}
			if err := os.WriteFile(review.Work(d.Work).Document(p.Page), text, 0o644); err != nil {
				return err
			}
			put = true
		}
		if put {
			if _, _, err := cli(ctx, "join", d.Work); err != nil {
				return fmt.Errorf("%s was put back, but not joined: %w", d.Name, err)
			}
		}
	}
	return nil
}

// putAllBack puts back every page t changed.
func putAllBack(ctx context.Context, cli CLI, t store.Tidy) error {
	t.Documents = slices.DeleteFunc(slices.Clone(t.Documents), func(d store.Document) bool {
		_, err := os.Stat(d.Work)
		return errors.Is(err, fs.ErrNotExist)
	})
	if err := SetAside(ctx, cli, t); err != nil {
		return err
	}
	changed, err := Changed(t)
	if err != nil {
		return err
	}
	return putBack(ctx, cli, t, changed)
}

// Reviews is where a tidying is answered and given up.
type Reviews interface {
	Tidy(ctx context.Context, id int64) (store.Tidy, error)
	AnswerTidy(ctx context.Context, id int64, answers []store.Answer, now time.Time) (store.Tidy, error)
	DropTidy(ctx context.Context, id int64, now time.Time) error
}

// Answer records what the person decided on every page of tidying id, and puts back those they want as they were.
func Answer(ctx context.Context, in Reviews, cli CLI, id int64, answers []store.Answer, now time.Time) (store.Tidy, error) {
	t, err := in.AnswerTidy(ctx, id, answers, now)
	if err != nil {
		return t, err
	}
	var back []store.Place
	for _, p := range t.Pages {
		if p.Answer.Answer == store.AnswerBack {
			back = append(back, store.Place{Document: p.Document, Page: p.Page})
		}
	}
	return t, putBack(ctx, cli, t, back)
}

// Drop gives tidying id up. What the person had not reviewed yet is put back; once they answered, the pages stay.
func Drop(ctx context.Context, in Reviews, cli CLI, id int64, now time.Time) (store.Tidy, error) {
	before, err := in.Tidy(ctx, id)
	if err != nil {
		return before, err
	}
	if err := in.DropTidy(ctx, id, now); err != nil {
		return before, err
	}
	if before.State == store.TidyWriting || before.State == store.TidyReview {
		if err := putAllBack(ctx, cli, before); err != nil {
			return before, err
		}
	}
	return in.Tidy(ctx, id)
}

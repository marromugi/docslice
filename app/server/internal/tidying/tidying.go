// Package tidying starts the tidying of documents, of those that can be tidied.
package tidying

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// LeftOut is a document that is not tidied, and why.
type LeftOut struct {
	Name string `json:"name"`
	Why  string `json:"why"`
}

// A NoneError is returned when none of the documents asked for can be tidied.
type NoneError struct{ Left []LeftOut }

func (e *NoneError) Error() string {
	said := "no document of it can be tidied:"
	for _, l := range e.Left {
		said += "\n" + l.Name + ": " + l.Why
	}
	return said
}

// Tidies records a tidying that starts.
type Tidies interface {
	Tidies(ctx context.Context) ([]store.Tidy, error)
	StartTidy(ctx context.Context, folder string, docs []int64, wish, model string, now time.Time) (store.Tidy, error)
	DropTidy(ctx context.Context, id int64, now time.Time) error
}

// Start starts tidying docs, filed in folder, or in "" for one document alone. Those not marked reviewed, those with a
// comment nothing was done about yet, and those whose WORK folder is gone are left out; with none left it is a *NoneError.
// The pages of a tidying it takes the place of, which the person had not reviewed, are put back first, and every page is
// then kept as it is.
func Start(ctx context.Context, in Tidies, cli CLI, docs []store.Document, folder, wish, model string, now time.Time) (store.Tidy, []LeftOut, error) {
	var ids []int64
	var left []LeftOut
	for _, d := range docs {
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
			left = append(left, LeftOut{d.Name, why})
			continue
		}
		ids = append(ids, d.ID)
	}
	if len(ids) == 0 {
		return store.Tidy{}, nil, &NoneError{left}
	}
	all, err := in.Tidies(ctx)
	if err != nil {
		return store.Tidy{}, nil, err
	}
	t, err := in.StartTidy(ctx, folder, ids, strings.TrimSpace(wish), model, now)
	if err != nil {
		return t, left, err
	}
	for _, o := range all {
		waits := o.State == store.TidyWriting || o.State == store.TidyReview
		if waits && slices.ContainsFunc(o.Documents, func(d store.Document) bool { return slices.Contains(ids, d.ID) }) {
			err = errors.Join(err, putAllBack(ctx, cli, o))
		}
	}
	if err == nil {
		err = keepBefore(t)
	}
	if err != nil { // with nothing to go back to, nothing may be written
		return store.Tidy{}, nil, errors.Join(err, in.DropTidy(ctx, t.ID, now))
	}
	return t, left, nil
}

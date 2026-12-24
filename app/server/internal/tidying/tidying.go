// Package tidying starts the tidying of documents, of those that can be tidied.
package tidying

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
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
	StartTidy(ctx context.Context, folder string, docs []int64, wish string, now time.Time) (store.Tidy, error)
}

// Start starts tidying docs, filed in folder, or in "" for one document alone. Those not marked reviewed, those with a
// comment nothing was done about yet, and those whose WORK folder is gone are left out; with none left it is a *NoneError.
func Start(ctx context.Context, in Tidies, docs []store.Document, folder, wish string, now time.Time) (store.Tidy, []LeftOut, error) {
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
	t, err := in.StartTidy(ctx, folder, ids, strings.TrimSpace(wish), now)
	return t, left, err
}

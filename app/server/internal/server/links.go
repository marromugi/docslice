package server

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/marromugi/docslice/app/internal/reply"
	"github.com/marromugi/docslice/app/internal/work"
)

// cannotSend says, for people, why a draft is not one the CLI would take in as it was meant.
type cannotSend struct{ why string }

func (c cannotSend) Error() string { return c.why }

// linkedToAreasNow returns replies as the CLI reads them, each link to an area being to the number the area has now;
// a cannotSend when an area linked to is gone. Replies linked to areas come before the others, each in its order: the
// CLI takes replies in turn, and an answer, such as merge, can take away the area a later link names.
func linkedToAreasNow(folder *work.Folder, replies []json.RawMessage) ([]json.RawMessage, error) {
	var linked, others []json.RawMessage
	for _, r := range replies {
		links := false
		out, err := reply.ForCLI(r, func(l reply.AreaLink) (int, error) {
			links = true
			return numberNow(folder, l)
		})
		if err != nil {
			return nil, err
		}
		if links {
			linked = append(linked, out)
		} else {
			others = append(others, out)
		}
	}
	return append(linked, others...), nil
}

// linkAgain is what a person does about a link to an area that is gone.
const linkAgain = "Reload the page to see its areas as they are, then link the box again, or take the link or the box out, and send again"

// numberNow returns the number of the area l is to among the areas its page has now. A link from before the app kept
// what area it was to is held to the number alone: the CLI refuses all of a page's boxes for a number the page doesn't
// have. A page that isn't built has no areas to hold a link to, and the number stays.
func numberNow(folder *work.Folder, l reply.AreaLink) (int, error) {
	page, err := folder.Page(l.Page)
	switch {
	case errors.Is(err, work.ErrNoPage):
		return l.Area, nil
	case errors.Is(err, work.ErrMalformed):
		return 0, cannotSend{fmt.Sprintf("page %d could not be read from the WORK folder; if build is running, send again once it is done", l.Page)}
	case err != nil:
		return 0, err
	case page.Report == nil:
		return l.Area, nil
	}
	if l.As == nil {
		for _, a := range page.Report.Areas {
			if a.N == l.Area {
				return l.Area, nil
			}
		}
		return 0, cannotSend{fmt.Sprintf("on page %d, box %s is linked to area %d, which the page no longer has. %s", l.Page, l.Box, l.Area, linkAgain)}
	}
	fit := areasAt(page.Report.Areas, *l.As, l.Area)
	if len(fit) == 1 {
		return fit[0], nil
	}
	gone := "no area has that very place now"
	if len(fit) > 1 {
		gone = "more than one area has that very place now"
	}
	return 0, cannotSend{fmt.Sprintf("on page %d, box %s is linked to what was area %d (%s), and %s. %s", l.Page, l.Box, l.Area, l.As.Kind, gone, linkAgain)}
}

// areasAt returns the numbers of the areas at the very place was had, an area numbered n when it was linked to: one when
// the page has it, none when it is gone or was cut otherwise, more when nothing tells them apart. Where areas share the
// place, those of was's kind come first, and of those the one numbered n. An area near the place is never taken for it:
// it can be one that lay there beside it. The screen's linkedArea does the same (testdata/links.json).
func areasAt(areas []work.Area, was reply.Area, n int) []int {
	var same, others []int
	for _, a := range areas {
		switch {
		case a.Box == nil || *a.Box != was.Box:
		case a.Kind != was.Kind:
			others = append(others, a.N)
		case a.N == n:
			return []int{n}
		default:
			same = append(same, a.N)
		}
	}
	if len(same) > 0 {
		return same
	}
	return others
}

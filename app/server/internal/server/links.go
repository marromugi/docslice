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
	gone := "no area is there now"
	if len(fit) > 1 {
		gone = "more than one area is there now"
	}
	return 0, cannotSend{fmt.Sprintf("on page %d, box %s is linked to what was area %d (%s), and %s. %s", l.Page, l.Box, l.Area, l.As.Kind, gone, linkAgain)}
}

// areasAt returns the numbers of the areas that may be was, an area numbered n when it was linked to: one when the page
// has it, none when it is gone, more when nothing tells them apart. An area at the very place and of the kind is it, the
// one numbered n first. When there is none, an area may be it by being at the very place, its kind changed, or by being of
// the kind and sharing more than half of what the two cover, cut a little otherwise. The screen's linkedArea does the same
// (testdata/links.json).
func areasAt(areas []work.Area, was reply.Area, n int) []int {
	var same, may []int
	for _, a := range areas {
		if a.Box == nil {
			continue
		}
		there, kind := *a.Box == was.Box, a.Kind == was.Kind
		if there && kind {
			if a.N == n {
				return []int{n}
			}
			same = append(same, a.N)
		}
		if there || kind && shareHalf(*a.Box, was.Box) {
			may = append(may, a.N)
		}
	}
	if len(same) > 0 {
		return same
	}
	return may
}

// shareHalf tells whether two boxes (left, top, width, height) share more than half of all they cover.
func shareHalf(a, b [4]float64) bool {
	w := min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])
	h := min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])
	if w <= 0 || h <= 0 {
		return false
	}
	// Each product is rounded by itself, not fused with the sum, so that the screen reckons the same.
	both := float64(w * h)
	return both > (float64(a[2]*a[3])+float64(b[2]*b[3])-both)/2
}

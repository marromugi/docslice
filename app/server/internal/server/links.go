package server

import (
	"cmp"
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

// areasAt returns the numbers of the areas that fit was, an area numbered n when it was linked to, best: one where the
// page has what it was linked to, none when that is gone, more when nothing tells them apart. An area fits by sharing
// more than half of what the two cover. The one sharing most fits best, then one of the same kind, and then, at the
// very same place, the one numbered n. The screen's linkedArea does the same (testdata/links.json).
func areasAt(areas []work.Area, was reply.Area, n int) []int {
	var fit []int
	var best [3]float64
	for _, a := range areas {
		if a.Box == nil {
			continue
		}
		by := [3]float64{shared(*a.Box, was.Box)}
		if by[0] <= 0.5 {
			continue
		}
		if a.Kind == was.Kind {
			by[1] = 1
		}
		if a.N == n && by[0] == 1 {
			by[2] = 1
		}
		switch better := compare(by, best); {
		case better > 0:
			fit, best = []int{a.N}, by
		case better == 0:
			fit = append(fit, a.N)
		}
	}
	return fit
}

func compare(a, b [3]float64) int {
	for i := range a {
		if c := cmp.Compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return 0
}

// shared is the part two boxes (left, top, width, height) share of all they cover, from 0 to 1; 1 for the same box,
// one with no width or height too.
func shared(a, b [4]float64) float64 {
	if a == b {
		return 1
	}
	w := min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])
	h := min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])
	if w <= 0 || h <= 0 {
		return 0
	}
	// Each in a variable of its own, so that no product is fused with a sum and the screen reckons the same.
	both, sizeA, sizeB := w*h, a[2]*a[3], b[2]*b[3]
	return both / (sizeA + sizeB - both)
}

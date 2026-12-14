package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/marromugi/docslice/app/internal/reply"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/work"
)

// cannotSend says, for people, why a draft is not one the CLI would take in as it was meant.
type cannotSend struct{ why string }

func (c cannotSend) Error() string { return c.why }

// sentLinks is, by page and then by area number, the link to that area in the last reply sent on the page.
type sentLinks map[int]map[int]sentLink

type sentLink struct {
	upTo  int // the place in the reply of the last box linked to the area
	place [4]float64
}

// carried returns where the area of link l was when l was last sent, and whether l may have been sent before. A box
// keeps its place in the reply when it is changed, moves up when one before it is taken out, and a new box goes last:
// so a box sent with a link to the area stood at l's place or after it.
func (s sentLinks) carried(l reply.AreaLink) ([4]float64, bool) {
	sent, there := s[l.Page][l.Area]
	return sent.place, there && l.Index <= sent.upTo
}

// lastLinks reads the links the last reply sent on each page holds. One sent before the app kept where its area was is
// not among them.
func lastLinks(folder *work.Folder, replies []store.Reply) (sentLinks, error) {
	last := map[string]store.Reply{}
	for _, r := range replies {
		if was, there := last[r.Target]; r.Sent != nil && (!there || r.Sent.N > was.Sent.N) {
			last[r.Target] = r
		}
	}
	out := sentLinks{}
	for _, r := range last {
		links, err := reply.AreaLinks(r.JSON)
		if err != nil {
			return nil, err
		}
		if len(links) == 0 {
			continue
		}
		places, err := folder.AreaPlaces(r.Sent.N)
		if err != nil {
			// The links are still held to the areas there are; only a number that went to another area is missed.
			log.Printf("the areas linked to in send %d: %v", r.Sent.N, err)
			continue
		}
		for _, l := range links {
			if place, kept := places[l.Page][l.Area]; kept {
				if out[l.Page] == nil {
					out[l.Page] = map[int]sentLink{}
				}
				out[l.Page][l.Area] = sentLink{l.Index, place} // links come in the boxes' order
			}
		}
	}
	return out, nil
}

// linksHold returns where the areas replies are linked to by number are now, or a cannotSend when such a number is not
// on its page any more, or, for a link in last, is another area's. The CLI refuses all of a page's boxes for a link to
// a number the page doesn't have, and takes one that went to another area without a word. A page that isn't built has
// no areas to hold a link to; its replies go as they are.
func linksHold(folder *work.Folder, replies []json.RawMessage, last sentLinks) (work.AreaPlaces, error) {
	places := work.AreaPlaces{}
	for _, r := range replies {
		links, err := reply.AreaLinks(r)
		if err != nil {
			return nil, err
		}
		for _, l := range links {
			page, err := folder.Page(l.Page)
			switch {
			case errors.Is(err, work.ErrNoPage):
				continue
			case errors.Is(err, work.ErrMalformed):
				return nil, cannotSend{fmt.Sprintf("page %d could not be read from the WORK folder; if build is running, send again once it is done", l.Page)}
			case err != nil:
				return nil, err
			case page.Report == nil:
				continue
			}
			area, there := areaNumbered(page.Report.Areas, l.Area)
			if !there {
				return nil, cannotSend{fmt.Sprintf("on page %d, box %s is linked to area %d, which the page no longer has. Reload the page to see its areas as they are, then link it to something else, or take the link or the box out, and send again", l.Page, l.Box, l.Area)}
			}
			if was, sent := last.carried(l); sent {
				if now := areaAt(page.Report.Areas, was); now == nil {
					return nil, cannotSend{fmt.Sprintf("the areas of page %d were cut again since box %s was sent, and none is now where area %d was. Reload the page to see them, then link the box to something else, or take the link or the box out, and send again", l.Page, l.Box, l.Area)}
				} else if alike(area.Box, was) < alike(now.Box, was) {
					return nil, cannotSend{fmt.Sprintf("the areas of page %d were cut again since box %s was sent, and area %d is now where area %d was. Reload the page to see them, then link the box to area %d, or take the link or the box out, and send again", l.Page, l.Box, now.N, l.Area, now.N)}
				}
			}
			if area.Box != nil {
				if places[l.Page] == nil {
					places[l.Page] = map[int][4]float64{}
				}
				places[l.Page][l.Area] = *area.Box
			}
		}
	}
	return places, nil
}

func areaNumbered(areas []work.Area, n int) (work.Area, bool) {
	for _, a := range areas {
		if a.N == n {
			return a, true
		}
	}
	return work.Area{}, false
}

// areaAt returns the area most like place; nil when none overlaps it.
func areaAt(areas []work.Area, place [4]float64) *work.Area {
	var best *work.Area
	most := 0.0
	for i := range areas {
		if by := alike(areas[i].Box, place); by > most {
			best, most = &areas[i], by
		}
	}
	return best
}

// alike is the part two boxes (x, y, width, height) share of all they cover, from 0 to 1; 0 for no box.
func alike(a *[4]float64, b [4]float64) float64 {
	if a == nil {
		return 0
	}
	w := min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])
	h := min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h / (a[2]*a[3] + b[2]*b[3] - w*h)
}

// linkedFirst puts the replies linked to areas by number before the others, each in its order. The CLI takes replies in
// turn, and an answer, such as merge, can take away the area a later link names.
func linkedFirst(replies []json.RawMessage) ([]json.RawMessage, error) {
	var linked, others []json.RawMessage
	for _, r := range replies {
		links, err := reply.AreaLinks(r)
		if err != nil {
			return nil, err
		}
		if len(links) > 0 {
			linked = append(linked, r)
		} else {
			others = append(others, r)
		}
	}
	return append(linked, others...), nil
}

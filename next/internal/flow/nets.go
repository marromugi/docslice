package flow

import (
	"math"
	"strings"

	"github.com/marromugi/docslice/internal/model"
)

// tip is one end of a line: the line and which end.
type tip struct {
	ln *model.Line
	k  int
}

// nets joins the lines that run into each other into one line per way through them. Lines meet where a loose end
// lies on another line, and an end that touches or aims at a box is not loose. Where the lines that meet have arrows,
// each end without one is a start and each end with one a goal, and there is a line from every start to every goal:
// an elbow drawn in pieces is one line, a fork one line per branch, a merge one line per feeder. Lines that meet with
// no arrow and two free ends are one line; any other meeting is left as drawn.
func (b *building) nets(links []*model.Line) []*model.Line {
	group := make([]int, len(links))
	for i := range group {
		group[i] = i
	}
	var root func(i int) int
	root = func(i int) int {
		for group[i] != i {
			i = group[i]
		}
		return i
	}
	meets := map[tip]int{} // an end, and the line it runs into
	for i, ln := range links {
		for k := 0; k < 2; k++ {
			if !b.loose(ln, k) {
				continue
			}
			for j, o := range links {
				if j != i && toPath(ln.Ends[k], pathOf(o)) <= joinPx {
					meets[tip{ln, k}] = j
					group[root(i)] = root(j)
					break
				}
			}
		}
	}
	members := map[int][]int{}
	var order []int
	for i := range links {
		r := root(i)
		if _, ok := members[r]; !ok {
			order = append(order, r)
		}
		members[r] = append(members[r], i)
	}
	var out []*model.Line
	for _, r := range order {
		idx := members[r]
		if len(idx) == 1 {
			out = append(out, links[idx[0]])
			continue
		}
		var starts, goals []tip
		for _, i := range idx {
			for k := 0; k < 2; k++ {
				t := tip{links[i], k}
				if _, met := meets[t]; met {
					continue
				}
				if t.ln.Arrow[k] {
					goals = append(goals, t)
				} else {
					starts = append(starts, t)
				}
			}
		}
		var made []*model.Line
		switch {
		case len(goals) > 0 && len(starts) > 0:
			for _, s := range starts {
				for _, g := range goals {
					if way := b.way(links, idx, meets, s, g); way != nil {
						made = append(made, way)
					}
				}
			}
		case len(goals) == 0 && len(starts) == 2:
			if way := b.way(links, idx, meets, starts[0], starts[1]); way != nil {
				made = append(made, way)
			}
		}
		if len(made) == 0 {
			for _, i := range idx {
				out = append(out, links[i])
			}
			continue
		}
		out = append(out, made...)
	}
	return out
}

// loose reports whether a line's end is tied to nothing and neither touches nor aims at a box.
func (b *building) loose(ln *model.Line, k int) bool {
	if _, ok := b.nodeOf[ln.Connects[k]]; ok && ln.Connects[k] != "" {
		return false
	}
	for _, n := range b.nodes {
		if toBox(ln.Ends[k], n.box) <= nearPx {
			return false
		}
	}
	return b.aimedAt(ln, k) == nil
}

// way is the line through a group of lines from one free end to another, or nil when none runs between them. It goes
// through the points where the lines meet.
func (b *building) way(links []*model.Line, idx []int, meets map[tip]int, from, to tip) *model.Line {
	in := map[*model.Line]bool{}
	for _, i := range idx {
		in[links[i]] = true
	}
	// two lines are next to each other where an end of one runs into the other; the point is that end
	type step struct {
		to *model.Line
		at model.Point
	}
	next := map[*model.Line][]step{}
	for t, j := range meets {
		if in[t.ln] {
			next[t.ln] = append(next[t.ln], step{links[j], t.ln.Ends[t.k]})
			next[links[j]] = append(next[links[j]], step{t.ln, t.ln.Ends[t.k]})
		}
	}
	type visit struct {
		ln   *model.Line
		path []model.Point
		ids  []string
	}
	queue := []visit{{from.ln, []model.Point{from.ln.Ends[from.k]}, []string{from.ln.ID}}}
	seen := map[*model.Line]bool{from.ln: true}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		if v.ln == to.ln {
			path := append(append([]model.Point(nil), v.path...), to.ln.Ends[to.k])
			var boxes []model.Box
			dashed := false
			for _, id := range v.ids {
				for _, i := range idx {
					if links[i].ID == id {
						boxes, dashed = append(boxes, links[i].Box), dashed || links[i].Dashed
					}
				}
			}
			return &model.Line{ID: strings.Join(v.ids, "+"), Box: model.Union(boxes), Ends: [2]model.Point{path[0], path[len(path)-1]}, Path: path,
				Connects: [2]string{from.ln.Connects[from.k], to.ln.Connects[to.k]}, Dashed: dashed, Arrow: [2]bool{from.ln.Arrow[from.k], to.ln.Arrow[to.k]},
				Group: from.ln.Group}
		}
		for _, s := range next[v.ln] {
			if !seen[s.to] {
				seen[s.to] = true
				queue = append(queue, visit{s.to, append(append([]model.Point(nil), v.path...), s.at), append(append([]string(nil), v.ids...), s.to.ID)})
			}
		}
	}
	return nil
}

// headPx is how large an arrowhead drawn as a shape of its own may be, and how far its middle may lie from the end
// it heads.
const headPx = 16.0

// drawnTips takes the arrows drawn as shapes of their own. A small triangle with no text whose middle lies at a
// line's end is that end's arrowhead. A block arrow with no text is a line from its tail to its head, its middle
// across. It returns the shapes left, and the lines with the heads put on them and the block arrows added.
func drawnTips(shapes []*model.Shape, links []*model.Line) ([]*model.Shape, []*model.Line) {
	var left []*model.Shape
	for _, s := range shapes {
		if s.Text != "" || s.Kind != model.KindShape {
			left = append(left, s)
			continue
		}
		if s.Geometry == "triangle" && math.Max(s.Box.W, s.Box.H) <= headPx {
			if i, k, ok := endAt(links, s.Box.Centre()); ok {
				ln := *links[i]
				ln.Arrow[k] = true
				links[i] = &ln
				continue
			}
		}
		if ln, ok := blockArrow(s); ok {
			links = append(links, ln)
			continue
		}
		left = append(left, s)
	}
	return left, links
}

// endAt returns the line end nearest a point, when one lies within headPx of it.
func endAt(links []*model.Line, p model.Point) (int, int, bool) {
	best, at, k := headPx, -1, 0
	for i, ln := range links {
		for e := 0; e < 2; e++ {
			if d := dist(ln.Ends[e], p); d <= best {
				best, at, k = d, i, e
			}
		}
	}
	return at, k, at >= 0
}

// blockArrow returns the line a block arrow stands for: from the middle of its tail edge to its tip.
func blockArrow(s *model.Shape) (*model.Line, bool) {
	b := s.Box
	var from, to model.Point
	switch s.Geometry {
	case "rightArrow", "notchedRightArrow", "stripedRightArrow":
		from, to = model.Point{X: b.X, Y: b.Y + b.H/2}, model.Point{X: b.X + b.W, Y: b.Y + b.H/2}
	case "leftArrow":
		from, to = model.Point{X: b.X + b.W, Y: b.Y + b.H/2}, model.Point{X: b.X, Y: b.Y + b.H/2}
	case "downArrow":
		from, to = model.Point{X: b.X + b.W/2, Y: b.Y}, model.Point{X: b.X + b.W/2, Y: b.Y + b.H}
	case "upArrow":
		from, to = model.Point{X: b.X + b.W/2, Y: b.Y + b.H}, model.Point{X: b.X + b.W/2, Y: b.Y}
	default:
		return nil, false
	}
	return &model.Line{ID: s.ID, Box: b, Ends: [2]model.Point{from, to}, Path: []model.Point{from, to}, Arrow: [2]bool{false, true}, Group: s.Group}, true
}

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
// no arrow and two free ends are one line; any other meeting is left as drawn. A loose end runs into a line whose end
// it meets before one it only touches, so lines drawn in pieces across each other are not joined at the crossing.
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
			j := -1
			for o, other := range links {
				if o != i && (dist(ln.Ends[k], other.Ends[0]) <= joinPx || dist(ln.Ends[k], other.Ends[1]) <= joinPx) {
					j = o
					break
				}
			}
			for o, other := range links {
				if j < 0 && o != i && toPath(ln.Ends[k], pathOf(other)) <= joinPx {
					j = o
				}
			}
			if j >= 0 {
				meets[tip{ln, k}] = j
				group[root(i)] = root(j)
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
					if way := b.way(links, idx, meets, s, g); way != nil && !sameWay(made, way) {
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
		for _, m := range made {
			b.joined[m] = true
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

// sameWay reports whether a line runs between the same two points as one already made: a piece drawn twice over
// gives one line, not two.
func sameWay(made []*model.Line, ln *model.Line) bool {
	for _, m := range made {
		if dist(m.Ends[0], ln.Ends[0]) <= joinPx && dist(m.Ends[1], ln.Ends[1]) <= joinPx {
			return true
		}
	}
	return false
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
		ln    *model.Line
		path  []model.Point // where it starts, then each point where it goes on to the next line
		lines []*model.Line
	}
	queue := []visit{{from.ln, []model.Point{from.ln.Ends[from.k]}, []*model.Line{from.ln}}}
	seen := map[*model.Line]bool{from.ln: true}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		if v.ln == to.ln {
			stops := append(append([]model.Point(nil), v.path...), to.ln.Ends[to.k])
			path := []model.Point{stops[0]}
			var boxes []model.Box
			var ids []string
			dashed := false
			for i, ln := range v.lines {
				path = append(path, stretch(pathOf(ln), stops[i], stops[i+1])[1:]...)
				boxes, ids, dashed = append(boxes, ln.Box), append(ids, ln.ID), dashed || ln.Dashed
			}
			return &model.Line{ID: strings.Join(ids, "+"), Box: model.Union(boxes), Ends: [2]model.Point{path[0], path[len(path)-1]}, Path: path,
				Connects: [2]string{from.ln.Connects[from.k], to.ln.Connects[to.k]}, Dashed: dashed, Arrow: [2]bool{from.ln.Arrow[from.k], to.ln.Arrow[to.k]},
				Group: from.ln.Group}
		}
		for _, s := range next[v.ln] {
			if !seen[s.to] {
				seen[s.to] = true
				queue = append(queue, visit{s.to, append(append([]model.Point(nil), v.path...), s.at), append(append([]*model.Line(nil), v.lines...), s.to)})
			}
		}
	}
	return nil
}

// headPx is how large an arrowhead drawn as a shape of its own may be, and how far its middle may lie from the end
// it heads.
const headPx = 16.0

// drawnTips takes the lines and arrowheads drawn as shapes of their own. A small triangle with no text whose middle
// lies at a line's end, on the line's side of it, is that end's arrowhead. A shape with no text that draws a stroke (an
// open freeform, a block arrow) is a line. It returns the shapes left, and the lines with the heads put on them and the
// strokes added.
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
		if s.Stroke != nil {
			links = append(links, s.Stroke)
			continue
		}
		left = append(left, s)
	}
	return left, links
}

// endAt returns the line end nearest a point that lies within headPx of it. An end the point lies on the line's side
// of comes first, so a head drawn at a point where two lines meet heads the line it lies along; else a head drawn past
// an end, where the line stops at its base, heads that end.
func endAt(links []*model.Line, p model.Point) (int, int, bool) {
	var best [2]float64 // along the line, past the end
	var at, k [2]int
	for side := range best {
		best[side], at[side] = headPx, -1
	}
	for i, ln := range links {
		for e := 0; e < 2; e++ {
			end := ln.Ends[e]
			inner, ok := inward(pathOf(ln), e)
			if !ok {
				continue
			}
			side := 0
			if (p.X-end.X)*(inner.X-end.X)+(p.Y-end.Y)*(inner.Y-end.Y) < 0 {
				side = 1
			}
			if d := dist(end, p); d < best[side] {
				best[side], at[side], k[side] = d, i, e
			}
		}
	}
	for side := range at {
		if at[side] >= 0 {
			return at[side], k[side], true
		}
	}
	return -1, 0, false
}

// stretch is the run of a path from a to b, both on it or near it, with the bends between them.
func stretch(path []model.Point, a, b model.Point) []model.Point {
	ta, tb := runTo(path, a), runTo(path, b)
	out := []model.Point{a}
	if ta <= tb {
		for i := int(math.Floor(ta)) + 1; float64(i) < tb; i++ {
			out = append(out, path[i])
		}
	} else {
		for i := int(math.Ceil(ta)) - 1; float64(i) > tb; i-- {
			out = append(out, path[i])
		}
	}
	return append(out, b)
}

// runTo is where on a path the point nearest p lies: the number of the stretch it lies on, and how far along it.
func runTo(path []model.Point, p model.Point) float64 {
	best, at := math.Inf(1), 0.0
	for i := 0; i+1 < len(path); i++ {
		a, c := path[i], path[i+1]
		dx, dy := c.X-a.X, c.Y-a.Y
		f := 0.0
		if l := dx*dx + dy*dy; l > 0 {
			f = math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l))
		}
		if d := dist(p, model.Point{X: a.X + f*dx, Y: a.Y + f*dy}); d < best {
			best, at = d, float64(i)+f
		}
	}
	return at
}

// drawnOut leaves out the lines that run nowhere: all their points are one.
func drawnOut(links []*model.Line) []*model.Line {
	var out []*model.Line
	for _, ln := range links {
		if _, ok := inward(pathOf(ln), 0); ok {
			out = append(out, ln)
		}
	}
	return out
}

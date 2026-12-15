package flow

import (
	"math"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pynum"
)

const (
	nearPx   = 8.0  // a loose line end this close to a shape is taken to touch it
	joinPx   = 4.0  // a loose line end this close to another line joins that line
	labelPx  = 40.0 // a free text further than this from every line stays unassigned
	touchPx  = 6.0  // a free text this close to a nameless shape is its name
	onLinePx = 2.0  // a free text this close to a line lies on it
	samePx   = 1.0  // boxes that differ by no more than this are the same place
	reachPx  = 30.0 // a loose line end aims at the first box its line, run on, enters within this
)

// hypot is the length of (x, y), rounded as the exact length rounds.
func hypot(x, y float64) float64 {
	xx, yy := x*x, y*y
	ex, ey := math.FMA(x, x, -xx), math.FMA(y, y, -yy)
	s := xx + yy
	v := s - xx
	err := (xx - (s - v)) + (yy - v) + ex + ey
	r := math.Sqrt(s)
	if r == 0 || math.IsInf(r, 0) || math.IsNaN(r) {
		return r
	}
	return r + (math.FMA(-r, r, s)+err)/(2*r)
}

func dist(a, b model.Point) float64 { return hypot(a.X-b.X, a.Y-b.Y) }

// along returns a point's place along an axis: 0 across the page, 1 down it.
func along(p model.Point, axis int) float64 {
	if axis == 0 {
		return p.X
	}
	return p.Y
}

// from and size are a box's start and extent along an axis.
func from(b model.Box, axis int) float64 {
	if axis == 0 {
		return b.X
	}
	return b.Y
}

func size(b model.Box, axis int) float64 {
	if axis == 0 {
		return b.W
	}
	return b.H
}

func toBox(p model.Point, b model.Box) float64 {
	return hypot(math.Max(math.Max(b.X-p.X, 0), p.X-(b.X+b.W)), math.Max(math.Max(b.Y-p.Y, 0), p.Y-(b.Y+b.H)))
}

// between is how far two boxes are apart; 0 when they touch or overlap.
func between(a, b model.Box) float64 {
	return hypot(math.Max(math.Max(a.X-(b.X+b.W), b.X-(a.X+a.W)), 0), math.Max(math.Max(a.Y-(b.Y+b.H), b.Y-(a.Y+a.H)), 0))
}

func toPath(p model.Point, path []model.Point) float64 {
	best := math.Inf(1)
	for i := 0; i+1 < len(path); i++ {
		a, b := path[i], path[i+1]
		vx, vy := b.X-a.X, b.Y-a.Y
		length := float64(vx*vx) + float64(vy*vy)
		t := 0.0
		if length != 0 {
			t = math.Max(0, math.Min(1, (float64((p.X-a.X)*vx)+float64((p.Y-a.Y)*vy))/length))
		}
		best = math.Min(best, hypot(p.X-(a.X+float64(t*vx)), p.Y-(a.Y+float64(t*vy))))
	}
	return best
}

// walk calls f at points about two px apart along each stretch of a line, both ends of each included.
func walk(path []model.Point, f func(model.Point)) {
	for i := 0; i+1 < len(path); i++ {
		a, c := path[i], path[i+1]
		steps := max(1, int(math.Floor(dist(a, c)/2)))
		for k := 0; k <= steps; k++ {
			f(model.Point{X: a.X + float64((c.X-a.X)*float64(k))/float64(steps), Y: a.Y + float64((c.Y-a.Y)*float64(k))/float64(steps)})
		}
	}
}

// boxToPath is how far a box lies from a line: 0 where the line touches or crosses it.
func boxToPath(b model.Box, path []model.Point) float64 {
	best := math.Inf(1)
	walk(path, func(p model.Point) { best = math.Min(best, toBox(p, b)) })
	return best
}

// tooClose reports whether the runner-up is too near the winner to call it.
func tooClose(best, second float64) bool {
	return second <= math.Max(best*1.5, best+6)
}

// alongPath returns the point d px along a line from its first point, or its middle when it is shorter than 2d.
func alongPath(path []model.Point, d float64) model.Point {
	var lengths []float64
	for i := 0; i+1 < len(path); i++ {
		lengths = append(lengths, dist(path[i], path[i+1]))
	}
	d = math.Min(d, pynum.Sum(lengths)/2)
	for i, step := range lengths {
		if a, c := path[i], path[i+1]; d <= step && step != 0 {
			return model.Point{X: a.X + float64((c.X-a.X)*d)/step, Y: a.Y + float64((c.Y-a.Y)*d)/step}
		}
		d -= step
	}
	return path[len(path)-1]
}

func nearestOn(path []model.Point, p model.Point) model.Point {
	var best *model.Point
	walk(path, func(q model.Point) {
		if best == nil || dist(q, p) < dist(*best, p) {
			best = &q
		}
	})
	return *best
}

func reversed(path []model.Point) []model.Point {
	out := make([]model.Point, len(path))
	for i, p := range path {
		out[len(path)-1-i] = p
	}
	return out
}

func pathOf(ln *model.Line) []model.Point {
	if len(ln.Path) > 0 {
		return ln.Path
	}
	return ln.Ends[:]
}

// ahead is how far a line, run on past its end k in the way its last stretch points, goes before it enters a box: 0
// when the end lies in the box, +Inf when it never does.
func ahead(ln *model.Line, k int, b model.Box) float64 {
	path := pathOf(ln)
	q := path[len(path)-1]
	if k == 0 {
		q = path[0]
	}
	p, ok := inward(path, k)
	if !ok {
		return math.Inf(1)
	}
	length := dist(p, q)
	dx, dy := (q.X-p.X)/length, (q.Y-p.Y)/length
	lo, hi := 0.0, math.Inf(1)
	for _, s := range [][4]float64{{q.X, dx, b.X, b.X + b.W}, {q.Y, dy, b.Y, b.Y + b.H}} {
		from, d, start, end := s[0], s[1], s[2], s[3]
		if d == 0 {
			if from < start || from > end {
				return math.Inf(1)
			}
			continue
		}
		t1, t2 := (start-from)/d, (end-from)/d
		lo, hi = math.Max(lo, math.Min(t1, t2)), math.Min(hi, math.Max(t1, t2))
	}
	if lo > hi {
		return math.Inf(1)
	}
	return lo
}

// inward returns the first point of a path, going in from its end k, that is not that end: where the line comes from.
func inward(path []model.Point, k int) (model.Point, bool) {
	i, step := 0, 1
	if k == 1 {
		i, step = len(path)-1, -1
	}
	if len(path) == 0 {
		return model.Point{}, false
	}
	for end := path[i]; i >= 0 && i < len(path); i += step {
		if path[i] != end {
			return path[i], true
		}
	}
	return model.Point{}, false
}

package flow

import (
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pynum"
	"github.com/marromugi/docslice/internal/pytext"
)

// node is a box of the flow.
type node struct {
	box   model.Box
	name  string
	shown string // the name with its paragraphs kept apart; written in place of the name while the two say the same
	mark  string // how the name was found: "" from the file, byPosition, unsettled
	shape string
	ids   map[string]bool
	told  map[string]bool // ids of the shapes its name was read from
	guess bool            // a bare text that a line's end was put at by position, made a box
}

// end is what a line's end is at.
type end struct {
	n     *node
	mark  string
	joins *model.Line // the line it runs into, until that line's own end is known
	open  bool        // nothing has settled it yet
}

type edge struct {
	line      *model.Line
	ends      [2]end
	label     string
	labelMark string
}

// run returns the edge's ends in the direction the arrow points.
func (e *edge) run() (a, b *node, ma, mb string) {
	if e.line.Arrow[0] && !e.line.Arrow[1] {
		return e.ends[1].n, e.ends[0].n, e.ends[1].mark, e.ends[0].mark
	}
	return e.ends[0].n, e.ends[1].n, e.ends[0].mark, e.ends[1].mark
}

func (e *edge) at(n *node) bool { return e.ends[0].n == n || e.ends[1].n == n }

func (e *edge) hasArrow() bool { return e.line.Arrow[0] || e.line.Arrow[1] }

// sign returns how the line is written leaving a box, and arriving at one.
func (e *edge) sign() [2]string {
	switch {
	case !e.hasArrow():
		return [2]string{"…", "…"}
	case e.line.Dashed:
		return [2]string{"⇢", "⇠"}
	}
	return [2]string{"→", "←"}
}

// thing is a candidate for a line's end: a box, or a text that stands apart from every box.
type thing struct {
	n    *node
	text *model.Shape
}

func (t thing) box() model.Box {
	if t.n != nil {
		return t.n.box
	}
	return t.text.Box
}

// way is one way to share texts out: which is the box's name, and which line each other one labels.
type way struct {
	cost   float64
	named  *model.Shape
	labels []labelled
}

type labelled struct {
	text *model.Shape
	line *edge
}

func (w way) same(v way) bool {
	if w.named != v.named || len(w.labels) != len(v.labels) {
		return false
	}
	for i := range w.labels {
		if w.labels[i].line != v.labels[i].line {
			return false
		}
	}
	return true
}

// ask is an unsettled spot that can be answered, until the question is worded.
type ask struct {
	key string
	// a line end that reaches nothing
	isEnd  bool
	end    int
	line   *model.Line
	point  model.Point
	things []thing
	// texts beside a nameless box, or a text between lines
	node  *node
	texts []*model.Shape
	lines []*edge
	ways  []way
}

type spot struct {
	box   model.Box
	asked bool
}

type building struct {
	page    *model.Page
	answers map[string]string
	others  map[string]bool
	hidden  map[string]bool

	links  []*model.Line
	joined map[*model.Line]bool // lines nets made of several drawn ones: their ends are settled by position
	nodes  []*node
	nodeOf map[string]*node
	free   []*model.Shape
	edges  []*edge
	byLine map[*model.Line]*edge
	onLine map[*model.Shape]bool

	asks     []ask
	applied  []string
	refused  map[string]string
	aside    []*model.Shape
	asked    int
	written  int
	spots    []spot
	bands    []*lane
	inner    []*lane
	parting  []*model.Line
	order    []*node
	number   map[*node]int
	outOf    map[*node][]*edge
	reached  map[*node]bool
	unlinked []*node
	alone    []*node // the boxes no line reaches, named or not, that are this area's
	guessed  []*node // the boxes made of bare texts a line's end was put at by position, that are this area's

	heads     []*head        // what the lanes question numbers: what may head a lane, by place
	laneHeads []int          // the numbers of those that head the lanes read, 1-based
	headed    []*model.Shape // the shapes that head the lanes read
	lanesSaid bool           // the lanes question is answered
	picked    bool           // the lanes question's answer picks the headers, those of the layout among them
	laid      []*head        // the layout's texts that may head a lane, as the lanes question numbers them

	picks     []pick // what the lines question numbers
	linesSaid bool   // the lines question is answered
	redrawn   bool   // its answer wrote the lines out, in place of those of the page
}

// panel reports whether a box is a panel behind the whole flow: a nameless rectangle holding the middle of every
// other box.
func (b *building) panel(n *node) bool {
	if n.name != "" {
		return false
	}
	for i := range b.page.Shapes {
		if s := &b.page.Shapes[i]; n.ids[s.ID] && (s.Kind == model.KindPicture || s.Geometry != "rect" && s.Geometry != "roundRect") {
			return false
		}
	}
	for _, o := range b.nodes {
		if o != n && !n.box.Holds(o.box.Centre()) {
			return false
		}
	}
	return len(b.nodes) > 1
}

func set(ids ...string) map[string]bool {
	out := map[string]bool{}
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func sorted(ids map[string]bool) []string {
	out := make([]string, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func (b *building) removeFree(f *model.Shape) {
	for i, o := range b.free {
		if o == f {
			b.free = append(b.free[:i:i], b.free[i+1:]...)
			return
		}
	}
}

func (b *building) removeNode(n *node) {
	for i, o := range b.nodes {
		if o == n {
			b.nodes = append(b.nodes[:i:i], b.nodes[i+1:]...)
			return
		}
	}
}

// answerTo returns the answer to a question: nil when the question is open, accepted when it stays as it is.
func (b *building) answerTo(key string, texts []string, lines int, withName bool) (read *said, accepted bool) {
	given, own := b.answers[key]
	if !own {
		given = b.answers[Every]
	}
	if given == "" || given == kinds.Accept {
		if given != "" && own {
			b.applied = append(b.applied, key)
		}
		return nil, given == kinds.Accept
	}
	read, why := readAnswer(given, texts, lines, withName)
	if read == nil {
		b.refused[key] = why
		return nil, false
	}
	b.applied = append(b.applied, key)
	b.written += read.written
	return read, false
}

func textNode(f *model.Shape, told bool) *node {
	n := &node{box: f.Box, name: pytext.Bare(f.Text), shown: shown(f.Text), shape: "文字", ids: set(f.ID), told: set()}
	if told {
		n.told = set(f.ID)
	}
	return n
}

// endOf says what the file or the page puts a line's end at.
func (b *building) endOf(ln *model.Line, k int) end {
	if n, ok := b.nodeOf[ln.Connects[k]]; ok && ln.Connects[k] != "" {
		if b.joined[ln] {
			return end{n: n, mark: byPosition}
		}
		return end{n: n}
	}
	pt := ln.Ends[k]
	if n := b.aimedAt(ln, k); n != nil {
		return end{n: n, mark: byPosition}
	}
	var near []*node
	for _, n := range b.nodes {
		if toBox(pt, n.box) <= nearPx {
			near = append(near, n)
		}
	}
	if len(near) == 1 {
		return end{n: near[0], mark: byPosition}
	}
	if len(near) == 0 {
		var texts []*model.Shape
		for _, f := range b.free {
			if toBox(pt, f.Box) <= nearPx {
				texts = append(texts, f)
			}
		}
		if len(texts) == 1 { // the line points at a bare text: that text is a node
			f := texts[0]
			b.removeFree(f)
			n := textNode(f, true)
			n.guess = true
			b.nodes, b.nodeOf[f.ID] = append(b.nodes, n), n
			return end{n: n, mark: byPosition}
		}
		var joined *model.Line
		best := math.Inf(1)
		for _, o := range b.links {
			if d := toPath(pt, pathOf(o)); o != ln && (joined == nil || d < best) {
				joined, best = o, d
			}
		}
		if joined != nil && best <= joinPx {
			return end{joins: joined, mark: byPosition}
		}
	}
	return end{open: true}
}

// aimedAt returns the one box a loose line end aims at: the first its line, run on, enters within reachPx. A box that
// holds both of the line's ends is what the line is drawn on, not what it points at.
func (b *building) aimedAt(ln *model.Line, k int) *node {
	var best *node
	bestAt, tied := math.Inf(1), false
	for _, n := range b.nodes {
		if n.box.Holds(ln.Ends[0]) && n.box.Holds(ln.Ends[1]) {
			continue
		}
		switch at := ahead(ln, k, n.box); {
		case at < bestAt:
			best, bestAt, tied = n, at, false
		case at == bestAt:
			tied = true
		}
	}
	if best == nil || bestAt > reachPx || tied {
		return nil
	}
	return best
}

// openEnd settles an end nothing else settles: by an answer, else by asking, with the nearest things as the
// candidates (not what the line's other end is at).
func (b *building) openEnd(ln *model.Line, k int, far *node) end {
	pt := ln.Ends[k]
	var all []thing
	for _, n := range b.nodes {
		all = append(all, thing{n: n})
	}
	for _, f := range b.free { // a text laid over a shape stands with that shape, not beside it as a candidate of its own
		apart := true
		for _, n := range b.nodes {
			apart = apart && between(f.Box, n.box) != 0
		}
		if apart {
			all = append(all, thing{text: f})
		}
	}
	var things []thing
	for _, t := range all {
		if t.n == nil || t.n != far {
			things = append(things, t)
		}
	}
	sort.SliceStable(things, func(i, j int) bool { return toBox(pt, things[i].box()) < toBox(pt, things[j].box()) })
	things = things[:min(3, len(things))]
	key := "e" + ln.ID + "ab"[k:k+1]
	texts := make([]string, len(things))
	for i, t := range things {
		if t.n != nil {
			texts[i] = t.n.name
		} else {
			texts[i] = t.text.Text
		}
	}
	given, accepted := b.answerTo(key, texts, 1, false)
	if accepted || given != nil && given.label(0) == "" {
		return end{} // it is tied to nothing, and that is settled
	}
	if given != nil && len(given.used) > 0 {
		t := things[given.used[0]-1]
		if t.n == nil {
			b.removeFree(t.text)
			t.n = textNode(t.text, false)
			b.nodes, b.nodeOf[t.text.ID] = append(b.nodes, t.n), t.n
		}
		return end{n: t.n}
	}
	if given != nil { // words that name none of the candidates
		for i, a := range b.applied {
			if a == key {
				b.applied = append(b.applied[:i:i], b.applied[i+1:]...)
				break
			}
		}
		b.written--
		b.refused[key] = "the answer names none of the numbered candidates"
	}
	b.spots = append(b.spots, spot{model.Box{X: pt.X - 8, Y: pt.Y - 8, W: 16, H: 16}, true})
	b.asked++
	b.asks = append(b.asks, ask{key: key, isEnd: true, end: k, line: ln, point: pt, things: things})
	return end{mark: unsettled}
}

// offLine is how far a text's middle is from each line, less half the text's own size.
func (b *building) offLine(f *model.Shape) []float64 {
	c, out := f.Box.Centre(), make([]float64, len(b.edges))
	for i, e := range b.edges {
		out[i] = math.Max(toPath(c, pathOf(e.line))-math.Min(f.Box.W, f.Box.H)/2, 0)
	}
	return out
}

func byPlace(a, b model.Box) bool { return a.Y < b.Y || a.Y == b.Y && a.X < b.X }

// permutations calls f with every way to pick r of the items in order, in the order of their places.
func permutations(items []*edge, r int, f func([]*edge)) {
	picked, used := make([]*edge, 0, r), make([]bool, len(items))
	var rec func()
	rec = func() {
		if len(picked) == r {
			f(append([]*edge(nil), picked...))
			return
		}
		for i, it := range items {
			if !used[i] {
				used[i], picked = true, append(picked, it)
				rec()
				used[i], picked = false, picked[:len(picked)-1]
			}
		}
	}
	rec()
}

// together settles several texts beside one nameless shape as a whole: each line at the shape takes at most one as
// its label, and at most one is the shape's name. The cheapest way to share them out wins; a close second leaves it
// open. It reports whether the texts could be shared out this way at all.
func (b *building) together(n *node, texts []*model.Shape) bool {
	var at []*edge
	for _, e := range b.edges {
		if e.at(n) && len(at) < len(letters) {
			at = append(at, e)
		}
	}
	if len(at) == 0 || len(texts) > len(at)+1 || len(texts) > 5 {
		return false
	}
	texts = append([]*model.Shape(nil), texts...)
	sort.SliceStable(texts, func(i, j int) bool { return byPlace(texts[i].Box, texts[j].Box) })
	ways, mark := shareOut(n, texts, at)
	best := ways[0]
	key := "n" + sorted(n.ids)[0]
	index := func(e *edge) int { return slices.Index(at, e) }
	nameIs := ""
	if best.named != nil {
		nameIs = pytext.Bare(best.named.Text)
	}
	labelIs := map[int]string{}
	for _, l := range best.labels {
		labelIs[index(l.line)] = pytext.Bare(l.text.Text)
	}
	asked := append(append([]*edge(nil), at...), b.passing(texts, at)...)
	var unused []*model.Shape
	if mark == unsettled {
		names := make([]string, len(texts))
		for i, f := range texts {
			names[i] = f.Text
		}
		given, accepted := b.answerTo(key, names, len(asked), true)
		if accepted {
			mark = ""
		} else if given != nil {
			nameIs, labelIs, mark = "", map[int]string{}, ""
			if given.name != nil {
				nameIs = *given.name
			}
			for _, l := range given.labels {
				labelIs[l.line] = l.text
			}
			for k, f := range texts {
				if !slices.Contains(given.used, k+1) {
					unused = append(unused, f)
				}
			}
		}
	}
	if nameIs != "" {
		n.name, n.mark, n.told = nameIs, mark, set()
		for _, f := range texts {
			for _, word := range pytext.Fields(nameIs) {
				if pytext.Bare(f.Text) == word {
					n.told[f.ID] = true
				}
			}
		}
	}
	said := 0
	for k, text := range labelIs {
		if text != "" {
			said++
			if asked[k].label != "" {
				text = asked[k].label + " " + text
			}
			asked[k].label = text
		}
		if mark != "" {
			asked[k].labelMark = mark
		}
	}
	for _, f := range texts {
		b.removeFree(f)
	}
	b.aside = append(b.aside, unused...)
	if mark == unsettled {
		b.spots = append(b.spots, spot{n.box, true})
		b.asked += said
		if nameIs != "" {
			b.asked++
		}
		var different []way
		for k, w := range ways {
			seen := false
			for _, v := range ways[:k] {
				seen = seen || w.same(v)
			}
			if !seen {
				different = append(different, w)
			}
		}
		b.asks = append(b.asks, ask{key: key, node: n, texts: texts, lines: asked, ways: different[:min(3, len(different))]})
	}
	return true
}

// shareOut returns every way to share texts out among the lines at a nameless shape, the cheapest first, and how
// the cheapest is settled: by position when every text also lands there on its own and no other way comes close.
func shareOut(n *node, texts []*model.Shape, at []*edge) ([]way, string) {
	type pair struct {
		f *model.Shape
		e *edge
	}
	toLine := map[pair]float64{}
	for _, f := range texts {
		for _, e := range at {
			toLine[pair{f, e}] = boxToPath(f.Box, pathOf(e.line))
		}
	}
	var ways []way
	for _, named := range append([]*model.Shape{nil}, texts...) {
		var others []*model.Shape
		for _, f := range texts {
			if f != named {
				others = append(others, f)
			}
		}
		if len(others) > len(at) {
			continue
		}
		permutations(at, len(others), func(picked []*edge) {
			costs := make([]float64, len(others))
			labels := make([]labelled, len(others))
			for i, f := range others {
				costs[i], labels[i] = toLine[pair{f, picked[i]}], labelled{f, picked[i]}
			}
			cost := pynum.Sum(costs)
			if named != nil {
				cost = between(named.Box, n.box) + cost
			}
			ways = append(ways, way{cost, named, labels})
		})
	}
	sort.SliceStable(ways, func(i, j int) bool { return ways[i].cost < ways[j].cost })
	best := ways[0]
	other := math.Inf(1)
	for _, w := range ways[1:] {
		if !w.same(best) {
			other = w.cost
			break
		}
	}
	own := func(f *model.Shape) *edge { // where a text lands on its own: nil when nearer the shape than every line
		var to *edge
		least := math.Inf(1)
		for i, e := range at {
			if d := toLine[pair{f, e}]; i == 0 || d < least {
				to, least = e, d
			}
		}
		if between(f.Box, n.box) < least {
			return nil
		}
		return to
	}
	agree := best.named == nil || own(best.named) == nil
	for _, l := range best.labels {
		agree = agree && own(l.text) == l.line
	}
	if agree && !tooClose(best.cost, other) {
		return ways, byPosition
	}
	return ways, unsettled
}

// passing returns the lines not among at that run near the texts, the nearest first, as many as there are
// letters left for.
func (b *building) passing(texts []*model.Shape, at []*edge) []*edge {
	nearest := func(e *edge) float64 {
		least := math.Inf(1)
		for _, f := range texts {
			least = math.Min(least, boxToPath(f.Box, pathOf(e.line)))
		}
		return least
	}
	var near []*edge
	for _, e := range b.edges {
		if !slices.Contains(at, e) && nearest(e) <= labelPx {
			near = append(near, e)
		}
	}
	sort.SliceStable(near, func(i, j int) bool { return nearest(near[i]) < nearest(near[j]) })
	return near[:min(len(near), len(letters)-len(at))]
}

// name gives each nameless box the texts written over it or beside it.
func (b *building) name() {
	var nameless []*node
	for _, n := range b.nodes {
		if n.name == "" {
			nameless = append(nameless, n)
		}
	}
	for _, n := range nameless {
		over := func(f *model.Shape) bool { return n.box.Holds(f.Box.Centre()) }
		var nearIt []*model.Shape
		for _, f := range b.free {
			if between(f.Box, n.box) <= touchPx {
				nearIt = append(nearIt, f)
			}
		}
		// texts written over the shape and on no line are its name, all of them; failing that, one over it or beside
		// it and on no line (a line that ends at the shape runs under the frame of a text written over it: that text
		// is still the shape's, not the line's)
		leaves := func(f *model.Shape) bool {
			for i, d := range b.offLine(f) {
				if d <= onLinePx && !b.edges[i].at(n) {
					return false
				}
			}
			return true
		}
		var written []*model.Shape
		for _, f := range nearIt {
			if over(f) && (!b.onLine[f] || leaves(f)) {
				written = append(written, f)
			}
		}
		sort.SliceStable(written, func(i, j int) bool { return byPlace(written[i].Box, written[j].Box) })
		if len(written) > 0 {
			overShape := len(written) == len(nearIt)
			if !overShape {
				overShape = true
				for _, f := range written {
					overShape = overShape && between(f.Box, n.box) == 0 && f.Box.Area() <= n.box.Area()
				}
			}
			var names, shows []string
			n.told = set()
			for _, f := range written {
				names, shows = append(names, pytext.Bare(f.Text)), append(shows, shown(f.Text))
				n.told[f.ID] = true
				b.removeFree(f)
			}
			n.name, n.shown, n.mark = strings.Join(names, ""), strings.Join(shows, " "), unsettled
			if overShape {
				n.mark = byPosition
			}
			continue
		}
		if len(nearIt) > 1 && b.together(n, nearIt) {
			continue
		}
		var touching []*model.Shape
		for _, f := range nearIt {
			if over(f) {
				touching = append(touching, f)
			}
		}
		if len(touching) == 0 {
			for _, f := range nearIt {
				if !b.onLine[f] {
					touching = append(touching, f)
				}
			}
		}
		sort.SliceStable(touching, func(i, j int) bool {
			return dist(touching[i].Box.Centre(), n.box.Centre()) < dist(touching[j].Box.Centre(), n.box.Centre())
		})
		if len(touching) > 0 {
			f := touching[0]
			n.shown, n.name, n.told, n.mark = shown(f.Text), pytext.Bare(f.Text), set(f.ID), byPosition
			if len(nearIt) > 1 { // any other text near the shape leaves the name open
				n.mark = unsettled
				b.spots = append(b.spots, spot{n.box, false})
			}
			b.removeFree(f)
		}
	}
}

// nameBoxes adds each text still free that is written wholly inside a named box to that box's name. A box that holds
// another box takes none.
func (b *building) nameBoxes() {
	var leaves []*node
	for _, n := range b.nodes {
		holdsAnother := false
		for _, m := range b.nodes {
			holdsAnother = holdsAnother || m != n && m.box.Inside(n.box)
		}
		if n.name != "" && !holdsAnother {
			leaves = append(leaves, n)
		}
	}
	for _, f := range append([]*model.Shape(nil), b.free...) {
		var host *node
		for _, n := range leaves {
			if f.Box.Inside(n.box) && (host == nil || n.box.Area() < host.box.Area()) {
				host = n
			}
		}
		if host != nil {
			was := host.shown
			if was == "" {
				was = host.name
			}
			host.name, host.shown = host.name+" "+pytext.Bare(f.Text), was+"\n"+shown(f.Text)
			host.told[f.ID] = true
			b.removeFree(f)
		}
	}
}

// labelLines gives each text still free to the line its nearest edge is nearest, so that one written beside a line
// counts from the line however long it is. Lines it is about as near to go by its middle, and it is asked about only
// when that does not settle it either.
func (b *building) labelLines() {
	type near struct {
		d float64
		k int
	}
	for _, f := range append([]*model.Shape(nil), b.free...) {
		byMiddle := b.offLine(f)
		byEdge := make([]float64, len(b.edges))
		order := make([]int, len(b.edges))
		least := math.Inf(1)
		for i, e := range b.edges {
			byEdge[i], order[i] = boxToPath(f.Box, pathOf(e.line)), i
			least = math.Min(least, byEdge[i])
		}
		sort.SliceStable(order, func(i, j int) bool {
			p, q := order[i], order[j]
			return byEdge[p] < byEdge[q] || byEdge[p] == byEdge[q] && byMiddle[p] < byMiddle[q]
		})
		tied := 0
		for tied < len(order) && tooClose(byEdge[order[0]], byEdge[order[tied]]) {
			tied++
		}
		first := append([]int(nil), order[:tied]...)
		sort.SliceStable(first, func(i, j int) bool { return byMiddle[first[i]] < byMiddle[first[j]] })
		var nearest []near
		for _, k := range first {
			nearest = append(nearest, near{byMiddle[k], k})
		}
		for _, k := range order[tied:] {
			nearest = append(nearest, near{byEdge[k], k})
		}
		if len(nearest) == 0 || least > labelPx {
			continue
		}
		open := tied > 1 && tooClose(nearest[0].d, nearest[1].d)
		var among []*edge
		for _, x := range nearest[:min(3, len(nearest))] {
			among = append(among, b.edges[x.k])
		}
		text, to := pytext.Bare(f.Text), b.edges[nearest[0].k]
		b.removeFree(f)
		if open {
			given, accepted := b.answerTo("t"+f.ID, []string{f.Text}, len(among), false)
			if given != nil {
				picked := false
				for _, l := range given.labels {
					if l.text != "" {
						to, text, picked = among[l.line], l.text, true
						break
					}
				}
				if !picked {
					b.aside = append(b.aside, f)
					continue
				}
			}
			open = given == nil && !accepted
		}
		if to.label != "" {
			text = to.label + " " + text
		}
		to.label = text
		if open {
			to.labelMark = unsettled
			b.spots = append(b.spots, spot{f.Box, true})
			b.asked++
			var ways []way
			for _, e := range among {
				ways = append(ways, way{labels: []labelled{{f, e}}})
			}
			b.asks = append(b.asks, ask{key: "t" + f.ID, texts: []*model.Shape{f}, lines: among, ways: ways})
		}
	}
}

// Lines counts the lines a flow in box reads: the lines with an end in it, and the strokes of the shapes in it.
func Lines(page *model.Page, box model.Box) int {
	_, links := drawnIn(page, box)
	return len(links)
}

// drawnIn returns the shapes in box and the lines with an end in it, with the strokes and arrowheads shapes draw put
// on the lines, and no line of no length.
func drawnIn(page *model.Page, box model.Box) ([]*model.Shape, []*model.Line) {
	var links []*model.Line
	for i := range page.Lines {
		if ln := &page.Lines[i]; box.Holds(ln.Ends[0]) || box.Holds(ln.Ends[1]) {
			links = append(links, ln)
		}
	}
	var shapes []*model.Shape
	for i := range page.Shapes {
		if s := &page.Shapes[i]; box.Holds(s.Box.Centre()) {
			shapes = append(shapes, s)
		}
	}
	shapes, links = drawnTips(shapes, links)
	return shapes, drawnOut(links)
}

// Build reads the flow inside a box, or returns nil when there is no line there, or no box to draw: none that a line
// reaches or that is left unlinked.
//
// forms are kinds.Mermaid and kinds.Steps, each at most once; none is kinds.Mermaid. answers gives each question's key kinds.Accept or an answer written as
// `name=3 A=2`; the key Every answers every question. others are the ids of shapes another area names: one that
// nothing in this flow reaches is not listed as left over here. hidden are the ids of pictures left out of the
// area's picture: no box is said to carry them.
func Build(page *model.Page, box model.Box, forms []string, answers map[string]string, others, hidden map[string]bool) *Flow {
	b := &building{page: page, answers: answers, others: others, hidden: hidden, nodeOf: map[string]*node{}, refused: map[string]string{}, joined: map[*model.Line]bool{},
		byLine: map[*model.Line]*edge{}, onLine: map[*model.Shape]bool{}}
	in := box.Holds
	tied := map[string]bool{}
	var shapes []*model.Shape
	shapes, b.links = drawnIn(page, box)
	for _, ln := range b.links {
		for _, id := range ln.Connects {
			if id != "" {
				tied[id] = true
			}
		}
	}
	reached := reachedBy(shapes, b.links, tied)
	shapes = b.ownLanes(shapes, reached, in)
	b.makeNodes(shapes, tied)
	if len(b.links) == 0 && len(b.nodes) < 2 {
		return nil
	}
	b.picks = b.numbered()
	if b.redraw(b.picks) {
		b.markOnLine()
		b.name()
		b.nameBoxes()
	} else {
		b.links = b.nets(b.links)
		later := b.makeEdges()
		b.markOnLine()
		b.name()
		for _, p := range later { // asked about once the shapes have their names, so a shape and its name are one candidate
			b.byLine[p.ln].ends[p.k] = b.openEnd(p.ln, p.k, b.byLine[p.ln].ends[1-p.k].n)
		}
		b.nameBoxes()
		b.labelLines()
	}
	b.free = append(b.free, b.aside...)
	var kept []*model.Shape
	for _, f := range b.free {
		if !others[f.ID] {
			kept = append(kept, f)
		}
	}
	b.free = kept
	b.walk()
	if len(b.reached) == 0 && len(b.unlinked) == 0 {
		return nil
	}
	return b.write(forms)
}

// pending is a line's end nothing has settled yet.
type pending struct {
	ln *model.Line
	k  int
}

// makeEdges makes an edge of each line, its ends where the file or the page puts them; a line that runs into another
// goes where that line goes. It returns the ends left open.
func (b *building) makeEdges() []pending {
	var later []pending
	for _, ln := range b.links {
		e := &edge{line: ln}
		for k := 0; k < 2; k++ {
			e.ends[k] = b.endOf(ln, k)
		}
		for k := 0; k < 2; k++ {
			if e.ends[k].open {
				e.ends[k] = end{mark: unsettled}
				later = append(later, pending{ln, k})
			}
		}
		b.edges, b.byLine[ln] = append(b.edges, e), e
	}
	for _, e := range b.edges {
		for k := range e.ends {
			if e.ends[k].joins == nil {
				continue
			}
			other := b.byLine[e.ends[k].joins].ends[k]
			if other.n != nil && other.joins == nil {
				e.ends[k] = end{n: other.n, mark: byPosition}
			} else {
				pt := e.line.Ends[k]
				e.ends[k] = end{mark: unsettled}
				b.spots = append(b.spots, spot{model.Box{X: pt.X - 8, Y: pt.Y - 8, W: 16, H: 16}, false})
			}
		}
	}
	return later
}

// markOnLine marks the free texts that lie on a line. One written over a nameless shape, or beside it and on no
// line, is that shape's name; the others label the nearest line.
func (b *building) markOnLine() {
	for _, f := range b.free {
		least := labelPx
		for i, d := range b.offLine(f) {
			if i == 0 || d < least {
				least = d
			}
		}
		b.onLine[f] = least <= onLinePx
	}
}

// laidHeads returns the texts of the page's layout, behind its own shapes, that may head a lane.
func (b *building) laidHeads() []*head {
	if b.page.Document {
		return nil
	}
	var out []*head
	for i := range b.page.BackdropTexts {
		t := &b.page.BackdropTexts[i]
		out = append(out, &head{box: t.Box, text: t.Text, of: t})
	}
	return out
}

// ownLanes finds the lanes drawn on the page itself: their headers are not boxes of the flow, and the lines that
// part them are not lines of it. The lanes question's answer says which texts head them; with none, they are read from
// the lines along their edges. It returns the shapes that are left.
func (b *building) ownLanes(shapes []*model.Shape, reached map[string]bool, in func(model.Point) bool) []*model.Shape {
	past := [2]float64{math.Inf(1), math.Inf(1)} // by axis: where the flow's own shapes begin
	drawn := false
	for _, s := range shapes {
		if reached[s.ID] {
			c := s.Box.Centre()
			past, drawn = [2]float64{math.Min(past[0], c.Y), math.Min(past[1], c.X)}, true
		}
	}
	if !drawn {
		return shapes
	}
	// a box heads a lane only when a line along an edge of the lane runs on among the flow's shapes: a line of the
	// page, or a rule of the sheet's cells
	parted := func(h *head, axis int) bool {
		if h.extent != nil {
			return ruledOn(b.page.Cells, *h.extent, axis, past[axis])
		}
		lo, hi := from(h.box, axis), from(h.box, axis)+size(h.box, axis)
		for _, ln := range b.links {
			p, q := ln.Ends[0], ln.Ends[1]
			if plain(ln) && math.Abs(along(p, axis)-along(q, axis)) <= samePx &&
				math.Min(math.Abs(along(p, axis)-lo), math.Abs(along(p, axis)-hi)) <= nearPx && math.Max(along(p, 1-axis), along(q, 1-axis)) > past[axis] {
				return true
			}
		}
		return false
	}
	laid := b.laidHeads()
	b.laid = laid
	b.heads = beside(append(append(pageHeads(shapes, reached), cellHeads(b.page.Cells, in)...), laid...), past[1], past[0])
	var mine []*head
	for _, h := range b.heads {
		if !slices.Contains(laid, h) {
			mine = append(mine, h)
		}
	}
	own := b.lanesSaidOr(lanesOf(mine, past[1], past[0], parted), past[1], past[0]) // the layout's are made once the boxes are, from where they stand
	if !b.picked {
		own = slices.DeleteFunc(own, func(l *lane) bool { return slices.Contains(laid, l.by) })
	}
	if len(own) == 0 {
		return shapes
	}
	heading := map[string]bool{}
	for _, l := range own {
		for _, id := range l.ids {
			heading[id] = true
		}
	}
	same := func(p, q model.Box) bool {
		return math.Abs(p.X-q.X) <= samePx && math.Abs(p.Y-q.Y) <= samePx && math.Abs(p.W-q.W) <= samePx && math.Abs(p.H-q.H) <= samePx
	}
	under := map[string]bool{} // a shape with no text laid exactly under a header is part of it, as it is of a box
	for _, s := range shapes {
		for _, h := range shapes {
			if s.Text == "" && heading[h.ID] && h.Text != "" && same(s.Box, h.Box) {
				under[s.ID] = true
			}
		}
	}
	var left []*model.Shape
	for _, s := range shapes {
		switch {
		case heading[s.ID]:
			b.headed = append(b.headed, s)
		case !under[s.ID]:
			left = append(left, s)
		}
	}
	var links []*model.Line
	for _, ln := range b.links {
		if partsLanes(ln, own) {
			b.parting = append(b.parting, ln)
		} else {
			links = append(links, ln)
		}
	}
	for _, l := range own { // a lane runs from line to line where the page draws them along its edges; its header names it
		snap := func(edge float64) float64 {
			to, found := edge, false
			for _, ln := range b.parting {
				v := along(ln.Ends[0], l.axis)
				if math.Abs(v-along(ln.Ends[1], l.axis)) <= samePx && math.Abs(v-edge) <= nearPx && (!found || math.Abs(v-edge) < math.Abs(to-edge)) {
					to, found = v, true
				}
			}
			return to
		}
		l.start, l.end = snap(l.start), snap(l.end)
	}
	b.links, b.bands = links, own
	return left
}

// makeNodes makes the flow's boxes: each shape on its own is one node; a bare text no line is tied to is a free text
// until a line end lands on it. How the file groups shapes is not read.
func (b *building) makeNodes(shapes []*model.Shape, tied map[string]bool) {
	bareText := func(s *model.Shape) bool {
		return s.Kind == model.KindShape && s.FrameOnly && s.Text != "" && !tied[s.ID]
	}
	sameBox := func(p, q model.Box) bool {
		return math.Abs(p.X-q.X) <= samePx && math.Abs(p.Y-q.Y) <= samePx && math.Abs(p.W-q.W) <= samePx && math.Abs(p.H-q.H) <= samePx
	}
	type stack struct {
		box     model.Box
		members []*model.Shape
	}
	var drawn []*model.Shape
	for _, s := range shapes {
		if bareText(s) {
			twice := false // the same text laid exactly over itself is one text
			for _, f := range b.free {
				twice = twice || pytext.Bare(f.Text) == pytext.Bare(s.Text) && sameBox(f.Box, s.Box)
			}
			if !twice {
				b.free = append(b.free, s)
			}
			continue
		}
		drawn = append(drawn, s)
	}
	var twice []*model.Shape
	for _, s := range shapes {
		if bareText(s) {
			free := false
			for _, f := range b.free {
				free = free || f == s
			}
			if !free {
				twice = append(twice, s)
			}
		}
	}
	var stacks []*stack // shapes laid exactly over each other are one node
	for _, s := range drawn {
		var same *stack
		for _, st := range stacks {
			if sameBox(st.box, s.Box) {
				same = st
				break
			}
		}
		if same != nil {
			same.members = append(same.members, s)
		} else {
			stacks = append(stacks, &stack{s.Box, []*model.Shape{s}})
		}
	}
	for _, st := range stacks {
		var words []*model.Shape
		boxes := make([]model.Box, len(st.members))
		n := &node{shape: "", ids: set(), told: set()}
		pictures := true
		for i, m := range st.members {
			boxes[i], n.ids[m.ID] = m.Box, true
			pictures = pictures && m.Kind == model.KindPicture
			if m.Text != "" {
				words = append(words, m)
			}
			if name, ok := shapeNames[m.Geometry]; ok && n.shape == "" {
				n.shape = name
			}
		}
		if n.shape == "" {
			n.shape = "図形"
			if pictures {
				n.shape = "絵"
			}
		}
		sort.SliceStable(words, func(i, j int) bool { return byPlace(words[i].Box, words[j].Box) })
		var names, shows []string
		for _, m := range words {
			names, shows = append(names, pytext.Bare(m.Text)), append(shows, shown(m.Text))
			n.told[m.ID] = true
		}
		n.box, n.name, n.shown = model.Union(boxes), strings.Join(names, ""), strings.Join(shows, " ")
		b.nodes = append(b.nodes, n)
		for _, m := range st.members {
			b.nodeOf[m.ID] = n
		}
	}
	// a nameless thing no free text is written over, lying inside a named box, is drawn as part of that box (the
	// smallest such box), and a line tied to it is tied to that box; a line tied to a branch, a store of data or the
	// like marks a step of its own
	for _, n := range append([]*node(nil), b.nodes...) {
		isTied, written := false, false
		for id := range n.ids {
			isTied = isTied || tied[id]
		}
		for _, f := range append(append([]*model.Shape(nil), b.free...), twice...) {
			written = written || n.box.Holds(f.Box.Centre())
		}
		if n.name != "" || isTied && namedShape(n.shape) || written {
			continue
		}
		var host *node
		for _, h := range b.nodes {
			if h != n && h.name != "" && h.box.Holds(n.box.Centre()) && (host == nil || h.box.Area() < host.box.Area()) {
				host = h
			}
		}
		if host != nil {
			for id := range n.ids {
				host.ids[id], b.nodeOf[id] = true, host
			}
			b.removeNode(n)
		}
	}
}

// walk puts the boxes solid arrows join in the order they are stepped through.
func (b *building) walk() {
	var seq []*edge
	var steps []*node
	b.outOf, b.number, b.reached = map[*node][]*edge{}, map[*node]int{}, map[*node]bool{}
	for _, e := range b.edges {
		for _, x := range e.ends {
			if x.n != nil {
				b.reached[x.n] = true
			}
		}
		if !e.line.Dashed && e.hasArrow() && e.ends[0].n != nil && e.ends[1].n != nil {
			seq = append(seq, e)
			from, to, _, _ := e.run()
			for _, n := range []*node{from, to} {
				if !slices.Contains(steps, n) {
					steps = append(steps, n)
				}
			}
		}
	}
	before := func(p, q *node) bool { return p.box.X < q.box.X || p.box.X == q.box.X && p.box.Y < q.box.Y }
	entered := map[*node]bool{}
	for _, e := range seq {
		from, to, _, _ := e.run()
		b.outOf[from], entered[to] = append(b.outOf[from], e), true
	}
	for _, out := range b.outOf {
		sort.SliceStable(out, func(i, j int) bool {
			_, p, _, _ := out[i].run()
			_, q, _, _ := out[j].run()
			return before(p, q)
		})
	}
	var visit func(n *node)
	visit = func(n *node) {
		if _, ok := b.number[n]; ok {
			return
		}
		b.order = append(b.order, n)
		b.number[n] = len(b.order)
		for _, e := range b.outOf[n] {
			_, to, _, _ := e.run()
			visit(to)
		}
	}
	byPos := append([]*node(nil), steps...)
	sort.SliceStable(byPos, func(i, j int) bool { return before(byPos[i], byPos[j]) })
	for _, n := range byPos {
		if !entered[n] {
			visit(n)
		}
	}
	for _, n := range byPos {
		visit(n)
	}

	var laid []*head
	left, top := 0.0, 0.0
	if len(b.nodes) > 0 && !b.picked {
		left, top = math.Inf(1), math.Inf(1)
		for _, n := range b.nodes {
			left, top = math.Min(left, n.box.Centre().X), math.Min(top, n.box.Centre().Y)
		}
		laid = b.laid
		if laid == nil {
			laid = b.laidHeads()
		}
	}
	made := lanesOf(laid, left, top, nil)
	b.laneHeads = append(b.laneHeads, numbersOf(made, b.heads)...)
	slices.Sort(b.laneHeads)
	b.bands = append(made, b.bands...)
	for _, l := range b.bands { // a lane that others are within is said through them
		holdsOthers := false
		for _, o := range b.bands {
			holdsOthers = holdsOthers || o.within == l
		}
		if !holdsOthers {
			b.inner = append(b.inner, l)
		}
	}
	asked := map[*node]bool{} // what an open question is about is asked there, not again as alone
	for _, a := range b.asks {
		asked[a.node] = true
		for _, t := range a.things {
			asked[t.n] = true
		}
	}
	for _, n := range b.nodes {
		told := len(n.told) > 0
		for id := range n.told {
			told = told && b.others[id]
		}
		if n.name != "" && !b.reached[n] && !told {
			b.unlinked = append(b.unlinked, n)
		}
		elsewhere := true
		for id := range n.ids {
			elsewhere = elsewhere && (b.others[id] || b.hidden[id])
		}
		if elsewhere || told || asked[n] {
			continue
		}
		if n.guess {
			b.guessed = append(b.guessed, n)
		}
		if !b.reached[n] && !b.panel(n) {
			b.alone = append(b.alone, n)
		}
	}
	sort.SliceStable(b.unlinked, func(i, j int) bool { return byPlace(b.unlinked[i].box, b.unlinked[j].box) })
	sort.SliceStable(b.alone, func(i, j int) bool { return byPlace(b.alone[i].box, b.alone[j].box) })
	sort.SliceStable(b.guessed, func(i, j int) bool { return byPlace(b.guessed[i].box, b.guessed[j].box) })
}

// reachedBy returns the ids of the shapes lines reach: those the file ties a line to or, when it ties none, those an
// end of a line with an arrow touches or aims at. A line with no arrow may part lanes, so it reaches nothing by where
// it is drawn.
func reachedBy(shapes []*model.Shape, links []*model.Line, tied map[string]bool) map[string]bool {
	if len(tied) > 0 {
		return tied
	}
	reached := map[string]bool{}
	for _, s := range shapes {
		for _, ln := range links {
			for k := 0; k < 2 && !reached[s.ID] && (ln.Arrow[0] || ln.Arrow[1]); k++ {
				reached[s.ID] = toBox(ln.Ends[k], s.Box) <= nearPx || ahead(ln, k, s.Box) <= reachPx
			}
		}
	}
	return reached
}

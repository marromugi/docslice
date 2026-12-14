package place_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/place"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/write"
)

func TestEveryParagraphIsWrittenShownLooseOrOmittedOnce(t *testing.T) {
	for _, c := range loadCases(t) {
		p := c.put()
		tl := p.Text
		if got := tl.Written + tl.InFigures + tl.InNoArea + tl.Omitted; got != tl.Paragraphs {
			t.Errorf("%s: written %d + in figures %d + in no area %d + omitted %d = %d, not the %d paragraphs", c.Name, tl.Written, tl.InFigures, tl.InNoArea, tl.Omitted, got, tl.Paragraphs)
		}
		seen := map[int]int{}
		count := func(its []*place.Item) {
			for _, it := range its {
				if it.Kind == place.Paragraph {
					seen[it.Source.At]++
				}
				for _, from := range it.From {
					seen[from.Source.At]++
				}
			}
		}
		for _, a := range p.Areas {
			count(a.Items)
		}
		count(p.Loose)
		for at, para := range c.page.Paragraphs {
			want := 1
			if pytext.Squash(para.Text) == "" {
				want = 0
			}
			if seen[at] != want {
				t.Errorf("%s: paragraph %d %q is placed %d times", c.Name, at, para.Text, seen[at])
			}
		}
	}
}

func TestEveryTableAndShapeAndLineLandsOnce(t *testing.T) {
	for _, c := range loadCases(t) {
		p := c.put()
		tables, shapes, lines := 0, 0, 0
		for _, a := range p.Areas {
			for _, it := range a.Items {
				if it.Kind == place.Table {
					tables++
				}
			}
			shapes += a.Shapes + a.Pictures
			lines += a.Links
		}
		for _, it := range p.Loose {
			if it.Kind == place.Table {
				tables++
			}
		}
		for _, l := range p.LooseParts {
			if l.Line != nil {
				lines++
			} else {
				shapes++
			}
		}
		onPage := 0
		for _, s := range c.page.Shapes {
			b := s.Box
			if s.Turned != nil {
				b = *s.Turned
			}
			if c := b.Centre(); !s.FrameOnly && b.W*b.H > 0 && c.X <= 960 && c.Y <= 540 {
				onPage++
			}
		}
		if tables != len(c.page.Tables) || shapes != onPage || lines != len(c.page.Lines) {
			t.Errorf("%s: tables %d of %d, shapes %d of %d, lines %d of %d", c.Name, tables, len(c.page.Tables), shapes, onPage, lines, len(c.page.Lines))
		}
	}
}

func TestEveryAcceptedAnswerIsSettledOrNotApplied(t *testing.T) {
	for _, c := range loadCases(t) {
		p := c.put()
		for _, id := range p.Settled {
			if _, ok := c.answers.Get(id); !ok {
				t.Errorf("%s: %s is settled with no answer to it", c.Name, id)
			}
		}
		for _, id := range p.AnswersNotApplied {
			if _, ok := c.answers.Get(id); !ok {
				t.Errorf("%s: %s is not applied, and was not answered", c.Name, id)
			}
		}
		open := map[string]bool{}
		for _, d := range p.Doubts {
			if open[d.ID] {
				t.Errorf("%s: doubt %s is listed twice", c.Name, d.ID)
			}
			open[d.ID] = true
		}
		for _, id := range c.answers.Keys {
			settled, stale := slices.Contains(p.Settled, id), slices.Contains(p.AnswersNotApplied, id)
			if c.answers.Accepted(id) && !settled && !stale {
				t.Errorf("%s: accepted %s is neither settled nor not applied", c.Name, id)
			}
			if settled && open[id] {
				t.Errorf("%s: %s is settled and still open", c.Name, id)
			}
			if settled && stale {
				t.Errorf("%s: %s is settled and not applied", c.Name, id)
			}
		}
	}
}

func TestMarkdownIsItsBlocksInOrder(t *testing.T) {
	for _, c := range loadCases(t) {
		p := c.put()
		var texts []string
		for _, b := range write.Blocks(p) {
			if b.Markdown == "" || strings.HasPrefix(b.Markdown, "\n") || strings.HasSuffix(b.Markdown, "\n") {
				t.Errorf("%s: block %s is %q", c.Name, b.Key, b.Markdown)
			}
			texts = append(texts, b.Markdown)
		}
		if got, want := write.Markdown(p), strings.Join(texts, "\n\n")+"\n"; got != want {
			t.Errorf("%s: markdown %q, blocks %q", c.Name, got, want)
		}
		if len(write.NotFound(p, write.Markdown(p))) != p.Text.NotFound {
			t.Errorf("%s: %d not found, tally says %d", c.Name, len(write.NotFound(p, write.Markdown(p))), p.Text.NotFound)
		}
	}
}

func onePage() *model.Page {
	return &model.Page{Number: 1, Width: 960, Height: 540,
		Paragraphs: []model.Paragraph{{Frame: model.Box{X: 10, Y: 10, W: 100, H: 20}, Text: "どこにもない"}}}
}

func answers(t *testing.T, s string) doubt.Answers {
	t.Helper()
	a, err := doubt.ParseAnswers([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// docslice#8: an answer that sends what is loose into an area another answer takes away is not applied, and what
// is loose stays loose, and is asked about.
func TestLooseSentIntoAGoneAreaStaysLooseAndIsNotApplied(t *testing.T) {
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "L7", To: "L7", Ranged: true, Kind: "text"}, {From: "K7", To: "K7", Ranged: true, Kind: "text"}}}
	for _, gone := range []string{`"empty-2": {"choice": "drop"}`, `"overlap-1-2": {"choice": "merge"}`, `"para-1-2": {"choice": "merge"}`, `"across-1-2": {"choice": "merge"}`} {
		p := place.Put(onePage(), nil, hint, answers(t, `{"loose": {"choice": "into", "area": 2}, `+gone+`}`), nil)
		p.Close(write.NotFound(p, write.Markdown(p)))
		if len(p.Areas) != 1 {
			t.Errorf("%s: areas = %d, want the one left", gone, len(p.Areas))
		}
		if len(p.Loose) != 1 || p.Loose[0].Text != "どこにもない" {
			t.Errorf("%s: loose = %v", gone, p.Loose)
		}
		if !slices.ContainsFunc(p.Doubts, func(d doubt.Doubt) bool { return d.ID == "loose" }) {
			t.Errorf("%s: doubts = %v, want loose open", gone, p.Doubts)
		}
		if !slices.Equal(p.AnswersNotApplied, []string{"loose"}) {
			t.Errorf("%s: answers not applied = %v, want [loose]", gone, p.AnswersNotApplied)
		}
		if p.Text.InNoArea != 1 || !strings.Contains(write.Markdown(p), "どこにもない") {
			t.Errorf("%s: tally %+v, markdown %q", gone, p.Text, write.Markdown(p))
		}
	}
}

func TestNotFoundListsWhatTheTextLacks(t *testing.T) {
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "text"}}}
	pg := onePage()
	pg.Tables = []model.Table{{Box: model.Box{X: 300, Y: 300, W: 100, H: 40}, Rows: [][]string{{"表の字", "a | b"}, {"", "x\ny"}}}}
	p := place.Put(pg, nil, hint, doubt.Answers{}, nil)
	if got := write.NotFound(p, write.Markdown(p)); len(got) != 0 {
		t.Fatalf("not found in its own markdown: %v", got)
	}
	got := write.NotFound(p, "どこにも ない\n| a／b |")
	if len(got) != 2 || got[0].Text != "表の字" || got[1].Text != "x\ny" || got[0].Box != pg.Tables[0].Box {
		t.Fatalf("got %v", got)
	}
	p.Close(got)
	d := p.Doubts[len(p.Doubts)-1]
	if d.ID != "missing" || len(d.Boxes) != 2 || p.Text.NotFound != 2 {
		t.Errorf("doubt %+v, tally %+v", d, p.Text)
	}
}

// docslice#10: a flow area that holds part of a line, and not the shape the line is tied to, has no box to draw. Its
// kind and what it holds do not agree.
func TestAFlowAreaWithALineButNoShapeIsNoFlow(t *testing.T) {
	pg := &model.Page{Number: 1, Width: 300, Height: 200,
		Shapes: []model.Shape{{ID: "s", Box: model.Box{X: 100, W: 40, H: 20}, Kind: model.KindShape, Text: "申請"}},
		Lines:  []model.Line{{ID: "l", Box: model.Box{X: 50, Y: 10, W: 70, H: 90}, Ends: [2]model.Point{{X: 50, Y: 100}, {X: 120, Y: 10}}, Connects: [2]string{"", "s"}, Arrow: [2]bool{false, true}}}}
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A3", To: "L8", Ranged: true, Kind: "flow"}}}
	p := place.Put(pg, nil, hint, doubt.Answers{}, nil)
	if p.Areas[0].Flow != nil {
		t.Errorf("read a flow: %+v", p.Areas[0].Flow)
	}
	if !slices.ContainsFunc(p.Doubts, func(d doubt.Doubt) bool { return d.ID == "kind-1" && d.What == "種類と中身が合わない" }) {
		t.Errorf("doubts = %v", p.Doubts)
	}
}

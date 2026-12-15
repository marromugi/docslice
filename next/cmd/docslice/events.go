package main

import (
	"sort"

	"github.com/marromugi/docslice/internal/events"
	"github.com/marromugi/docslice/internal/steps"
	"github.com/marromugi/docslice/internal/work"
)

// The fields each line of WORK/events.jsonl carries beside the common ones: the results the commands print, without
// a doubt's text, Markdown, or what a person wrote as feedback (#53). A failed run's error is the text it prints on
// stderr, which can quote an answer typed on the command line.

// logged returns the log of a command whose runs are recorded, and nil for any other or for a run given no work folder.
func logged(a args) *events.Log {
	cmd := a.command
	switch a.command {
	case "grid", "build", "document", "answer":
	case "arrange":
		if what := a.said["what"]; what == "list" || what == "apply" {
			cmd += " " + what
		} else {
			return nil
		}
	default:
		return nil
	}
	folder := a.said["work"]
	if folder == "" {
		return nil
	}
	return events.For(work.Folder(folder), cmd)
}

// list writes no list as [], not null.
func list[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

type started struct {
	Pages   []int `json:"pages"`
	LeftOut []int `json:"left_out"`
}

func startedOn(c steps.Chosen) started { return started{list(c.Pages), list(c.LeftOut)} }

type gridPage struct {
	Page      int      `json:"page"`
	Files     []string `json:"files"`
	ChartOnly bool     `json:"chart_only"`
	Sheet     bool     `json:"sheet"`
	Name      string   `json:"name"`
	Hidden    bool     `json:"hidden"`
}

func gridPageOf(p steps.GridPage) gridPage {
	return gridPage{p.Number, list(p.Files), p.ChartOnly, p.Sheet, p.Name, p.Hidden}
}

type openDoubt struct {
	ID     string `json:"id"`
	Areas  []int  `json:"areas"`
	Within int    `json:"within"` // of a question of a flow: the flow's area
}

type report struct {
	Areas             int         `json:"areas"`
	Doubts            []openDoubt `json:"doubts"` // the doubts left open
	Settled           []string    `json:"settled"`
	AnswersNotApplied []string    `json:"answers_not_applied"`
	Refused           []string    `json:"refused"` // ids of the doubts whose answer was refused
}

type builtPage struct {
	Page       int     `json:"page"`
	ChartOnly  bool    `json:"chart_only"`
	ChartDrawn bool    `json:"chart_drawn"`
	NoAreas    bool    `json:"no_areas"`
	Report     *report `json:"report"`
}

func builtPageOf(p steps.BuiltPage) builtPage {
	b := builtPage{Page: p.Number, ChartOnly: p.ChartOnly, ChartDrawn: p.ChartDrawn, NoAreas: p.NoAreas}
	if r := p.Report; r != nil {
		refused := make([]string, 0, len(r.Refusals))
		for id := range r.Refusals {
			refused = append(refused, id)
		}
		sort.Strings(refused)
		doubts := make([]openDoubt, len(r.Doubts))
		for i, d := range r.Doubts {
			doubts[i] = openDoubt{d.ID, list(d.Areas), d.Within}
		}
		b.Report = &report{r.Areas, doubts, list(r.Settled), list(r.AnswersNotApplied), refused}
	}
	return b
}

type count struct {
	What string `json:"what"`
	N    int    `json:"n"`
}

type documentFacts struct {
	Pages      int     `json:"pages"`
	NotBuilt   []int   `json:"not_built"`
	LeftOut    []int   `json:"left_out"`
	Doubts     int     `json:"doubts"`
	DoubtPages int     `json:"doubt_pages"`
	Flows      int     `json:"flows"`
	Text       []count `json:"text"`
}

func documentOf(d *steps.Document) documentFacts {
	text := make([]count, len(d.Text))
	for i, c := range d.Text {
		text[i] = count{c.What, c.N}
	}
	return documentFacts{d.Pages, list(d.NotBuilt), list(d.LeftOut), d.Doubts, d.DoubtPages, d.Flows, text}
}

type answered struct {
	Page    int      `json:"page"`
	Doubts  []string `json:"doubts"`
	Settled []string `json:"settled"`
}

func answeredOf(a *steps.Answered) answered {
	return answered{a.Page, list(a.Doubts), list(a.Settled)}
}

type noted struct {
	Page    int    `json:"page"`
	Doubt   string `json:"doubt"`
	Picture string `json:"picture"`
}

type onFlow struct {
	Page    int    `json:"page"`
	Area    int    `json:"area"`
	Picture string `json:"picture"`
}

type box struct {
	Letter  string     `json:"letter"`
	Box     [4]float64 `json:"box"` // x, y, width, height
	Kind    string     `json:"kind"`
	Range   string     `json:"range"`
	Parts   []int      `json:"parts"`
	Over    []int      `json:"over"`
	As      string     `json:"as"`
	ToBox   string     `json:"to_box"`
	ToArea  int        `json:"to_area"`
	ToRange *string    `json:"to_range"`
}

type onAreas struct {
	Page    int    `json:"page"`
	Ordered bool   `json:"ordered"`
	Picture string `json:"picture"`
	Boxes   []box  `json:"boxes"`
}

type taken struct {
	Document documentFacts `json:"document"`
	Replies  int           `json:"replies"`
	Answers  int           `json:"answers"`
	LeftOpen int           `json:"left_open"`
	Refused  int           `json:"refused"` // how many; why each was refused can quote what was written
	Noted    []noted       `json:"noted"`
	OnFlows  []onFlow      `json:"on_flows"`
	OnAreas  []onAreas     `json:"on_areas"`
}

func takenOf(t *steps.Taken) taken {
	out := taken{Document: documentOf(t.Document), Replies: t.Replies, Answers: t.Answers, LeftOpen: t.LeftOpen, Refused: len(t.Refused),
		Noted: make([]noted, len(t.Noted)), OnFlows: make([]onFlow, len(t.OnFlows)), OnAreas: make([]onAreas, len(t.OnAreas))}
	for i, n := range t.Noted {
		out.Noted[i] = noted{n.Page, n.Doubt, n.Picture}
	}
	for i, f := range t.OnFlows {
		out.OnFlows[i] = onFlow{f.Page, f.Area, f.Picture}
	}
	for i, k := range t.OnAreas {
		boxes := make([]box, len(k.Boxes))
		for j, b := range k.Boxes {
			boxes[j] = box{b.Letter, [4]float64{b.Box.X, b.Box.Y, b.Box.W, b.Box.H}, b.Kind, b.Range, list(b.Parts), list(b.Over), b.As, b.ToBox, b.ToArea, b.ToRange}
		}
		out.OnAreas[i] = onAreas{k.Page, k.Ordered, k.Picture, boxes}
	}
	return out
}

func listingOf(l *steps.Listing) listing { return listing{l.Pieces, l.Pages, l.Path} }

type listing struct {
	Pieces int    `json:"pieces"`
	Pages  int    `json:"pages"`
	Path   string `json:"path"`
}

type arranged struct {
	Pieces             int      `json:"pieces"`
	Placed             int      `json:"placed"`
	Omitted            []string `json:"omitted"`
	NotInTheOutline    []string `json:"not_in_the_outline"`
	HeadingsAdded      int      `json:"headings_added"`
	HeadingsFromPieces int      `json:"headings_from_pieces"`
	PiecesChanged      []string `json:"pieces_changed"`
	Problems           []string `json:"problems"`
	Moved              int      `json:"moved"`
	Shaped             []string `json:"shaped,omitempty"`          // with the next, only of a run that read a shape
	ShapesNotUsed      []string `json:"shapes_not_used,omitempty"` // the pieces; why each was not used can quote the document
}

func arrangedOf(r *steps.Arranged) arranged {
	notUsed := make([]string, len(r.ShapesNotUsed))
	for i, n := range r.ShapesNotUsed {
		notUsed[i] = n.Piece
	}
	return arranged{r.Pieces, r.Placed, list(r.Omitted), list(r.NotInTheOutline), r.HeadingsAdded, r.HeadingsFromPieces, list(r.PiecesChanged), list(r.Problems), r.Moved, r.Shaped, notUsed}
}

type failure struct {
	Error string `json:"error"`
}

type onPages struct {
	Pages []int `json:"pages"`
}

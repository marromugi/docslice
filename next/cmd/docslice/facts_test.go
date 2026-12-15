package main

import (
	"encoding/json"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/steps"
)

// Each field of a result goes to its own field of the line, and what a person or the file wrote stays out.
func TestFactsOfEachResult(t *testing.T) {
	to := "B2:C3"
	document := &steps.Document{Pages: 1, NotBuilt: []int{2}, LeftOut: []int{3}, Doubts: 4, DoubtPages: 5, Flows: 6,
		Text: []steps.Count{{What: "cells", N: 7}}}
	const documentSaid = `{"pages":1,"not_built":[2],"left_out":[3],"doubts":4,"doubt_pages":5,"flows":6,"text":[{"what":"cells","n":7}]}`
	for _, c := range []struct {
		name string
		got  any
		want string
	}{
		{"start", startedOn(steps.Chosen{Pages: []int{1, 3}, LeftOut: []int{2}}), `{"pages":[1,3],"left_out":[2]}`},
		{"grid page", gridPageOf(steps.GridPage{Number: 2, Files: []string{"grid.png"}, ChartOnly: true, Sheet: true, Name: "Data", Hidden: true}),
			`{"page":2,"files":["grid.png"],"chart_only":true,"sheet":true,"name":"Data","hidden":true}`},
		{"grid page, nothing kept", gridPageOf(steps.GridPage{Number: 3}), `{"page":3,"files":[],"chart_only":false,"sheet":false,"name":"","hidden":false}`},
		{"build page", builtPageOf(steps.BuiltPage{Number: 4, Report: &steps.Report{Areas: 2,
			Doubts:            []doubt.Doubt{{ID: "flow-3-q1", What: "線の先が分からない", Areas: []int{3}, Within: 3}, {ID: "loose-4", What: "どの領域にも入らない文字"}},
			Settled:           []string{"kind-2"},
			AnswersNotApplied: []string{"grid-1"},
			Refusals:          map[string]string{"overlap-5": "'x' is not slot=value", "kind-1": "no"}}}),
			`{"page":4,"chart_only":false,"chart_drawn":false,"no_areas":false,"report":{"areas":2,"doubts":[{"id":"flow-3-q1","areas":[3],"within":3},{"id":"loose-4","areas":[],"within":0}],"settled":["kind-2"],"answers_not_applied":["grid-1"],"refused":["kind-1","overlap-5"]}}`},
		{"build page, a chart", builtPageOf(steps.BuiltPage{Number: 5, ChartOnly: true}), `{"page":5,"chart_only":true,"chart_drawn":false,"no_areas":false,"report":null}`},
		{"build page, a chart drawn", builtPageOf(steps.BuiltPage{Number: 5, ChartOnly: true, ChartDrawn: true}), `{"page":5,"chart_only":true,"chart_drawn":true,"no_areas":false,"report":null}`},
		{"build page, no areas", builtPageOf(steps.BuiltPage{Number: 6, NoAreas: true}), `{"page":6,"chart_only":false,"chart_drawn":false,"no_areas":true,"report":null}`},
		{"document", documentOf(document), documentSaid},
		{"answer", answeredOf(&steps.Answered{Page: 7, Doubts: []string{"a"}, Settled: []string{"b"}}), `{"page":7,"doubts":["a"],"settled":["b"]}`},
		{"answer --from", takenOf(&steps.Taken{Document: document, Replies: 8, Answers: 9, LeftOpen: 10, Refused: []string{"p1 x: 'secret' is not an answer"},
			Noted:   []steps.Noted{{Page: 1, Doubt: "loose-4", Picture: "w/p1/doubt_loose-4.png", Said: "secret"}},
			OnFlows: []steps.OnFlow{{Page: 1, Area: 3, Said: "secret", Picture: "w/p1/area_3.png"}},
			OnAreas: []steps.Drawn{{Page: 2, Said: "secret", Ordered: true, Picture: "p2/drawn.png", Boxes: []steps.Box{
				{Letter: "A", Kind: "table", Said: "secret", Box: model.Box{X: 1, Y: 2, W: 3, H: 4}, Range: "A1:B2", Parts: []int{1}, Over: []int{2}, As: "same", ToBox: "B", ToArea: 5, ToRange: &to}}}}}),
			`{"document":` + documentSaid + `,"replies":8,"answers":9,"left_open":10,"refused":1,"noted":[{"page":1,"doubt":"loose-4","picture":"w/p1/doubt_loose-4.png"}],` +
				`"on_flows":[{"page":1,"area":3,"picture":"w/p1/area_3.png"}],"on_areas":[{"page":2,"ordered":true,"picture":"p2/drawn.png","boxes":[` +
				`{"letter":"A","box":[1,2,3,4],"kind":"table","range":"A1:B2","parts":[1],"over":[2],"as":"same","to_box":"B","to_area":5,"to_range":"B2:C3"}]}]}`},
		{"arrange list", listingOf(&steps.Listing{Pieces: 11, Pages: 12, Path: "w/blocks.md"}), `{"pieces":11,"pages":12,"path":"w/blocks.md"}`},
		{"arrange apply", arrangedOf(&steps.Arranged{Pieces: 13, Placed: 14, Omitted: []string{"p1-1"}, NotInTheOutline: []string{"p1-2"}, HeadingsAdded: 15, HeadingsFromPieces: 16,
			PiecesChanged: []string{"p1-3"}, Problems: []string{"entry 1: no piece p9-9"}, Moved: 17}),
			`{"pieces":13,"placed":14,"omitted":["p1-1"],"not_in_the_outline":["p1-2"],"headings_added":15,"headings_from_pieces":16,"pieces_changed":["p1-3"],"problems":["entry 1: no piece p9-9"],"moved":17}`},
		{"arrange apply that read shapes", arrangedOf(&steps.Arranged{Shaped: []string{"p1-2"}, ShapesNotUsed: []steps.ShapeNotUsed{{Piece: "p1-3", Why: `text that is not the area's as it is: "秘密"`}}}),
			`{"pieces":0,"placed":0,"omitted":[],"not_in_the_outline":[],"headings_added":0,"headings_from_pieces":0,"pieces_changed":[],"problems":[],"moved":0,"shaped":["p1-2"],"shapes_not_used":["p1-3"]}`},
	} {
		data, err := json.Marshal(c.got)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, data, c.want)
		}
	}
}

package doubt

import (
	"fmt"
	"strings"

	"github.com/marromugi/docslice/internal/flow"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
)

// ReadFlow reads the flow of area n inside a box, with the answers given to it, and returns the flow (nil when
// flow.Build reads none) and its doubts. The keys of the answers it used go into applied, and why each answer
// that could not be read was refused into refused.
func ReadFlow(page *model.Page, n int, box model.Box, forms []string, answers Answers, others, hidden map[string]bool,
	applied map[string]bool, refused map[string]string) (*flow.Flow, []Doubt) {
	whole := fmt.Sprintf("flow-%d", n)
	mine := whole + "-"
	given := map[string]string{}
	for _, key := range answers.Keys {
		if v, _ := answers.Get(key); strings.HasPrefix(key, mine) {
			switch {
			case v.Choice == kinds.Accept:
				given[key[len(mine):]] = kinds.Accept
			case v.Choice == kinds.Set && v.Value != "":
				given[key[len(mine):]] = v.Value
			}
		}
	}
	said, _ := answers.Get(whole) // accept: what is left over stays as it is; all: every question of the flow too
	settled := said.Choice == kinds.Accept || said.Choice == kinds.AcceptAll
	if settled {
		applied[whole] = true
	}
	if said.Choice == kinds.AcceptAll {
		given[flow.Every] = kinds.Accept
	}
	f := flow.Build(page, box, forms, given, others, hidden)
	if f == nil {
		return nil, nil
	}
	var doubts []Doubt
	for i := range f.Asks {
		q := &f.Asks[i]
		doubts = append(doubts, Doubt{ID: mine + q.Key, What: q.Question, Boxes: []model.Box{q.Box}, Within: n, Ask: q})
	}
	if f.OtherUnsettled > 0 && !settled {
		doubts = append(doubts, Doubt{ID: whole, What: "橙の枠の所は、フロー図のどこにつながるか決めきれませんでした。どうしますか", Areas: []int{n}, Boxes: f.OtherBoxes,
			More: pyjson.Object{{Key: "count", Value: f.OtherUnsettled}}})
	}
	if boxes := append(append([]model.Box(nil), f.Alone...), f.Guessed...); len(boxes) > 0 {
		doubts = append(doubts, Doubt{ID: fmt.Sprintf("link-%d", n), What: "橙の枠の所は、フロー図の中にあるが線でつながっていない図形か、線の先の文字を箱にしたものです", Areas: []int{n}, Boxes: boxes,
			More: pyjson.Object{{Key: "alone", Value: len(f.Alone)}, {Key: "guessed", Value: len(f.Guessed)}}})
	}
	for _, k := range f.Applied {
		applied[mine+k] = true
	}
	for k, why := range f.Refused {
		refused[mine+k] = why
	}
	return f, doubts
}

// NoFlow says why an area said to be a flow reads as none, given how many lines it holds: it has no line, or no box
// its lines reach.
func NoFlow(lines int) string {
	if lines == 0 {
		return "線がありません"
	}
	return "線の届く箱がありません"
}

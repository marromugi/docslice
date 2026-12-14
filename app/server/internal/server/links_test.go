package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

const linksFeedback = "/api/documents/1/feedback"

// cut has build leave page with areas of these numbers and places; one with no place is written null.
func (a feedbackApp) cut(t *testing.T, page int, areas map[int]string) {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(workFixture(t, "sheet.json"), &report); err != nil {
		t.Fatal(err)
	}
	like := report["areas"].([]any)[0].(map[string]any)
	list := []any{}
	for n, place := range areas {
		one := map[string]any{}
		for k, v := range like {
			one[k] = v
		}
		one["n"], one["box"] = n, json.RawMessage(place)
		list = append(list, one)
	}
	report["areas"], report["doubts"] = list, []any{}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	a.reports(t, page, data)
}

func (a feedbackApp) reports(t *testing.T, page int, data []byte) {
	t.Helper()
	dir := filepath.Join(a.doc.Work, fmt.Sprintf("p%d", page))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "doubts.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// link puts two boxes over page in the draft, the second linked to to.
func (a feedbackApp) link(t *testing.T, page int, to, said string) {
	t.Helper()
	body := fmt.Sprintf(`{"page":%d,"boxes":[{"kind":"text","at":[0,0,1,1],"said":%q},{"kind":"note","at":[0,0,0.5,1],"said":"","as":"on","to":%s}]}`, page, said, to)
	if w := call(t, a.h, "POST", host, "/"+token+linksFeedback, body); w.Code >= 300 {
		t.Fatal(w.Code, w.Body)
	}
}

func (a feedbackApp) sends(t *testing.T) {
	t.Helper()
	answer(t, a.h, "POST", linksFeedback+"/send", "", http.StatusCreated)
}

// held checks that sending is refused with exactly why.
func (a feedbackApp) held(t *testing.T, why string) {
	t.Helper()
	if w := call(t, a.h, "POST", host, "/"+token+linksFeedback+"/send", ""); w.Code != http.StatusConflict || w.Body.String() != why+"\n" {
		t.Errorf("send: %d %s; want 409 %s", w.Code, w.Body, why)
	}
}

func TestALinkToAnAreaThePageNoLongerHasIsNotSent(t *testing.T) {
	a := newFeedbackApp(t)
	gone := func(page, area int) string {
		return fmt.Sprintf("on page %d, box B is linked to area %d, which the page no longer has. Reload the page to see its areas as they are, then link it to something else, or take the link or the box out, and send again", page, area)
	}
	a.link(t, 3, "99", "") // not in WORK, so nothing to hold it to; the pages after it are held to theirs
	a.link(t, 2, "99", "") // not built
	if err := os.Mkdir(filepath.Join(a.doc.Work, "p2"), 0o700); err != nil {
		t.Fatal(err)
	}
	a.link(t, 4, `"A"`, "")
	a.cut(t, 1, map[int]string{1: "[0,0,10,10]", 2: "[20,0,10,10]", 4: "null"})
	a.link(t, 1, "3", "")
	a.held(t, gone(1, 3))
	if _, err := os.Stat(filepath.Join(a.doc.Work, "sent")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file was written for a send that was refused: %v", err)
	}
	a.reports(t, 1, workFixture(t, "chart.json")) // a sheet that is a chart and nothing else has no areas
	a.held(t, gone(1, 3))
	a.reports(t, 1, nil) // as while build writes it
	a.held(t, "page 1 could not be read from the WORK folder; if build is running, send again once it is done")

	a.cut(t, 1, map[int]string{1: "[0,0,10,10]", 2: "[20,0,10,10]", 4: "null"})
	a.link(t, 1, "4", "") // an area with no place on the page, which the CLI takes
	a.sends(t)
}

// A box sent again keeps the number of the area it is linked to, and areas cut again can give that number to another.
func TestALinkSentAgainIsToTheAreaItWasSentFor(t *testing.T) {
	const left, middle, right = "[0,0,10,10]", "[20,0,10,10]", "[40,0,10,10]"
	a := newFeedbackApp(t)
	a.cut(t, 1, map[int]string{1: left, 2: middle, 3: right})
	a.link(t, 1, "2", "first")
	a.sends(t)

	a.cut(t, 1, map[int]string{1: left, 2: "[18,0,14,10]", 3: right}) // cut a little wider
	a.link(t, 1, "2", "second")
	a.sends(t)

	a.cut(t, 1, map[int]string{1: left, 2: right, 3: middle, 4: "[0,0,50,10]"})
	a.link(t, 1, "2", "third")
	a.held(t, "the areas of page 1 were cut again since box B was sent, and area 3 is now where area 2 was. Reload the page to see them, then link the box to area 3, or take the link or the box out, and send again")
	a.cut(t, 1, map[int]string{1: left, 2: right})
	a.held(t, "the areas of page 1 were cut again since box B was sent, and none is now where area 2 was. Reload the page to see them, then link the box to something else, or take the link or the box out, and send again")

	a.link(t, 1, "1", "third") // linked anew, to an area as it is now
	a.sends(t)
	a.cut(t, 1, map[int]string{1: right, 2: left})
	a.link(t, 1, "2", "fourth") // the area box B was linked to before has no say any more
	a.sends(t)
}

func TestALinkSentBeforePlacesWereKeptIsHeldToTheNumberOnly(t *testing.T) {
	a := newFeedbackApp(t)
	a.cut(t, 1, map[int]string{1: "[0,0,10,10]", 2: "[20,0,10,10]"})
	a.link(t, 1, "2", "first")
	a.sends(t)
	places := filepath.Join(a.doc.Work, "sent", "areas-1.json")
	a.cut(t, 1, map[int]string{2: "[0,0,10,10]", 1: "[20,0,10,10]"})
	a.link(t, 1, "2", "second")
	if err := os.WriteFile(places, []byte("not JSON"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.sends(t)
	if err := os.Remove(filepath.Join(a.doc.Work, "sent", "areas-2.json")); err != nil {
		t.Fatal(err)
	}
	a.cut(t, 1, map[int]string{1: "[0,0,10,10]", 2: "[20,0,10,10]"})
	a.link(t, 1, "2", "third")
	a.sends(t)
}

// A box is still the one sent after it was moved or rewritten, or one before it was taken out; one drawn since is not.
func TestACarriedLinkIsKnownWhateverElseChangedOfItsBox(t *testing.T) {
	const left, right = "[0,0,10,10]", "[40,0,10,10]"
	plain, linked := `{"kind":"text","at":[0,0,1,1],"said":""}`, func(at, said string, to int) string {
		return fmt.Sprintf(`{"kind":"note","at":%s,"said":%q,"as":"on","to":%d}`, at, said, to)
	}
	was := linked("[0,0,0.5,1]", "", 2)
	for _, c := range []struct {
		name, boxes, box string // box is the one held; "" when all are sent
	}{
		{"moved", plain + "," + linked("[0.4,0.4,0.1,0.1]", "", 2), "B"},
		{"rewritten", plain + "," + linked("[0,0,0.5,1]", "x", 2), "B"},
		{"after one taken out", linked("[0.4,0.4,0.1,0.1]", "", 2), "A"},
		{"drawn since", plain + "," + linked("[0,0,0.5,1]", "", 1) + "," + linked("[0,0,0.2,1]", "", 2), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newFeedbackApp(t)
			over := func(boxes string) {
				answer(t, a.h, "POST", linksFeedback, `{"page":1,"boxes":[`+boxes+`]}`, http.StatusCreated)
			}
			a.cut(t, 1, map[int]string{1: left, 2: right})
			over(plain + "," + was)
			a.sends(t)
			a.cut(t, 1, map[int]string{1: right, 2: left})
			over(c.boxes)
			if c.box == "" {
				a.sends(t)
				return
			}
			a.held(t, fmt.Sprintf("the areas of page 1 were cut again since box %s was sent, and area 1 is now where area 2 was. Reload the page to see them, then link the box to area 1, or take the link or the box out, and send again", c.box))
		})
	}
}

package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/clitest"
	"github.com/marromugi/docslice/app/internal/reply"
	"github.com/marromugi/docslice/app/internal/work"
)

const linksFeedback = "/api/documents/1/feedback"

type place = [4]float64

// areaCut is an area as build leaves it; Box nil for one with no place on the page.
type areaCut struct {
	N    int    `json:"n"`
	Kind string `json:"kind"`
	Box  *place `json:"box"`
}

// texts are text areas at places, numbered from 1.
func texts(places ...place) []areaCut {
	areas := make([]areaCut, len(places))
	for i, p := range places {
		areas[i] = areaCut{i + 1, "text", &p}
	}
	return areas
}

// cut has build leave page with areas.
func (a feedbackApp) cut(t *testing.T, page int, areas []areaCut) {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(workFixture(t, "sheet.json"), &report); err != nil {
		t.Fatal(err)
	}
	like := report["areas"].([]any)[0].(map[string]any)
	list := []any{}
	for _, area := range areas {
		one := map[string]any{}
		for k, v := range like {
			one[k] = v
		}
		one["n"], one["kind"], one["box"] = area.N, area.Kind, area.Box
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

// Boxes as the screen puts them: one linked to nothing, one linked to to, and one linked to area n, kept as it was.
func plainBox(said string) string {
	return fmt.Sprintf(`{"kind":"text","at":[0,0,1,1],"said":%q}`, said)
}

func linkedBox(said, to string) string {
	return fmt.Sprintf(`{"kind":"note","at":[0,0,0.5,1],"said":%q,"as":"on","to":%s}`, said, to)
}

func boxOnArea(said string, n int, kind string, at place) string {
	area, _ := json.Marshal(reply.Area{Kind: kind, Box: at})
	return strings.TrimSuffix(linkedBox(said, fmt.Sprint(n)), "}") + `,"toArea":` + string(area) + "}"
}

// puts has the draft hold boxes over page.
func (a feedbackApp) puts(t *testing.T, page int, boxes ...string) {
	t.Helper()
	body := fmt.Sprintf(`{"page":%d,"boxes":[%s]}`, page, strings.Join(boxes, ","))
	if w := call(t, a.h, "POST", host, "/"+token+linksFeedback, body); w.Code >= 300 {
		t.Fatal(w.Code, w.Body, body)
	}
}

// sends sends the draft, and returns what the file for the CLI says each box is linked to, by what is said of the box.
func (a feedbackApp) sends(t *testing.T) map[string]string {
	t.Helper()
	sent := answer(t, a.h, "POST", linksFeedback+"/send", "", http.StatusCreated)
	return linksIn(t, sent["send"].(map[string]any)["file"].(string))
}

func linksIn(t *testing.T, file string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "toArea") {
		t.Errorf("the app's own toArea is in the CLI's file:\n%s", data)
	}
	var replies []struct {
		Boxes []struct {
			Said string
			To   json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &replies); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{}
	for _, r := range replies {
		for _, b := range r.Boxes {
			links[b.Said] = string(b.To)
		}
	}
	return links
}

func linksAre(t *testing.T, got, want map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the file links %v, want %v", got, want)
	}
}

// held checks that sending is refused with exactly why.
func (a feedbackApp) held(t *testing.T, why string) {
	t.Helper()
	if w := call(t, a.h, "POST", host, "/"+token+linksFeedback+"/send", ""); w.Code != http.StatusConflict || w.Body.String() != why+"\n" {
		t.Errorf("send: %d %s; want 409 %s", w.Code, w.Body, why)
	}
}

// The areas that fit what a box was linked to, held to the same cases as the screen's linkedArea.
func TestAreasAt(t *testing.T) {
	data, err := os.ReadFile("testdata/links.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Does  string
		Areas []areaCut
		Was   areaCut
		Fit   []int
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
		t.Fatal(len(cases), err)
	}
	for _, c := range cases {
		areas := make([]work.Area, len(c.Areas))
		for i, a := range c.Areas {
			areas[i] = work.Area{N: a.N, Kind: a.Kind, Box: a.Box}
		}
		if got := areasAt(areas, reply.Area{Kind: c.Was.Kind, Box: *c.Was.Box}, c.Was.N); fmt.Sprint(got) != fmt.Sprint(c.Fit) {
			t.Errorf("%s: %v fit, want %v", c.Does, got, c.Fit)
		}
	}
}

// A link from before the app kept what area it was to has its number only.
func TestALinkByNumberAloneIsHeldToTheNumber(t *testing.T) {
	left, right := place{0, 0, 10, 10}, place{20, 0, 10, 10}
	a := newFeedbackApp(t)
	gone := func(page, area int) string {
		return fmt.Sprintf("on page %d, box B is linked to area %d, which the page no longer has. Reload the page to see its areas as they are, then link the box again, or take the link or the box out, and send again", page, area)
	}
	a.puts(t, 3, plainBox(""), linkedBox("", "99")) // not in WORK, so nothing to hold it to; the pages after it are held to theirs
	a.puts(t, 2, plainBox(""), linkedBox("", "99")) // not built
	if err := os.Mkdir(filepath.Join(a.doc.Work, "p2"), 0o700); err != nil {
		t.Fatal(err)
	}
	a.puts(t, 4, plainBox(""), linkedBox("", `"A"`))
	areas := append(texts(left, right), areaCut{4, "text", nil})
	a.cut(t, 1, areas)
	a.puts(t, 1, plainBox(""), linkedBox("", "3"))
	a.held(t, gone(1, 3))
	if _, err := os.Stat(filepath.Join(a.doc.Work, "sent")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file was written for a send that was refused: %v", err)
	}
	a.reports(t, 1, workFixture(t, "chart.json")) // a sheet that is a chart and nothing else has no areas
	a.held(t, gone(1, 3))
	a.reports(t, 1, nil) // as while build writes it
	a.held(t, "page 1 could not be read from the WORK folder; if build is running, send again once it is done")

	a.cut(t, 1, areas)
	a.puts(t, 1, plainBox(""), linkedBox("on the one with no place", "4"), linkedBox("sent before", "2"))
	a.sends(t)
	a.cut(t, 1, texts(right, left))
	a.puts(t, 1, linkedBox("sent before", "2"))
	linksAre(t, a.sends(t), map[string]string{"sent before": "2"})
	a.puts(t, 1, boxOnArea("sent before", 2, "text", left)) // linked again, it has its area
	a.cut(t, 1, texts(left, right))
	linksAre(t, a.sends(t), map[string]string{"sent before": "1"})
}

func TestALinkGoesToItsAreaWhateverItsNumberNow(t *testing.T) {
	left, middle, right, below, flat := place{0, 0, 10, 10}, place{20, 0, 10, 10}, place{40, 0, 10, 10}, place{0, 20, 10, 10}, place{70, 60, 0, 30}
	a := newFeedbackApp(t)
	a.cut(t, 1, texts(left, middle, below, flat))
	a.cut(t, 2, texts(left, below))
	one := []string{plainBox("plain"), boxOnArea("on middle", 2, "text", middle), boxOnArea("on below", 3, "text", below), boxOnArea("on flat", 4, "text", flat)}
	two := boxOnArea("page 2", 2, "text", below)
	a.puts(t, 1, one...)
	a.puts(t, 2, two)
	linksAre(t, a.sends(t), map[string]string{"plain": "", "on middle": "2", "on below": "3", "on flat": "4", "page 2": "2"})

	// Swapped and one more in front, on one page; left alone on the other.
	a.cut(t, 1, texts(right, left, below, middle, flat))
	a.puts(t, 1, one...)
	a.puts(t, 2, two)
	linksAre(t, a.sends(t), map[string]string{"plain": "", "on middle": "4", "on below": "3", "on flat": "5", "page 2": "2"})

	// The first box taken out, one moved and rewritten, both linked to what the other was, and one drawn since linked to a
	// number an earlier link had.
	moved := strings.Replace(boxOnArea("now on below", 3, "text", below), "[0,0,0.5,1]", "[0.3,0.3,0.2,0.2]", 1)
	a.puts(t, 1, moved, boxOnArea("now on middle", 4, "text", middle), boxOnArea("new", 2, "text", left))
	linksAre(t, a.sends(t), map[string]string{"now on below": "3", "now on middle": "4", "new": "2"})
	a.cut(t, 1, texts(below, middle, left))
	a.puts(t, 1, moved, boxOnArea("now on middle", 4, "text", middle), boxOnArea("new", 2, "text", left))
	linksAre(t, a.sends(t), map[string]string{"now on below": "1", "now on middle": "2", "new": "3"})

	// What was sent stays as it was put, its areas as they were.
	replies := answer(t, a.h, "GET", linksFeedback, "", http.StatusOK)["replies"].([]any)
	last := replies[len(replies)-1].(map[string]any)["reply"].(map[string]any)["boxes"].([]any)[1].(map[string]any)
	if want := jsonOf(t, `{"kind":"text","box":[20,0,10,10]}`); last["to"] != 4.0 || !reflect.DeepEqual(last["toArea"], want) {
		t.Errorf("the reply sent links to %v %v, want 4 %v", last["to"], last["toArea"], want)
	}
}

func TestALinkToAnAreaThatIsGoneIsNotSent(t *testing.T) {
	left, middle := place{0, 0, 10, 10}, place{20, 0, 10, 10}
	a := newFeedbackApp(t)
	gone := func(what string) string {
		return "on page 1, box B is linked to what was area 2 (flow), and " + what + ". Reload the page to see its areas as they are, then link the box again, or take the link or the box out, and send again"
	}
	a.puts(t, 1, boxOnArea("here", 1, "text", left), boxOnArea("gone", 2, "flow", middle))
	a.cut(t, 1, texts(left, place{40, 0, 10, 10}))
	a.held(t, gone("no area has that very place now"))
	a.cut(t, 1, []areaCut{{1, "text", &left}, {3, "flow", &middle}, {4, "flow", &middle}})
	a.held(t, gone("more than one area has that very place now"))
	if _, err := os.Stat(filepath.Join(a.doc.Work, "sent")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file was written for a send that was refused: %v", err)
	}
	a.puts(t, 1, boxOnArea("one of the two", 4, "flow", middle))
	linksAre(t, a.sends(t), map[string]string{"one of the two": "4"})
	a.puts(t, 1, boxOnArea("here", 1, "text", left), linkedBox("gone", `"A"`))
	linksAre(t, a.sends(t), map[string]string{"here": "1", "gone": `"A"`})
}

// Through any sequence of cutting again, linking, moving, taking out and sending, a number sent is that of the area now
// cut where the box was linked to, and a send is refused only when one of those places has no area.
func TestANumberSentIsAlwaysOfTheAreaLinkedTo(t *testing.T) {
	// Places on the page an area is cut at, some over others, one of them with no width and one with no height.
	slots := []place{{0, 0, 100, 40}, {0, 50, 100, 40}, {120, 0, 100, 40}, {120, 50, 100, 40}, {230, 0, 0, 40}, {0, 100, 100, 0}, {0, 0, 100, 60}}
	type cutAt struct {
		slot int
		at   place
	}
	type box struct {
		said   string
		slot   int // -1 when linked to nothing
		linked cutAt
		n      int
		x      float64
	}
	sent, refused := 0, 0
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 123))
		a := newFeedbackApp(t)
		var now, seen []cutAt // the page's areas in their numbers' order, and as the open page shows them
		var boxes []box
		var did []string
		names := 0
		cut := func() {
			now = nil
			for _, slot := range r.Perm(len(slots))[:2+r.IntN(len(slots)-1)] {
				at := slots[slot]
				if at[2] > 0 && at[3] > 0 && r.IntN(2) == 0 { // cut a little otherwise
					at[0], at[2] = at[0]+float64(r.IntN(10)), at[2]-float64(r.IntN(10))
				}
				now = append(now, cutAt{slot, at})
			}
			places := make([]place, len(now))
			for i, c := range now {
				places[i] = c.at
			}
			a.cut(t, 1, texts(places...))
			did = append(did, fmt.Sprintf("cut %v", now))
		}
		cut()
		seen = now
		for range 60 {
			switch act := r.IntN(8); {
			case act == 0:
				cut()
			case act == 1:
				seen = now
				did = append(did, "reload")
			case act == 2 && len(boxes) < 8:
				names++
				boxes = append(boxes, box{said: fmt.Sprint("box ", names), slot: -1})
			case act == 3 && len(boxes) > 0:
				i := r.IntN(len(boxes))
				did = append(did, "take out "+boxes[i].said)
				boxes = append(boxes[:i:i], boxes[i+1:]...)
			case act == 4 && len(boxes) > 0:
				boxes[r.IntN(len(boxes))].x = float64(r.IntN(5)) / 10
			case act <= 6 && len(boxes) > 0:
				b, n := &boxes[r.IntN(len(boxes))], r.IntN(len(seen))
				b.slot, b.linked, b.n = seen[n].slot, seen[n], n+1
				did = append(did, fmt.Sprintf("link %s to %d %v", b.said, b.n, b.linked))
			case len(boxes) > 0:
				list, want, gone := []string{}, map[string]string{}, false
				for _, b := range boxes {
					one := plainBox(b.said)
					want[b.said] = ""
					if b.slot >= 0 {
						one = strings.Replace(boxOnArea(b.said, b.n, "text", b.linked.at), "[0,0,0.5,1]", fmt.Sprintf("[%g,0,0.5,1]", b.x), 1)
						at := 0
						for i, c := range now {
							if c == b.linked {
								at = i + 1
							}
						}
						gone = gone || at == 0
						want[b.said] = fmt.Sprint(at)
					}
					list = append(list, one)
				}
				a.puts(t, 1, list...)
				w := call(t, a.h, "POST", host, "/"+token+linksFeedback+"/send", "")
				if gone != (w.Code == http.StatusConflict) {
					t.Fatalf("seed %d: send: %d %s; a place linked to is without an area: %t\n%s", seed, w.Code, w.Body, gone, strings.Join(did, "\n"))
				}
				if gone {
					refused++
					continue
				}
				sent++
				var out struct{ Send struct{ File string } }
				if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
					t.Fatal(err)
				}
				if got := linksIn(t, out.Send.File); !reflect.DeepEqual(got, want) {
					t.Fatalf("seed %d: the file links %v, want %v\n%s", seed, got, want, strings.Join(did, "\n"))
				}
				did = append(did, "send")
			}
		}
	}
	if sent < 50 || refused < 50 {
		t.Errorf("%d sends and %d refused: too few of one to say much", sent, refused)
	}
}

// pageAreas are the areas doc's page has.
func pageAreas(t *testing.T, doc clitest.Document, page int) []areaCut {
	t.Helper()
	var report struct{ Areas []areaCut }
	doc.ReadJSON(t, fmt.Sprintf("p%d/doubts.json", page), &report)
	return report.Areas
}

// What the CLI keeps of boxes linked to areas, sent, cut again and sent again. Skips where the CLI can't draw sheets.
func TestTheCLIKeepsALinkToTheAreaLinkedToThoughCutAgain(t *testing.T) {
	a := newFeedbackApp(t)
	built := clitest.Build(t).BuildBook(t)
	if err := os.CopyFS(a.doc.Work, os.DirFS(built.Work)); err != nil {
		t.Fatal(err)
	}
	built.Work = a.doc.Work
	areas := pageAreas(t, built, 1)
	on := func(said string, n int) string { return boxOnArea(said, n, areas[n-1].Kind, *areas[n-1].Box) }
	if flat := areas[2].Box; flat[2] != 0 && flat[3] != 0 {
		t.Fatalf("area 3 is %v; this needs one with no width or height", *flat)
	}
	a.puts(t, 1, on("A1", 1), on("B4", 3), on("A9", 4))
	for _, cut := range []string{
		"",
		`{"areas":[{"range":"A9:A13","kind":"text"},{"range":"D1:L21","kind":"flow"},{"range":"B4:C4","kind":"figure"},{"range":"A1:A2","kind":"text"}]}`,
		`{"areas":[{"range":"A5:A6","kind":"text"},{"range":"A1:A2","kind":"text"},{"range":"D1:L21","kind":"flow"},{"range":"B4:C4","kind":"figure"},{"range":"A9:A13","kind":"text"}]}`,
	} {
		if cut != "" {
			built.Cut(t, map[string]string{"p1": cut})
			a.puts(t, 1, on("A1", 1), on("B4", 3), on("A9", 4), plainBox("more"))
		}
		sent := answer(t, a.h, "POST", linksFeedback+"/send", "", http.StatusCreated)
		got, err := built.Answer(t, sent["send"].(map[string]any)["file"].(string))
		if err != nil || got.Refused != 0 || len(got.OnAreas) != 1 {
			t.Fatalf("the CLI did not take it in: %v\n%s", err, got.Printed)
		}
		var report struct {
			Areas []struct {
				N     int
				Facts struct{ Range string }
			}
		}
		built.ReadJSON(t, "p1/doubts.json", &report)
		// By each area's first cell: build widens a range by the cells its text runs over.
		cells := map[string]string{"": "more"}
		for _, area := range report.Areas {
			cells[fmt.Sprint(area.N)], _, _ = strings.Cut(area.Facts.Range, ":")
		}
		for _, b := range built.AreaFeedback(t)[0].Boxes {
			if cells[string(b.To)] != b.Said {
				t.Errorf("cut as %s: the box on %s is kept as on area %s, %s", cut, b.Said, b.To, cells[string(b.To)])
			}
		}
	}
	built.Cut(t, map[string]string{"p1": `{"areas":[{"range":"D1:L21","kind":"flow"},{"range":"B4:C4","kind":"figure"},{"range":"A9:A13","kind":"text"}]}`})
	a.puts(t, 1, on("A1", 1))
	a.held(t, "on page 1, box A is linked to what was area 1 (text), and no area has that very place now. Reload the page to see its areas as they are, then link the box again, or take the link or the box out, and send again")
}

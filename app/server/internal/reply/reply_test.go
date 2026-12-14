package reply

import (
	"errors"
	"strings"
	"testing"
)

// The replies here are on the document clitest.BuildBook builds, its doubts, its flow and its areas, so that cli_test.go
// can give each of them to the CLI too.

// pagesWrote are replies as the pages wrote them, and what Read makes of each.
var pagesWrote = []struct{ in, out, target string }{
	// questions.html: an option's number, a choice, into an area, a kind, and what was written freely
	{`{"page": 1, "id": "flow-2-e8b", "answer": "2"}`, `{"page":1,"id":"flow-2-e8b","answer":"2"}`, "p1 doubt flow-2-e8b"},
	{`{"page":1,"id":"loose","answer":"omit"}`, `{"page":1,"id":"loose","answer":"omit"}`, "p1 doubt loose"},
	{`{"page":1,"id":"loose","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
	{`{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
	{`{"page":1,"id":"flow-2-e8b","answer":"A=1"}`, `{"page":1,"id":"flow-2-e8b","answer":"A=1"}`, "p1 doubt flow-2-e8b"},
	{`{"page":1,"id":"loose","said":" 思ったこと \n"}`, `{"page":1,"id":"loose","said":"思ったこと"}`, "p1 doubt loose"},
	// flows.html
	{`{"page": 1, "flow": 2, "said": "線が違う"}`, `{"page":1,"flow":2,"said":"線が違う"}`, "p1 flow 2"},
	// areas.html: boxes with and without as and to, said of the page, ordered
	{`{"page": 1, "boxes": [{"kind": "flow", "at": [0.1, 0.2, 0.3, 0.4], "said": "x", "as": "on", "to": "B"}, {"kind": "?", "at": [0, 0, 1, 1], "said": ""}], "said": "y"}`,
		`{"page":1,"boxes":[{"kind":"flow","at":[0.1,0.2,0.3,0.4],"said":"x","as":"on","to":"B"},{"kind":"?","at":[0,0,1,1],"said":""}],"said":"y"}`, "p1 areas"},
	{`{"page":1,"boxes":[{"kind":"table","at":[0,0,0.5,0.5],"said":"","as":"refer","to":4}],"said":""}`,
		`{"page":1,"boxes":[{"kind":"table","at":[0,0,0.5,0.5],"said":"","as":"refer","to":4}],"said":""}`, "p1 areas"},
	{everyKind, everyKind, "p1 areas"},
	{`{"page":1,"boxes":[{"kind":"text","at":[1e-7,0,0.5,0.5],"said":"\"A\" <b> & \\ 😀\n二行目"}],"said":""}`,
		`{"page":1,"boxes":[{"kind":"text","at":[1e-7,0,0.5,0.5],"said":"\"A\" \u003cb\u003e \u0026 \\ 😀\n二行目"}],"said":""}`, "p1 areas"},
	// trimmed as the CLI strips: white space and U+001C to U+001F; the target from the id trimmed
	{`{"page":1,"id":" loose\u001c","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
	{`{"page":1,"id":"kind-3","answer":"kind","kind":" table "}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
	{`{"page":1,"boxes":[{"kind":" flow ","at":[0,0,1,1]},{"kind":"text","at":[0,0,1,1],"said":"","to":null}],"said":""}`,
		`{"page":1,"boxes":[{"kind":"flow","at":[0,0,1,1],"said":""},{"kind":"text","at":[0,0,1,1],"said":""}],"said":""}`, "p1 areas"},
	{`{"page":2,"boxes":[],"said":"全部違う"}`, `{"page":2,"boxes":[],"said":"全部違う"}`, "p2 areas"},
	{`{"page":1,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""},{"kind":"text","at":[0,0.5,0.5,0.5],"said":""}],"said":"","ordered":true}`,
		`{"page":1,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""},{"kind":"text","at":[0,0.5,0.5,0.5],"said":""}],"said":"","ordered":true}`, "p1 areas"},
	{`{"page":1,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""}],"said":"","ordered":false}`,
		`{"page":1,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""}],"said":""}`, "p1 areas"},
	{mostBoxes, mostBoxes, "p1 areas"},
}

// everyKind has a box of each kind areas.html offers.
var everyKind = overPage1(boxOf("title"), boxOf("text"), boxOf("table"), boxOf("form"), boxOf("figure"), boxOf("flow"), boxOf("image"),
	boxOf("note"), boxOf("other"), boxOf("omit"), boxOf("?"))

// mostBoxes has as many boxes as a reply holds, the last of them on the one before it.
var mostBoxes = overPage1(append(manyBoxes(MaxBoxes-1), `{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":"AY"}`)...)

func overPage1(boxes ...string) string {
	return `{"page":1,"boxes":[` + strings.Join(boxes, ",") + `],"said":""}`
}

func boxOf(kind string) string { return `{"kind":"` + kind + `","at":[0,0,1,1],"said":""}` }

func manyBoxes(n int) []string {
	boxes := make([]string, n)
	for i := range boxes {
		boxes[i] = boxOf("text")
	}
	return boxes
}

// bothRefuse are replies Read refuses and the CLI refuses.
var bothRefuse = []string{
	`[]`, `null`, `"x"`, `{"page":1,"id":"flow-2-e8b","answer":"1"} {}`,
	`{"id":"flow-2-e8b","answer":"1"}`, `{"page":0,"id":"flow-2-e8b","answer":"1"}`,
	// on a doubt
	`{"page":1,"answer":"1"}`, `{"page":1,"id":" ","answer":"1"}`,
	`{"page":1,"id":"loose","answer":"into","area":0}`, `{"page":1,"id":"kind-3","answer":"kind","kind":" "}`,
	// on a flow
	`{"page":1,"flow":2}`, `{"page":1,"flow":2,"said":" "}`, `{"page":1,"flow":2,"said":"\u001e"}`, `{"page":1,"flow":0,"said":"x"}`,
	// over areas
	`{"page":1,"boxes":[],"said":""}`, `{"page":1,"boxes":[]}`,
	overPage1(`{"kind":"text","said":""}`), overPage1(`{"kind":"text","at":[0,0,1],"said":""}`), overPage1(`{"kind":"text","at":[0,0,1,1,1],"said":""}`),
	overPage1(`{"kind":"text","at":[0,0,1,null],"said":""}`), overPage1(`{"kind":"text","at":[0,0,1,"1"],"said":""}`),
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on"}`), overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","to":2}`),
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"under","to":2}`), overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":"A"}`),
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":"B"}`), overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":0}`),
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":1.5}`), overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":99999999999999999999}`),
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":true}`),
}

// leftOpen are replies Read refuses and the CLI passes over without refusing them: their doubt stays open.
var leftOpen = []string{
	`{"page":1,"id":"loose"}`, `{"page":1,"id":"loose","answer":" "}`, `{"page":1,"id":"loose","answer":"?"}`, `{"page":1,"id":"loose","answer":"？"}`,
	`{"page":1,"id":"loose","answer":"\u001c?"}`, `{"page":1,"id":"loose","said":"\u001f"}`,
}

// onlyReadRefuses are replies Read refuses and the CLI takes: the pages never write them, and the CLI passes over what
// is wrong with them.
var onlyReadRefuses = []string{
	// a member that does not belong, or a page that is not a whole number
	`{"page":1,"id":"flow-2-e8b","answer":"1","why":"x"}`, `{"page":1,"id":"flow-2-e8b","answer":"1","ordered":true}`,
	`{"page":"1","id":"flow-2-e8b","answer":"1"}`, `{"page":1.5,"id":"flow-2-e8b","answer":"1"}`,
	`{"page":1,"id":"flow-2-e8b","answer":"1","said":"x"}`, `{"page":1,"id":"flow-2-e8b","answer":"1","said":""}`,
	`{"page":1,"id":"loose","said":"x","area":2}`, `{"page":1,"id":"loose","said":"x","answer":""}`, `{"page":1,"id":"loose","said":"x","kind":"table"}`,
	`{"page":1,"id":"loose","answer":"accept","area":2}`, `{"page":1,"id":"loose","answer":"accept","kind":"table"}`,
	`{"page":1,"flow":2,"said":"x","id":"loose"}`, `{"page":1,"flow":2,"said":"x","ordered":true}`,
	`{"page":1,"boxes":[],"said":"x","kind":"table"}`, `{"page":1,"boxes":[],"said":"x","flow":2}`, `{"page":1,"boxes":[],"said":"x","id":"loose"}`,
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","x":1}`),
	// no kind, a place off the page, no width or height, an order of one box
	overPage1(`{"at":[0,0,1,1],"said":""}`), overPage1(`{"kind":"","at":[0,0,1,1],"said":""}`),
	overPage1(`{"kind":"text","at":[-0.1,0,1,1],"said":""}`), overPage1(`{"kind":"text","at":[0,0,1.1,1],"said":""}`),
	overPage1(`{"kind":"text","at":[0,0,0,1],"said":""}`), overPage1(`{"kind":"text","at":[0,0,1,0],"said":""}`),
	`{"page":1,"boxes":[{"kind":"text","at":[0,0,1,1],"said":""}],"said":"","ordered":true}`,
	// a member of another type, and an as that says nothing
	`{"page":1,"id":"flow-2-e8b","answer":1}`, `{"page":1,"id":"loose","said":1}`, `{"page":1,"boxes":null,"said":"x"}`,
	`{"page":1,"boxes":[],"said":"x","ordered":1}`, overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","as":""}`),
	// the CLI letters the 53rd box "A["
	overPage1(manyBoxes(MaxBoxes + 1)...),
}

func TestReadTakesWhatThePagesWrote(t *testing.T) {
	for _, c := range pagesWrote {
		out, target, err := Read([]byte(c.in))
		if err != nil {
			t.Errorf("Read(%s): %v", c.in, err)
			continue
		}
		if string(out) != c.out || target != c.target {
			t.Errorf("Read(%s) = %s, %q; want %s, %q", c.in, out, target, c.out, c.target)
		}
	}
}

func TestReadRefusesWhatThePagesDoNotWrite(t *testing.T) {
	for _, list := range [][]string{{``}, bothRefuse, leftOpen, onlyReadRefuses} {
		for _, in := range list {
			out, target, err := Read([]byte(in))
			var refused Refusal
			if !errors.As(err, &refused) || refused.Why == "" {
				t.Errorf("Read(%s) = %s, %q, %v; want a Refusal", in, out, target, err)
			}
		}
	}
}

func TestBoxesAreLetteredAsTheCLIDoes(t *testing.T) {
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 51: "AZ"} {
		if got := letter(i); got != want {
			t.Errorf("letter(%d) = %q, want %q", i, got, want)
		}
	}
}

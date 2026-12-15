package reply

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// The replies here are on the document clitest.BuildBook builds, its doubts, its flow and its areas, so that cli_test.go
// can give each of them to the CLI too.

// pagesWrote are replies as the pages wrote them, and what Read makes of each.
var pagesWrote = []struct{ in, out, target string }{
	// on a doubt: an option's number, a choice, into an area, a kind, and what was written freely
	{`{"page": 1, "id": "flow-2-e8b", "answer": "2"}`, `{"page":1,"id":"flow-2-e8b","answer":"2"}`, "p1 doubt flow-2-e8b"},
	{`{"page":1,"id":"loose","answer":"omit"}`, `{"page":1,"id":"loose","answer":"omit"}`, "p1 doubt loose"},
	{`{"page":1,"id":"loose","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
	{`{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
	{`{"page":1,"id":"flow-2-e8b","answer":"A=1"}`, `{"page":1,"id":"flow-2-e8b","answer":"A=1"}`, "p1 doubt flow-2-e8b"},
	{`{"page":1,"id":"loose","said":" 思ったこと \n"}`, `{"page":1,"id":"loose","said":"思ったこと"}`, "p1 doubt loose"},
	// on a flow
	{`{"page": 1, "flow": 2, "said": "線が違う"}`, `{"page":1,"flow":2,"said":"線が違う"}`, "p1 flow 2"},
	// over a page: boxes with and without as and to, said of the page, ordered
	{`{"page": 1, "boxes": [{"kind": "flow", "at": [0.1, 0.2, 0.3, 0.4], "said": "x", "as": "on", "to": "B"}, {"kind": "?", "at": [0, 0, 1, 1], "said": ""}], "said": "y"}`,
		`{"page":1,"boxes":[{"kind":"flow","at":[0.1,0.2,0.3,0.4],"said":"x","as":"on","to":"B"},{"kind":"?","at":[0,0,1,1],"said":""}],"said":"y"}`, "p1 areas"},
	{`{"page":1,"boxes":[{"kind":"table","at":[0,0,0.5,0.5],"said":"","as":"refer","to":4}],"said":""}`,
		`{"page":1,"boxes":[{"kind":"table","at":[0,0,0.5,0.5],"said":"","as":"refer","to":4}],"said":""}`, "p1 areas"},
	{everyKind, everyKind, "p1 areas"},
	{`{"page":1,"boxes":[{"kind":"text","at":[1e-7,0,0.5,0.5],"said":"\"A\" <b> & \\ 😀\n二行目"}],"said":""}`,
		`{"page":1,"boxes":[{"kind":"text","at":[1e-7,0,0.5,0.5],"said":"\"A\" \u003cb\u003e \u0026 \\ 😀\n二行目"}],"said":""}`, "p1 areas"},
	// how a box's text is to be laid out: kept as written but for its ends, and left out when nothing is
	{`{"page":1,"boxes":[{"kind":"figure","at":[0,0,0.5,0.5],"said":"","reshape":" 行が月、 列が店\n二行目 \n"},{"kind":"?","at":[0,0.5,0.5,0.5],"said":"x","reshape":" \u001c"}],"said":""}`,
		`{"page":1,"boxes":[{"kind":"figure","at":[0,0,0.5,0.5],"said":"","reshape":"行が月、 列が店\n二行目"},{"kind":"?","at":[0,0.5,0.5,0.5],"said":"x"}],"said":""}`, "p1 areas"},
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
	overPage1(`{"kind":"text","at":[0,0,1,1],"said":"","reshape":1}`),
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

// onArea is a box linked to area to, with more after it.
func onArea(to, more string) string {
	return `{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":` + to + more + `}`
}

// The area a box is linked to is the app's own: Read keeps it and ForCLI takes it out, so the CLI reads of a link what
// the pages write.
func TestTheAreaLinkedToIsKeptAndLeftOutForTheCLI(t *testing.T) {
	area := Area{"table", [4]float64{70, 60.25, 0, 30}}
	kept, target, err := Read([]byte(overPage1(onArea("4", `,"toArea":{"box":[70,60.25,0,30],"kind":" table "}`), onArea(`"A"`, ""), onArea("7", ""))))
	if want := overPage1(onArea("4", `,"toArea":{"kind":"table","box":[70,60.25,0,30]}`), onArea(`"A"`, ""), onArea("7", "")); err != nil || string(kept) != want || target != "p1 areas" {
		t.Fatalf("Read kept %s, %q, %v; want %s", kept, target, err, want)
	}
	again, _, err := Read(kept)
	if err != nil || string(again) != string(kept) {
		t.Errorf("Read of what it kept: %s, %v", again, err)
	}
	var asked []AreaLink
	out, err := ForCLI(kept, func(l AreaLink) (int, error) {
		asked = append(asked, l)
		return l.Area * 10, nil
	})
	if want := overPage1(onArea("40", ""), onArea(`"A"`, ""), onArea("70", "")); err != nil || string(out) != want {
		t.Errorf("ForCLI made %s, %v; want %s", out, err, want)
	}
	if want := []AreaLink{{1, "A", 4, &area}, {1, "C", 7, nil}}; !reflect.DeepEqual(asked, want) {
		t.Errorf("ForCLI asked for %+v, want %+v", asked, want)
	}
	no := errors.New("gone")
	if out, err := ForCLI(kept, func(AreaLink) (int, error) { return 0, no }); err != no {
		t.Errorf("ForCLI = %s, %v; want the error it was given", out, err)
	}
}

// Whether a page's words are the screen's own for everything taken back is the app's to keep: Read keeps it, and the CLI
// reads the words alone.
func TestWhoseWordsAPageHoldsIsKeptAndLeftOutForTheCLI(t *testing.T) {
	const forCLI = `{"page":1,"boxes":[],"said":"x"}`
	for _, in := range []string{`{"page":1,"boxes":[],"said":"x","takenBack":true}`, `{"page":1,"boxes":[],"said":"x","takenBack":false}`, forCLI} {
		kept, target, err := Read([]byte(in))
		if err != nil || string(kept) != in || target != "p1 areas" {
			t.Errorf("Read(%s) = %s, %q, %v", in, kept, target, err)
			continue
		}
		if out, err := ForCLI(kept, nil); err != nil || string(out) != forCLI {
			t.Errorf("ForCLI(%s) = %s, %v; want %s", kept, out, err, forCLI)
		}
	}
	for _, in := range []string{
		`{"page":1,"boxes":[],"takenBack":true}`, `{"page":1,"boxes":[],"said":"x","takenBack":1}`,
		`{"page":1,"boxes":[` + boxOf("text") + `],"said":"x","takenBack":false}`,
		`{"page":1,"flow":2,"said":"x","takenBack":true}`, `{"page":1,"id":"loose","said":"x","takenBack":false}`,
	} {
		var refused Refusal
		if out, _, err := Read([]byte(in)); !errors.As(err, &refused) {
			t.Errorf("Read(%s) = %s, %v; want a Refusal", in, out, err)
		}
	}
}

// An area can start left of the page or above it.
func TestReadTakesAnAreaLinkedToThatStartsOffThePage(t *testing.T) {
	in := overPage1(onArea("1", `,"toArea":{"kind":"text","box":[-3,-4.5,10,10]}`))
	if out, _, err := Read([]byte(in)); err != nil || string(out) != in {
		t.Errorf("Read(%s) = %s, %v", in, out, err)
	}
}

func TestForCLILeavesWhatThePagesWroteAsItIs(t *testing.T) {
	for _, c := range pagesWrote {
		out, err := ForCLI([]byte(c.out), func(l AreaLink) (int, error) { return l.Area, nil })
		if err != nil || string(out) != c.out {
			t.Errorf("ForCLI(%s) = %s, %v", c.out, out, err)
		}
	}
}

func TestReadRefusesAnAreaLinkedToThatIsNotOne(t *testing.T) {
	const area = `,"toArea":{"kind":"text","box":[0,0,1,1]}`
	for _, box := range []string{
		onArea(`"B"`, area), `{"kind":"text","at":[0,0,1,1],"said":""` + area + `}`,
		onArea("1", `,"toArea":{}`), onArea("1", `,"toArea":{"kind":"text"}`), onArea("1", `,"toArea":{"box":[0,0,1,1]}`),
		onArea("1", `,"toArea":{"kind":" ","box":[0,0,1,1]}`), onArea("1", `,"toArea":{"kind":"text","box":[0,0,1]}`),
		onArea("1", `,"toArea":{"kind":"text","box":[0,0,1,null]}`), onArea("1", `,"toArea":{"kind":"text","box":[0,0,-1,1]}`),
		onArea("1", `,"toArea":{"kind":"text","box":[0,0,1,1],"n":1}`), onArea("1", `,"toArea":"text"`),
	} {
		in := overPage1(box, boxOf("text"))
		var refused Refusal
		if out, _, err := Read([]byte(in)); !errors.As(err, &refused) {
			t.Errorf("Read(%s) = %s, %v; want a Refusal", in, out, err)
		}
	}
}

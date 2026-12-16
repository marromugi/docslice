package reply

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// The replies here are on the document clitest.BuildBook builds and its doubts, so that cli_test.go can give each of
// them to the CLI too.

// screenWrites are replies as the screen writes them, and what Read makes of each.
var screenWrites = []struct{ in, out, target string }{
	// on a doubt: an option's number, a choice, into an area, a kind, and what was written freely
	{`{"page": 1, "id": "flow-2-e8b", "answer": "2"}`, `{"page":1,"id":"flow-2-e8b","answer":"2"}`, "p1 doubt flow-2-e8b"},
	{`{"page":1,"id":"loose","answer":"omit"}`, `{"page":1,"id":"loose","answer":"omit"}`, "p1 doubt loose"},
	{`{"page":1,"id":"loose","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
	{`{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
	{`{"page":1,"id":"flow-2-e8b","answer":"A=1"}`, `{"page":1,"id":"flow-2-e8b","answer":"A=1"}`, "p1 doubt flow-2-e8b"},
	{`{"page":1,"id":"loose","said":" 思ったこと \n"}`, `{"page":1,"id":"loose","said":"思ったこと"}`, "p1 doubt loose"},
	// on a page: words of the whole of it, of boxes, and of both
	{`{"page":1,"id":"loose","said":"x","what":" 何か "}`, `{"page":1,"id":"loose","said":"x","what":"何か"}`, "p1 doubt loose"},
	{`{"page": 1, "said": " 線が違う\n"}`, `{"page":1,"said":"線が違う","boxes":[]}`, "p1 words"},
	{`{"page": 2, "said": "y", "boxes": [{"at": [0.1, 0.2, 0.3, 0.4], "said": " x "}, {"at": [0, 0, 1, 1]}]}`,
		`{"page":2,"said":"y","boxes":[{"at":[0.1,0.2,0.3,0.4],"said":"x"},{"at":[0,0,1,1],"said":""}]}`, "p2 words"},
	{`{"page":1,"said":"","boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]}`, `{"page":1,"said":"","boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]}`, "p1 words"},
	{`{"page":1,"boxes":[{"at":[1e-7,0,0.5,0.5],"said":"\"A\" <b> & \\ 😀\n二行目"}]}`,
		`{"page":1,"said":"","boxes":[{"at":[1e-7,0,0.5,0.5],"said":"\"A\" \u003cb\u003e \u0026 \\ 😀\n二行目"}]}`, "p1 words"},
	{mostBoxes, mostBoxes, "p1 words"},
	// trimmed as the CLI strips: white space and U+001C to U+001F; the target from the id trimmed
	{`{"page":1,"id":" loose\u001c","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
	{`{"page":1,"id":"kind-3","answer":"kind","kind":" table "}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
}

// mostBoxes has as many boxes as a reply holds.
var mostBoxes = onPage1("x", manyBoxes(MaxBoxes)...)

func onPage1(said string, boxes ...string) string {
	return `{"page":1,"said":"` + said + `","boxes":[` + strings.Join(boxes, ",") + `]}`
}

func manyBoxes(n int) []string {
	boxes := make([]string, n)
	for i := range boxes {
		boxes[i] = `{"at":[0,0,1,1],"said":""}`
	}
	return boxes
}

// bothRefuse are replies Read refuses and the CLI refuses.
var bothRefuse = []string{
	`[]`, `null`, `"x"`, `{"page":1,"id":"flow-2-e8b","answer":"1"} {}`,
	`{"id":"flow-2-e8b","answer":"1"}`, `{"page":0,"id":"flow-2-e8b","answer":"1"}`,
	// on a doubt
	`{"page":1,"id":"loose","answer":"into","area":0}`, `{"page":1,"id":"kind-3","answer":"kind","kind":" "}`,
	// on a page
	`{"page":1,"answer":"1"}`, `{"page":1}`, `{"page":1,"said":" "}`, `{"page":1,"said":"\u001e","boxes":[]}`, `{"page":1,"flow":2,"said":"x"}`,
	`{"page":1,"said":"x","ordered":true}`, `{"page":1,"said":"x","kind":"table"}`, `{"page":1,"said":"x","what":"y"}`,
	onPage1("x", `{"said":"y"}`), onPage1("x", `{"at":[0,0,1]}`), onPage1("x", `{"at":[0,0,1,1,1]}`),
	onPage1("x", `{"at":[0,0,1,null]}`), onPage1("x", `{"at":[0,0,1,"1"]}`), onPage1("x", `{"at":[0,0,1,1],"kind":"table"}`),
	onPage1("x", `{"at":[-0.1,0,1,1]}`), onPage1("x", `{"at":[0,0,1.1,1]}`), onPage1("x", manyBoxes(MaxBoxes+1)...),
}

// leftOpen are replies Read refuses and the CLI passes over without refusing them: their doubt stays open.
var leftOpen = []string{
	`{"page":1,"id":"loose"}`, `{"page":1,"id":"loose","answer":" "}`, `{"page":1,"id":"loose","answer":"?"}`, `{"page":1,"id":"loose","answer":"？"}`,
	`{"page":1,"id":"loose","answer":"\u001c?"}`, `{"page":1,"id":"loose","said":"\u001f"}`,
}

// onlyReadRefuses are replies Read refuses and the CLI takes: the screen never writes them, and the CLI passes over what
// is wrong with them.
var onlyReadRefuses = []string{
	// a member that does not belong, or a page that is not a whole number
	`{"page":1,"id":"flow-2-e8b","answer":"1","why":"x"}`, `{"page":1,"id":"flow-2-e8b","answer":"1","boxes":[]}`,
	`{"page":"1","id":"flow-2-e8b","answer":"1"}`, `{"page":1.5,"id":"flow-2-e8b","answer":"1"}`,
	`{"page":1,"id":"flow-2-e8b","answer":"1","said":"x"}`, `{"page":1,"id":"flow-2-e8b","answer":"1","said":""}`,
	`{"page":1,"id":"loose","said":"x","area":2}`, `{"page":1,"id":"loose","said":"x","answer":""}`, `{"page":1,"id":"loose","said":"x","kind":"table"}`,
	`{"page":1,"id":"loose","answer":"accept","area":2}`, `{"page":1,"id":"loose","answer":"accept","kind":"table"}`,
	`{"page":1,"id":"loose","answer":"accept","what":"x"}`,
	// a member of another type
	`{"page":1,"id":"flow-2-e8b","answer":1}`, `{"page":1,"id":"loose","said":1}`,
	// a box with no width or height
	onPage1("x", `{"at":[0,0,0,1]}`), onPage1("x", `{"at":[0,0,1,0]}`),
}

// Boxes drawn before anything is written are kept in the draft, and are told apart before it is sent.
func TestBoxesWithNothingWrittenAreWordless(t *testing.T) {
	for in, want := range map[string]int{
		`{"page":3,"said":" ","boxes":[{"at":[0,0,1,1],"said":" "}]}`:       3,
		`{"page":3,"said":"x","boxes":[{"at":[0,0,1,1]}]}`:                  0,
		`{"page":3,"boxes":[{"at":[0,0,1,1]},{"at":[0,0,1,1],"said":"x"}]}`: 0,
		`{"page":3,"id":"loose","answer":"omit"}`:                           0,
	} {
		out, _, err := Read([]byte(in))
		if err != nil {
			t.Errorf("Read(%s): %v", in, err)
			continue
		}
		if page, err := Wordless(out); err != nil || page != want {
			t.Errorf("Wordless(%s) = %d, %v; want %d", out, page, err, want)
		}
	}
	if _, err := Wordless(json.RawMessage(`[]`)); err == nil {
		t.Error("Wordless took what is no reply")
	}
}

func TestReadTakesWhatTheScreenWrites(t *testing.T) {
	for _, c := range screenWrites {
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

func TestReadRefusesWhatTheScreenDoesNotWrite(t *testing.T) {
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

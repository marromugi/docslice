package reply

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// The replies here are on the document clitest.BuildBook builds, so that cli_test.go can give each of
// them to the CLI too.

// screenWrites are replies as the screen writes them, and what Read makes of each.
var screenWrites = []struct{ in, out, target string }{
	// words of the whole page, of lines of page.md, of boxes, and of all of them
	{`{"page": 1, "said": " 線が違う\n"}`, `{"page":1,"said":"線が違う","lines":[],"boxes":[]}`, "p1 words"},
	{`{"page": 2, "said": "y", "boxes": [{"at": [0.1, 0.2, 0.3, 0.4], "said": " x "}, {"at": [0, 0, 1, 1]}]}`,
		`{"page":2,"said":"y","lines":[],"boxes":[{"at":[0.1,0.2,0.3,0.4],"said":"x"},{"at":[0,0,1,1],"said":""}]}`, "p2 words"},
	{`{"page":1,"said":"","boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]}`, `{"page":1,"said":"","lines":[],"boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]}`, "p1 words"},
	{`{"page":1,"boxes":[{"at":[1e-7,0,0.5,0.5],"said":"\"A\" <b> & \\ 😀\n二行目"}]}`,
		`{"page":1,"said":"","lines":[],"boxes":[{"at":[1e-7,0,0.5,0.5],"said":"\"A\" \u003cb\u003e \u0026 \\ 😀\n二行目"}]}`, "p1 words"},
	{mostBoxes, mostBoxes, "p1 words"},
	{`{"page":1,"lines":[{"from":3,"to":4,"text":" a\nb ","said":" 見出しにする\n"}]}`,
		`{"page":1,"said":"","lines":[{"from":3,"to":4,"text":" a\nb ","said":"見出しにする"}],"boxes":[]}`, "p1 words"},
	{`{"page":1,"said":"x","lines":[{"from":1,"to":1,"text":"a","said":"y"}],"boxes":[{"at":[0,0,1,1],"said":"z"}]}`,
		`{"page":1,"said":"x","lines":[{"from":1,"to":1,"text":"a","said":"y"}],"boxes":[{"at":[0,0,1,1],"said":"z"}]}`, "p1 words"},
	{mostLines, mostLines, "p1 words"},
	// trimmed as the CLI strips: white space and U+001C to U+001F
	{`{"page":1,"said":" x\u001c"}`, `{"page":1,"said":"x","lines":[],"boxes":[]}`, "p1 words"},
}

// mostBoxes has as many boxes as a reply holds.
var mostBoxes = onPage1("x", manyBoxes(MaxBoxes)...)

func onPage1(said string, boxes ...string) string {
	return `{"page":1,"said":"` + said + `","lines":[],"boxes":[` + strings.Join(boxes, ",") + `]}`
}

// mostLines writes of as many pieces of page.md as a reply holds.
var mostLines = onLines(manyLines(MaxLines)...)

func onLines(lines ...string) string {
	return `{"page":1,"said":"","lines":[` + strings.Join(lines, ",") + `],"boxes":[]}`
}

func manyLines(n int) []string {
	return slices.Repeat([]string{`{"from":1,"to":1,"text":"a","said":"x"}`}, n)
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
	`[]`, `null`, `"x"`, `{"page":1,"said":"x"} {}`, `{"said":"x"}`, `{"page":0,"said":"x"}`,
	`{"page":1,"id":"loose","answer":"omit"}`, `{"page":1,"id":"loose","said":"x"}`, `{"page":1,"id":"loose","said":"x","what":"y"}`,
	onLines(`{"to":1,"text":"a","said":"x"}`), onLines(`{"from":1,"text":"a","said":"x"}`), onLines(`{"from":0,"to":1,"text":"a","said":"x"}`),
	onLines(`{"from":2,"to":1,"text":"a","said":"x"}`), onLines(`{"from":1,"to":1,"said":"x"}`), onLines(`{"from":1,"to":1,"text":"","said":"x"}`),
	onLines(`{"from":1,"to":1,"text":"a"}`), onLines(`{"from":1,"to":1,"text":"a","said":" "}`), onLines(manyLines(MaxLines + 1)...),
	`{"page":1,"answer":"1"}`, `{"page":1}`, `{"page":1,"said":" "}`, `{"page":1,"said":"\u001e","boxes":[]}`, `{"page":1,"flow":2,"said":"x"}`,
	`{"page":1,"said":"x","ordered":true}`, `{"page":1,"said":"x","kind":"table"}`, `{"page":1,"said":"x","what":"y"}`,
	onPage1("x", `{"said":"y"}`), onPage1("x", `{"at":[0,0,1]}`), onPage1("x", `{"at":[0,0,1,1,1]}`),
	onPage1("x", `{"at":[0,0,1,null]}`), onPage1("x", `{"at":[0,0,1,"1"]}`), onPage1("x", `{"at":[0,0,1,1],"kind":"table"}`),
	onPage1("x", `{"at":[-0.1,0,1,1]}`), onPage1("x", `{"at":[0,0,1.1,1]}`), onPage1("x", manyBoxes(MaxBoxes+1)...),
}

// onlyReadRefuses are replies Read refuses and the CLI takes: the screen never writes them.
var onlyReadRefuses = []string{
	// a box with no width or height
	onPage1("x", `{"at":[0,0,0,1]}`), onPage1("x", `{"at":[0,0,1,0]}`),
}

// Boxes drawn before anything is written are kept in the draft, and are told apart before it is sent.
func TestBoxesWithNothingWrittenAreWordless(t *testing.T) {
	for in, want := range map[string]int{
		`{"page":3,"said":" ","boxes":[{"at":[0,0,1,1],"said":" "}]}`:                             3,
		`{"page":3,"said":"x","boxes":[{"at":[0,0,1,1]}]}`:                                        0,
		`{"page":3,"boxes":[{"at":[0,0,1,1]},{"at":[0,0,1,1],"said":"x"}]}`:                       0,
		`{"page":3,"lines":[{"from":1,"to":1,"text":"a","said":"x"}],"boxes":[{"at":[0,0,1,1]}]}`: 0,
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
	for _, list := range [][]string{{``}, bothRefuse, onlyReadRefuses} {
		for _, in := range list {
			out, target, err := Read([]byte(in))
			var refused Refusal
			if !errors.As(err, &refused) || refused.Why == "" {
				t.Errorf("Read(%s) = %s, %q, %v; want a Refusal", in, out, target, err)
			}
		}
	}
}

package reply

import (
	"errors"
	"strings"
	"testing"
)

func TestReadTakesWhatThePagesWrote(t *testing.T) {
	for _, c := range []struct{ in, out, target string }{
		// questions.html: an option's number, a choice, into an area, a kind, and what was written freely
		{`{"page": 3, "id": "flow-2-n331", "answer": "2"}`, `{"page":3,"id":"flow-2-n331","answer":"2"}`, "p3 doubt flow-2-n331"},
		{`{"page":1,"id":"loose","answer":"omit"}`, `{"page":1,"id":"loose","answer":"omit"}`, "p1 doubt loose"},
		{`{"page":1,"id":"loose","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
		{`{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
		{`{"page":1,"id":"flow-2-n2","answer":"name=3 A=1"}`, `{"page":1,"id":"flow-2-n2","answer":"name=3 A=1"}`, "p1 doubt flow-2-n2"},
		{`{"page":1,"id":"loose","said":" 思ったこと \n"}`, `{"page":1,"id":"loose","said":"思ったこと"}`, "p1 doubt loose"},
		// flows.html
		{`{"page": 3, "flow": 2, "said": "線が違う"}`, `{"page":3,"flow":2,"said":"線が違う"}`, "p3 flow 2"},
		// areas.html: boxes with and without as and to, said of the page, ordered
		{`{"page": 3, "boxes": [{"kind": "flow", "at": [0.1, 0.2, 0.3, 0.4], "said": "x", "as": "on", "to": "B"}, {"kind": "?", "at": [0, 0, 1, 1], "said": ""}], "said": "y"}`,
			`{"page":3,"boxes":[{"kind":"flow","at":[0.1,0.2,0.3,0.4],"said":"x","as":"on","to":"B"},{"kind":"?","at":[0,0,1,1],"said":""}],"said":"y"}`, "p3 areas"},
		{`{"page":3,"boxes":[{"kind":"table","at":[0,0,0.5,0.5],"said":"","as":"refer","to":4}],"said":""}`,
			`{"page":3,"boxes":[{"kind":"table","at":[0,0,0.5,0.5],"said":"","as":"refer","to":4}],"said":""}`, "p3 areas"},
		// trimmed as the CLI strips: white space and U+001C to U+001F; the target from the id trimmed
		{`{"page":1,"id":" loose\u001c","answer":"into","area":2}`, `{"page":1,"id":"loose","answer":"into","area":2}`, "p1 doubt loose"},
		{`{"page":1,"id":"kind-3","answer":"kind","kind":" table "}`, `{"page":1,"id":"kind-3","answer":"kind","kind":"table"}`, "p1 doubt kind-3"},
		{`{"page":3,"boxes":[{"kind":" flow ","at":[0,0,1,1]},{"kind":"text","at":[0,0,1,1],"said":"","to":null}],"said":""}`,
			`{"page":3,"boxes":[{"kind":"flow","at":[0,0,1,1],"said":""},{"kind":"text","at":[0,0,1,1],"said":""}],"said":""}`, "p3 areas"},
		{`{"page":3,"boxes":[],"said":"全部違う"}`, `{"page":3,"boxes":[],"said":"全部違う"}`, "p3 areas"},
		{`{"page":3,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""},{"kind":"text","at":[0,0.5,0.5,0.5],"said":""}],"said":"","ordered":true}`,
			`{"page":3,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""},{"kind":"text","at":[0,0.5,0.5,0.5],"said":""}],"said":"","ordered":true}`, "p3 areas"},
		{`{"page":3,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""}],"said":"","ordered":false}`,
			`{"page":3,"boxes":[{"kind":"text","at":[0,0,0.5,0.5],"said":""}],"said":""}`, "p3 areas"},
	} {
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

func TestReadRefusesWhatTheCLIWouldNotTake(t *testing.T) {
	box := func(s string) string { return `{"page":1,"boxes":[` + s + `],"said":""}` }
	for _, in := range []string{
		``, `[]`, `null`, `"x"`, `{"page":1,"id":"a","answer":"1"} {}`, `{"page":1,"id":"a","answer":"1","why":"x"}`,
		`{"id":"a","answer":"1"}`, `{"page":0,"id":"a","answer":"1"}`, `{"page":"1","id":"a","answer":"1"}`, `{"page":1.5,"id":"a","answer":"1"}`,
		// on a doubt
		`{"page":1,"answer":"1"}`, `{"page":1,"id":" ","answer":"1"}`, `{"page":1,"id":"a"}`, `{"page":1,"id":"a","answer":" "}`,
		`{"page":1,"id":"a","answer":"?"}`, `{"page":1,"id":"a","answer":"？"}`, `{"page":1,"id":"a","answer":"1","said":"x"}`,
		`{"page":1,"id":"a","answer":"1","said":""}`, `{"page":1,"id":"a","said":"x","area":2}`, `{"page":1,"id":"a","said":"x","answer":""}`,
		`{"page":1,"id":"a","answer":"accept","area":2}`, `{"page":1,"id":"a","answer":"into","area":0}`,
		`{"page":1,"id":"a","answer":"accept","kind":"table"}`, `{"page":1,"id":"a","answer":"kind","kind":" "}`,
		`{"page":1,"id":"a","answer":"1","ordered":true}`,
		`{"page":1,"id":"a","answer":"\u001c?"}`, `{"page":1,"id":"a","said":"\u001f"}`, `{"page":1,"id":"a","said":"x","kind":"table"}`,
		`{"page":1,"flow":2,"said":"\u001e"}`, `{"page":1,"boxes":[],"said":"x","kind":"table"}`,
		// on a flow
		`{"page":1,"flow":2}`, `{"page":1,"flow":2,"said":" "}`, `{"page":1,"flow":0,"said":"x"}`, `{"page":1,"flow":2,"said":"x","id":"a"}`,
		`{"page":1,"flow":2,"said":"x","ordered":true}`,
		// over areas
		`{"page":1,"boxes":[],"said":""}`, `{"page":1,"boxes":[]}`, `{"page":1,"boxes":[],"said":"x","flow":2}`, `{"page":1,"boxes":[],"said":"x","id":"a"}`,
		box(`{"at":[0,0,1,1],"said":""}`), box(`{"kind":"","at":[0,0,1,1],"said":""}`), box(`{"kind":"text","said":""}`),
		box(`{"kind":"text","at":[0,0,1],"said":""}`), box(`{"kind":"text","at":[0,0,1,1,1],"said":""}`), box(`{"kind":"text","at":[0,0,1,null],"said":""}`),
		box(`{"kind":"text","at":[-0.1,0,1,1],"said":""}`), box(`{"kind":"text","at":[0,0,1.1,1],"said":""}`), box(`{"kind":"text","at":[0,0,0,1],"said":""}`),
		box(`{"kind":"text","at":[0,0,1,0],"said":""}`), box(`{"kind":"text","at":[0,0,1,"1"],"said":""}`),
		box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on"}`), box(`{"kind":"text","at":[0,0,1,1],"said":"","to":2}`),
		box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"under","to":2}`), box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":"A"}`),
		box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":"B"}`), box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":0}`),
		box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":1.5}`), box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":99999999999999999999}`), box(`{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":true}`),
		box(`{"kind":"text","at":[0,0,1,1],"said":"","x":1}`),
		`{"page":1,"boxes":[{"kind":"text","at":[0,0,1,1],"said":""}],"said":"","ordered":true}`,
		box(strings.TrimSuffix(strings.Repeat(`{"kind":"text","at":[0,0,1,1],"said":""},`, 53), ",")),
	} {
		out, target, err := Read([]byte(in))
		var refused Refusal
		if !errors.As(err, &refused) || refused.Why == "" {
			t.Errorf("Read(%s) = %s, %q, %v; want a Refusal", in, out, target, err)
		}
	}
}

func TestReadTakesTheMostBoxesAndLettersThemAsTheCLIDoes(t *testing.T) {
	boxes := strings.TrimSuffix(strings.Repeat(`{"kind":"text","at":[0,0,1,1],"said":""},`, MaxBoxes-1), ",")
	in := `{"page":1,"boxes":[` + boxes + `,{"kind":"text","at":[0,0,1,1],"said":"","as":"on","to":"AY"}],"said":""}`
	if _, _, err := Read([]byte(in)); err != nil {
		t.Errorf("Read of %d boxes, the last on box AY: %v", MaxBoxes, err)
	}
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 51: "AZ"} {
		if got := letter(i); got != want {
			t.Errorf("letter(%d) = %q, want %q", i, got, want)
		}
	}
}

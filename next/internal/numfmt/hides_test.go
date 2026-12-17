package numfmt

import "testing"

func TestHides(t *testing.T) {
	codes := map[int]string{164: ";;;", 165: "0;-0;;", 166: "0;;", 167: `;;;"x"`, 168: ";;", 169: `"a;b;c;"0`}
	for _, c := range []struct {
		id           int
		text, number bool
	}{{0, false, false}, {164, true, true}, {165, true, false}, {166, false, false}, {167, false, true}, {168, false, true}, {169, false, false}} {
		if text, number := Hides(c.id, codes, true), Hides(c.id, codes, false); text != c.text || number != c.number {
			t.Errorf("%q hides a text %v, a number %v; want %v, %v", codes[c.id], text, number, c.text, c.number)
		}
	}
}

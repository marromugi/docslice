package pytext

import "testing"

func TestEmphasis(t *testing.T) {
	Emphasis = true
	defer func() { Emphasis = false }()
	b, u := Marks{Bold: true}, Marks{Bold: true, Underlined: true}
	for _, c := range []struct {
		name string
		runs []Run
		want string
	}{
		{"a part", []Run{{"長さは", Marks{}}, {"15文字", u}, {"以上", b}}, "長さは<b><u>15文字</u>以上</b>"},
		{"all of it", []Run{{"長さは", b}, {"15文字", b}}, "長さは15文字"},
		{"all but a space", []Run{{"長さは", b}, {" ", Marks{}}}, "長さは "},
	} {
		Uneven([][]Run{c.runs})
		if got := Marked(c.runs); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

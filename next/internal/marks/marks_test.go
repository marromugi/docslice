package marks_test

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"slices"
	"testing"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/marks"
	"github.com/marromugi/docslice/internal/model"
)

type op struct {
	Op       string
	Box      [4]float64
	N        int
	Kind     string
	Doubtful bool
}

type kept struct {
	Colors map[string]string
	RGB    map[string][3]uint8
	Cases  []struct {
		W, H  int
		Scale float64
		Ops   []op
		Px    string
	}
}

// testdata/marks.json was made by make_testdata.py on the python branch.
func load(t *testing.T) kept {
	t.Helper()
	data, err := os.ReadFile("testdata/marks.json")
	if err != nil {
		t.Fatal(err)
	}
	var k kept
	if err := json.Unmarshal(data, &k); err != nil {
		t.Fatal(err)
	}
	return k
}

func pixels(t *testing.T, packed string) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(packed)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	px, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return px
}

func TestColorsAreTheFirstImplementations(t *testing.T) {
	k := load(t)
	for _, gone := range []string{"?", "omit"} { // a person's box had a kind
		delete(k.Colors, gone)
		delete(k.RGB, gone)
	}
	if len(k.Colors) != len(marks.Colors) {
		t.Errorf("%d colors, want %d", len(marks.Colors), len(k.Colors))
	}
	for kind, want := range k.Colors {
		if marks.Colors[kind] != want {
			t.Errorf("Colors[%q] = %q, want %q", kind, marks.Colors[kind], want)
		}
	}
	for kind, want := range k.RGB {
		if got := marks.Color(kind); got != canvas.Color(want) {
			t.Errorf("Color(%q) = %v, want %v", kind, got, want)
		}
	}
}

// An area is marked to the pixel as the first implementation marks it. The cases with a person's box, or
// with the kind only such a box had, are not run.
func TestAreasAreMarkedAsTheFirstImplementations(t *testing.T) {
	ran := 0
	for i, c := range load(t).Cases {
		if slices.ContainsFunc(c.Ops, func(o op) bool { return o.Op != "area" || o.Kind == "omit" }) {
			continue
		}
		ran++
		pw, ph := int(float64(c.W)*c.Scale), int(float64(c.H)*c.Scale)
		px := make([]byte, pw*ph*3)
		for k := range px {
			px[k] = 255
		}
		cv := &canvas.Canvas{W: pw, H: ph, Px: px, Scale: c.Scale}
		for _, o := range c.Ops {
			box := model.Box{X: o.Box[0], Y: o.Box[1], W: o.Box[2], H: o.Box[3]}
			marks.Area(cv, box, o.N, o.Kind, o.Doubtful)
		}
		want := pixels(t, c.Px)
		if len(want) != len(cv.Px) {
			t.Fatalf("case %d: %d bytes, want %d", i, len(cv.Px), len(want))
		}
		differ := 0
		for k := 0; k < len(want); k += 3 {
			if !bytes.Equal(want[k:k+3], cv.Px[k:k+3]) {
				differ++
			}
		}
		if differ > 0 {
			t.Errorf("case %d (%v): %d pixels differ", i, c.Ops, differ)
		}
	}
	if ran == 0 {
		t.Error("no case was run")
	}
}

func TestAPersonsBoxIsAThickDarkFrame(t *testing.T) {
	px := bytes.Repeat([]byte{255}, 60*60*3)
	cv := &canvas.Canvas{W: 60, H: 60, Px: px, Scale: 1}
	marks.Person(cv, model.Box{X: 10, Y: 10, W: 40, H: 40}, "A")
	at := func(x, y int) [3]byte { return [3]byte(cv.Px[(y*60+x)*3:]) }
	if dark := [3]byte{17, 24, 39}; at(30, 9) != dark || at(30, 50) != dark || at(9, 30) != dark {
		t.Errorf("the frame is %v %v %v, want %v", at(30, 9), at(30, 50), at(9, 30), dark)
	}
	if at(40, 40) != [3]byte{255, 255, 255} {
		t.Error("the inside of the box is painted")
	}
}

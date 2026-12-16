package steps

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/marks"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/pynum"
	"github.com/marromugi/docslice/internal/sheetfacts"
	"github.com/marromugi/docslice/internal/slidefacts"
	"github.com/marromugi/docslice/internal/work"
)

// What a person writes of a built page, of the whole of it or of boxes drawn on it, is kept for the agent, which follows
// it by writing page.md again. How the page is divided into areas is neither asked of it nor told with it.

// PageSaid is what a person wrote of a page, as it is kept.
type PageSaid struct {
	Page int
	work.Words
}

// wordCols is how many columns the squares of a box's range are counted in: what crop, look and find take when no
// --cols is given.
const wordCols = 12

// maxBoxes is how many boxes a page's words hold, as in the app: their letters go from A to AZ.
const maxBoxes = 52

// saidOfPage keeps a reply on a page: what was written of the whole page and of each box drawn on it.
func saidOfPage(file string, folder work.Folder, drawerName string, page int, r pyjson.Object) (*PageSaid, error) {
	for _, m := range r { // a reply of an older app holds more, which would be lost
		if m.Key != "page" && m.Key != "said" && m.Key != "lines" && m.Key != "boxes" {
			return nil, refuse("words on a page hold page, said, lines and boxes, and no %s", m.Key)
		}
	}
	said := textOf(r, "said")
	out := folder.Page(page)
	if !exists(filepath.Join(out, work.PageFile)) {
		return nil, notFound(filepath.Join(out, work.PageFile))
	}
	lines, err := linesOf(r)
	if err != nil {
		return nil, err
	}
	one := work.Words{Said: said, Lines: lines, Boxes: []work.Place{}}
	list, isList := r.Lookup("boxes").([]any)
	if _, has := r.Get("boxes"); has && !isList {
		return nil, refuse("boxes is a list")
	}
	if len(list) > maxBoxes {
		return nil, refuse("a page holds %d boxes at most, and these are %d", maxBoxes, len(list))
	}
	written := said != "" || len(lines) > 0
	for _, v := range list {
		b, _ := v.(pyjson.Object)
		written = written || textOf(b, "said") != ""
	}
	if !written {
		return nil, refuse("nothing was written, of the page, of lines or of a box")
	}
	if len(list) == 0 {
		return keepWords(folder, page, one, nil)
	}
	rd, d, err := openUnchanged(drawerName, file, folder)
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	pg, err := rd.Page(page)
	if err != nil {
		return nil, err
	}
	pic, err := d.Picture(file, page)
	if err != nil {
		return nil, err
	}
	w, h := pic.Size()
	for i, v := range list {
		letter := slidefacts.ColName(i)
		b, _ := v.(pyjson.Object)
		for _, m := range b {
			if m.Key != "at" && m.Key != "said" {
				return nil, refuse("box %s holds at and said, and no %s", letter, m.Key)
			}
		}
		at := b.List("at")
		if len(at) != 4 {
			return nil, refuse("box %s needs at, its left, top, width and height", letter)
		}
		var f [4]float64
		for k := range f {
			var isNumber bool
			if f[k], isNumber = number(at[k]); !isNumber || !(f[k] >= 0 && f[k] <= 1) {
				return nil, refuse("box %s: its place is four parts of the page, each from 0 to 1", letter)
			}
		}
		box := model.Box{X: round1(f[0] * w), Y: round1(f[1] * h), W: round1(f[2] * w), H: round1(f[3] * h)}
		one.Boxes = append(one.Boxes, work.Place{Letter: letter, Box: [4]float64{box.X, box.Y, box.W, box.H}, Range: covered(pg, box), Said: textOf(b, "said")})
	}
	return keepWords(folder, page, one, pic)
}

// linesOf reads the lines of page.md a reply is on.
func linesOf(r pyjson.Object) ([]work.Passage, error) {
	list, isList := r.Lookup("lines").([]any)
	if _, has := r.Get("lines"); has && !isList {
		return nil, refuse("lines is a list")
	}
	if len(list) > maxBoxes {
		return nil, refuse("a page holds words on %d places at most, and these are %d", maxBoxes, len(list))
	}
	out := []work.Passage{}
	for i, v := range list {
		l, _ := v.(pyjson.Object)
		for _, m := range l {
			if m.Key != "from" && m.Key != "to" && m.Key != "text" && m.Key != "said" {
				return nil, refuse("lines %d hold from, to, text and said, and no %s", i+1, m.Key)
			}
		}
		from, hasFrom := l.Int("from")
		to, hasTo := l.Int("to")
		one := work.Passage{From: from, To: to, Text: l.Text("text"), Said: textOf(l, "said")}
		if !hasFrom || !hasTo || from < 1 || to < from || one.Text == "" || one.Said == "" {
			return nil, refuse("lines %d need from and to, lines of page.md from 1, their text, and said", i+1)
		}
		out = append(out, one)
	}
	return out, nil
}

// TakenWords is what taking a file of a person's words made.
type TakenWords struct {
	Replies int
	Words   []PageSaid
	Refused []string // each with why
}

// TakeWords keeps what a person wrote of pages, for the agent to follow in page.md. It changes no page.
func TakeWords(file string, folder work.Folder, drawerName string, data []byte) (*TakenWords, error) {
	replies, err := repliesOf(file, folder, drawerName, data)
	if err != nil {
		return nil, err
	}
	out := &TakenWords{Replies: len(replies)}
	for _, v := range replies {
		r, _ := v.(pyjson.Object)
		page, err := whole(r, "page")
		if err == nil {
			var one *PageSaid
			if one, err = saidOfPage(file, folder, drawerName, page, r); err == nil {
				out.Words = append(out.Words, *one)
				continue
			}
		}
		out.Refused = append(out.Refused, "p"+shownOr(r, "page")+": "+err.Error())
	}
	return out, nil
}

// keepWords adds one to the page's words, with pic, the page, when boxes were drawn on it. The same words sent again
// take the place of those kept, and are to be followed again.
func keepWords(folder work.Folder, page int, one work.Words, pic *canvas.Canvas) (*PageSaid, error) {
	out := folder.Page(page)
	kept, err := work.PageWords(out)
	if err != nil {
		return nil, err
	}
	last := 0
	others := kept[:0:0]
	for _, w := range kept {
		last = max(last, w.N)
		if w.Said != one.Said || !slices.EqualFunc(w.Boxes, one.Boxes, sameBox) || !slices.Equal(w.Lines, one.Lines) {
			others = append(others, w)
		}
	}
	one.N = last + 1
	if pic != nil {
		one.Picture = fmt.Sprintf("words_%d.png", one.N)
		c := pic.Copy()
		for i := range one.Boxes {
			b := &one.Boxes[i]
			box := model.Box{X: b.Box[0], Y: b.Box[1], W: b.Box[2], H: b.Box[3]}
			b.Picture = fmt.Sprintf("words_%d_%s.png", one.N, b.Letter)
			if err := pic.Crop(box).Save(filepath.Join(out, b.Picture)); err != nil {
				return nil, err
			}
			marks.Person(c, box, b.Letter)
		}
		if err := c.Save(filepath.Join(out, one.Picture)); err != nil {
			return nil, err
		}
	}
	if err := work.KeepWords(out, append(others, one)); err != nil {
		return nil, err
	}
	return &PageSaid{page, one}, nil
}

// sameBox says whether a person drew the same box and wrote the same of it.
func sameBox(a, b work.Place) bool {
	a.Picture, b.Picture = "", ""
	return a == b
}

// markFollowed marks words followed, up to the one numbered last.
func markFollowed(kept []work.Words, last int) error {
	there := false
	ns := make([]string, len(kept))
	for i := range kept {
		w := &kept[i]
		ns[i] = fmt.Sprint(w.N)
		there = there || w.N == last
		w.Followed = w.Followed || w.N <= last
	}
	if !there {
		return refuse("the page has no words %d; it has: %s", last, orNone(ns))
	}
	return nil
}

// covered returns the range crop, look and find take for a box.
func covered(page *model.Page, box model.Box) string {
	if c := page.Cells; c != nil {
		at := func(v float64, edges []float64) int {
			return max(0, min(len(edges)-2, sort.Search(len(edges), func(i int) bool { return edges[i] > v })-1))
		}
		return sheetfacts.RangeName(model.Span{R1: at(box.Y, c.Ys), C1: at(box.X, c.Xs), R2: at(box.Y+box.H-0.01, c.Ys), C2: at(box.X+box.W-0.01, c.Xs)})
	}
	cell := page.Width / wordCols
	lastRow := int(pynum.CeilDiv(page.Height, cell)) - 1
	square := func(x, y float64) string {
		return fmt.Sprintf("%s%d", slidefacts.ColName(min(wordCols-1, int(pynum.FloorDiv(max(0, x), cell)))), min(lastRow, int(pynum.FloorDiv(max(0, y), cell)))+1)
	}
	from, to := square(box.X, box.Y), square(box.X+box.W-0.01, box.Y+box.H-0.01)
	if from == to {
		return from
	}
	return from + ":" + to
}

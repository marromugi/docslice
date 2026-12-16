package steps

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/marks"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/pynum"
	"github.com/marromugi/docslice/internal/pytext"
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
		if m.Key != "page" && m.Key != "said" && m.Key != "boxes" {
			return nil, refuse("words on a page hold page, said and boxes, and no %s", m.Key)
		}
	}
	said := textOf(r, "said")
	out := folder.Page(page)
	if !exists(filepath.Join(out, work.PageFile)) {
		return nil, notFound(filepath.Join(out, work.PageFile))
	}
	one := work.Words{Said: said, Boxes: []work.Place{}}
	list, isList := r.Lookup("boxes").([]any)
	if _, has := r.Get("boxes"); has && !isList {
		return nil, refuse("boxes is a list")
	}
	if len(list) > maxBoxes {
		return nil, refuse("a page holds %d boxes at most, and these are %d", maxBoxes, len(list))
	}
	written := said != ""
	for _, v := range list {
		b, _ := v.(pyjson.Object)
		written = written || textOf(b, "said") != ""
	}
	if !written {
		return nil, refuse("nothing was written, of the page or of a box")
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

// noteOnDoubt keeps what a person wrote beside a doubt as words on the page, whether or not the doubt is still open.
// what is the doubt as the person read it, "" when the reply does not say.
func noteOnDoubt(folder work.Folder, page int, id, what, note string) (*PageSaid, error) {
	out := folder.Page(page)
	open, err := openDoubts(out)
	if err != nil {
		return nil, err
	}
	on := &work.Asked{ID: id, What: what}
	for _, o := range open {
		if o.Text("id") == id && (what == "" || o.Text("what") == what) {
			on.What, on.Picture = o.Text("what"), doubtPictureFile(id)
		}
	}
	return keepWords(folder, page, work.Words{Said: note, Boxes: []work.Place{}, Doubt: on}, nil)
}

func doubtPictureFile(id string) string { return "doubt_" + id + ".png" }

// answerAsWords keeps an answer to an open doubt of a page changed by hand as words on the page.
func answerAsWords(folder work.Folder, ask AnswerAsk) (*PageSaid, error) {
	out := folder.Page(ask.Page)
	open, err := openDoubts(out)
	if err != nil {
		return nil, err
	}
	var dd pyjson.Object
	ids := make([]string, len(open))
	for i, o := range open {
		if ids[i] = o.Text("id"); ids[i] == ask.Doubt {
			dd = o
		}
	}
	if dd == nil {
		return nil, refuse("p%d has no open doubt %s; open: %s", ask.Page, pytext.Repr(ask.Doubt), orNone(ids))
	}
	v, err := answerTo(dd, ask)
	if err != nil {
		return nil, err
	}
	rep, err := report(out)
	if err != nil {
		return nil, err
	}
	said, err := inWords(v, dd, rep)
	if err != nil {
		return nil, err
	}
	on := &work.Asked{ID: ask.Doubt, What: dd.Text("what"), Picture: doubtPictureFile(ask.Doubt)}
	return keepWords(folder, ask.Page, work.Words{Said: said, Boxes: []work.Place{}, Doubt: on}, nil)
}

// inWords says an answer to a doubt so that it can be followed in page.md, where areas have no numbers.
func inWords(v doubt.Answer, dd, rep pyjson.Object) (string, error) {
	switch v.Choice {
	case kinds.Accept, kinds.AcceptAll:
		return "今のままでよい", nil
	case kinds.Merge:
		return "1 つにまとめる", nil
	case kinds.Drop, kinds.Omit:
		return "文書に出さない", nil
	case kinds.SetKind:
		for _, k := range kinds.All {
			if k.Key == v.Kind {
				return k.Name + "として書く", nil
			}
		}
	case kinds.Into:
		for _, a := range rep.List("areas") {
			if o, _ := a.(pyjson.Object); o.Lookup("n") == v.Area {
				return fmt.Sprintf("「%s」の所（%s）に入れる", o.Text("label"), pyjson.Dump(o.Lookup("box"))), nil
			}
		}
		return "", refuse("no area %d on this page", v.Area)
	case kinds.Set:
		for _, o := range dd.List("options") {
			if one, _ := o.(pyjson.Object); one.Text("value") == v.Value {
				return one.Text("says"), nil
			}
		}
		return v.Value, nil
	}
	return v.Choice, nil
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
		if w.Said != one.Said || !slices.EqualFunc(w.Boxes, one.Boxes, sameBox) || !sameDoubt(w.Doubt, one.Doubt) {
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

// sameDoubt says whether words are on the same doubt, or both on none.
func sameDoubt(a, b *work.Asked) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ID == b.ID && a.What == b.What
}

// followedUpTo marks a page's words followed, up to the one numbered last, and takes the doubts they answered off the
// page's report.
func followedUpTo(out string, last int) error {
	kept, err := work.PageWords(out)
	if err != nil {
		return err
	}
	there, answered := false, map[[2]string]bool{} // by id and what: a page built again can give the id to another doubt
	for i := range kept {
		w := &kept[i]
		there = there || w.N == last
		if w.N > last {
			continue
		}
		w.Followed = true
		if w.Doubt != nil {
			answered[[2]string{w.Doubt.ID, w.Doubt.What}] = true
		}
	}
	if !there {
		ns := make([]string, len(kept))
		for i, w := range kept {
			ns[i] = fmt.Sprint(w.N)
		}
		return refuse("the page has no words %d; it has: %s", last, orNone(ns))
	}
	if len(answered) > 0 {
		rep, err := report(out)
		if err != nil {
			return err
		}
		open := []any{}
		for _, v := range rep.List("doubts") {
			if dd, _ := v.(pyjson.Object); !answered[[2]string{dd.Text("id"), dd.Text("what")}] {
				open = append(open, v)
			}
		}
		if err := work.WriteJSON(filepath.Join(out, work.ReportFile), rep.Set("doubts", open)); err != nil {
			return err
		}
	}
	return work.KeepWords(out, kept)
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

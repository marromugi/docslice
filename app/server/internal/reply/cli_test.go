package reply

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marromugi/docslice/app/internal/clitest"
	"github.com/marromugi/docslice/app/internal/work"
)

// Read is held to the real CLI, on one document. Skips where the CLI can't draw sheets.
func TestReadAgainstTheCLI(t *testing.T) {
	built := clitest.Build(t).BuildBook(t)
	t.Run("what Read took", func(t *testing.T) { takesWhatReadTook(t, built) })
	t.Run("what Read refuses", func(t *testing.T) { onWhatReadRefuses(t, built) })
	t.Run("what only Read takes", func(t *testing.T) { onWhatOnlyReadTakes(t, built) })
	t.Run("the areas a box is over", func(t *testing.T) { overTheAreasTheScreenSays(t, built) })
}

// What Read takes and WriteSent writes, the CLI takes as it is: each reply is kept where its kind is, with what it said,
// and boxes land in area_feedback.json with every member they were sent with.
func takesWhatReadTook(t *testing.T, built clitest.Document) {
	for _, c := range pagesWrote {
		t.Run(c.target, func(t *testing.T) {
			t.Parallel()
			out, _, err := Read([]byte(c.in))
			if err != nil {
				t.Fatalf("Read(%s): %v", c.in, err)
			}
			doc := built.Copy(t)
			got, err := doc.Answer(t, send(t, doc, out))
			if err != nil || got.Replies != 1 || got.Refused != 0 || got.LeftOpen != 0 {
				t.Fatalf("the CLI did not take %s: %v\n%s", out, err, got.Printed)
			}
			var sent struct {
				overAreas
				ID     string
				Answer string
				Area   int
				Kind   string
				Flow   int
			}
			if err := json.Unmarshal(out, &sent); err != nil {
				t.Fatal(err)
			}
			switch {
			case sent.Boxes != nil:
				if len(got.OnAreas) != 1 {
					t.Fatalf("%s was not taken as boxes:\n%s", out, got.Printed)
				}
				landed(t, doc, sent.overAreas)
			case sent.Flow != 0:
				var kept []struct {
					Page, Flow int
					Said       string
				}
				if len(got.OnFlows) == 1 {
					doc.ReadJSON(t, "feedback.json", &kept)
				}
				if len(kept) != 1 || kept[0].Page != sent.Page || kept[0].Flow != sent.Flow || kept[0].Said != sent.Said {
					t.Errorf("%s was kept under its flow as %+v:\n%s", out, kept, got.Printed)
				}
			default:
				var kept struct {
					Answers map[string]answer
					Notes   map[string]string
				}
				doc.ReadJSON(t, fmt.Sprintf("p%d/answers.json", sent.Page), &kept)
				if sent.Answer == "" {
					if len(got.Noted) != 1 || kept.Notes[sent.ID] != sent.Said {
						t.Errorf("%s was kept beside its doubt as %q:\n%s", out, kept.Notes[sent.ID], got.Printed)
					}
					return
				}
				want := answer{Choice: sent.Answer, Area: sent.Area, Kind: sent.Kind}
				if sent.Answer == "2" || sent.Answer == "A=1" { // the doubt's second option, by number and written out
					want = answer{Choice: "set", Value: "A=1"}
				}
				if got.Answers != 1 || kept.Answers[sent.ID] != want {
					t.Errorf("%s was kept as %+v, want %+v:\n%s", out, kept.Answers[sent.ID], want, got.Printed)
				}
			}
		})
	}
}

// answer is an answer to a doubt as WORK/pN/answers.json keeps it.
type answer struct {
	Choice string
	Area   int
	Kind   string
	Value  string
}

// landed checks that area_feedback.json holds sent and nothing else.
func landed(t *testing.T, doc clitest.Document, sent overAreas) {
	t.Helper()
	kept := doc.AreaFeedback(t)
	if len(kept) != 1 {
		t.Fatalf("area_feedback.json holds %d pages, want the one sent", len(kept))
	}
	k := kept[0]
	if k.Page != sent.Page || k.Said != sent.Said || k.Ordered != sent.Ordered || len(k.Boxes) != len(sent.Boxes) {
		t.Fatalf("area_feedback.json holds page %d said %q ordered %t of %d boxes; sent page %d said %q ordered %t of %d boxes",
			k.Page, k.Said, k.Ordered, len(k.Boxes), sent.Page, sent.Said, sent.Ordered, len(sent.Boxes))
	}
	size := doc.PageSize(t, sent.Page)
	for i, b := range sent.Boxes {
		kb := k.Boxes[i]
		if kb.Letter != letter(i) || kb.Kind != b.Kind || kb.Said != b.Said || kb.Reshape != b.Reshape || kb.As != b.As || string(kb.To) != string(b.To) {
			t.Errorf("box %d landed as %+v (to %s), sent as %+v (to %s)", i, kb, kb.To, b, b.To)
		}
		for j, at := range b.At {
			if want := at * size[j%2]; math.Abs(kb.Box[j]-want) > 0.051 { // kept to one decimal
				t.Errorf("box %d landed at %v, sent at %v of a page of %v", i, kb.Box, b.At, size)
				break
			}
		}
	}
}

// What the CLI does with each reply Read refuses. One the CLI comes to treat otherwise moves to another list.
func onWhatReadRefuses(t *testing.T, built clitest.Document) {
	for _, list := range []struct {
		name                     string
		refused, leftOpen, taken int
		in                       []string
	}{{"both refuse", 1, 0, 0, bothRefuse}, {"left open", 0, 1, 0, leftOpen}, {"only Read refuses", 0, 0, 1, onlyReadRefuses}} {
		for _, in := range list.in {
			t.Run(list.name, func(t *testing.T) {
				t.Parallel()
				doc := built.Copy(t)
				// Written as it is: WriteSent writes only what is JSON.
				file := filepath.Join(t.TempDir(), "replies.json")
				if err := os.WriteFile(file, []byte("["+in+"]"), 0o600); err != nil {
					t.Fatal(err)
				}
				got, err := doc.Answer(t, file)
				if err != nil { // refused with the whole file
					got.Refused = 1
				}
				taken := got.Answers + len(got.Noted) + len(got.OnFlows) + len(got.OnAreas)
				if got.Refused != list.refused || got.LeftOpen != list.leftOpen || taken != list.taken {
					t.Errorf("%s: refused %d, left open %d, taken %d; want %d, %d, %d\n%s", in,
						got.Refused, got.LeftOpen, taken, list.refused, list.leftOpen, list.taken, got.Printed)
				}
			})
		}
	}
}

// Read takes an answer without the area or kind it needs, and a kind the CLI does not know. The CLI refuses such an
// answer, and keeps a box of such a kind as ?, the kind of a box nothing was chosen for.
func onWhatOnlyReadTakes(t *testing.T, built clitest.Document) {
	take := func(in string) (clitest.Document, clitest.Taken) {
		t.Helper()
		out, _, err := Read([]byte(in))
		if err != nil {
			t.Fatalf("Read(%s): %v", in, err)
		}
		doc := built.Copy(t)
		got, err := doc.Answer(t, send(t, doc, out))
		if err != nil {
			t.Fatalf("%v\n%s", err, got.Printed)
		}
		return doc, got
	}
	for _, in := range []string{`{"page":1,"id":"kind-3","answer":"kind","kind":"zzz"}`, `{"page":1,"id":"kind-3","answer":"kind"}`, `{"page":1,"id":"loose","answer":"into"}`} {
		if _, got := take(in); got.Refused != 1 {
			t.Errorf("the CLI did not refuse %s:\n%s", in, got.Printed)
		}
	}
	doc, got := take(overPage1(boxOf("zzz")))
	if len(got.OnAreas) != 1 {
		t.Fatalf("a box of an unknown kind was not taken:\n%s", got.Printed)
	}
	if kept := doc.AreaFeedback(t); len(kept) != 1 || len(kept[0].Boxes) != 1 || kept[0].Boxes[0].Kind != "?" {
		t.Errorf("a box of an unknown kind landed as %+v, want it of kind ?", kept)
	}
}

// The areas the CLI says each box is over are the ones testdata/over.json gives. The screen's overlapped.test.ts asks the
// same of what tells a person that a box is over no area.
func overTheAreasTheScreenSays(t *testing.T, built clitest.Document) {
	data, err := os.ReadFile("testdata/over.json")
	if err != nil {
		t.Fatal(err)
	}
	type area struct {
		N   int         `json:"n"`
		Box *[4]float64 `json:"box"`
	}
	var examples struct {
		Page int
		Size [2]float64
		Sets []struct {
			AreasAre string `json:"areas_are"`
			Built    bool   // else they are put in place of those built
			Areas    []area
			Boxes    []struct {
				Is   string
				At   [4]float64
				Over []int
			}
		}
	}
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	if size := built.PageSize(t, examples.Page); size != examples.Size {
		t.Fatalf("page %d is %v, the examples are on one of %v", examples.Page, size, examples.Size)
	}
	for _, set := range examples.Sets {
		doc := built.Copy(t)
		report := fmt.Sprintf("p%d/doubts.json", examples.Page)
		if set.Built {
			var page struct{ Areas []area }
			doc.ReadJSON(t, report, &page)
			if !reflect.DeepEqual(page.Areas, set.Areas) {
				t.Fatalf("the areas of page %d are %s, the examples have %s", examples.Page, marshal(t, page.Areas), marshal(t, set.Areas))
			}
		} else {
			var page map[string]any
			doc.ReadJSON(t, report, &page)
			page["areas"] = set.Areas
			if err := os.WriteFile(filepath.Join(doc.Work, report), marshal(t, page), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		sent := overAreas{Page: examples.Page}
		for _, b := range set.Boxes {
			sent.Boxes = append(sent.Boxes, drawn{Kind: "?", At: b.At})
		}
		out, _, err := Read(marshal(t, sent))
		if err != nil {
			t.Fatal(err)
		}
		got, err := doc.Answer(t, send(t, doc, out))
		if err != nil || got.Refused != 0 {
			t.Fatalf("%s: the CLI did not take the boxes in: %v\n%s", set.AreasAre, err, got.Printed)
		}
		kept := doc.AreaFeedback(t)
		if len(kept) != 1 || len(kept[0].Boxes) != len(set.Boxes) {
			t.Fatalf("areas %s: area_feedback.json holds %+v, want one page of %d boxes", set.AreasAre, kept, len(set.Boxes))
		}
		for i, b := range kept[0].Boxes {
			if want := set.Boxes[i]; !slices.Equal(b.Over, want.Over) {
				t.Errorf("areas %s, the box that is %q: over %v, want %v", set.AreasAre, want.Is, b.Over, want.Over)
			}
		}
	}
}

func marshal(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// send writes replies into doc's WORK as the app does when they are sent, and returns the file's path.
func send(t *testing.T, doc clitest.Document, replies ...json.RawMessage) string {
	t.Helper()
	folder, err := work.Open(doc.Work)
	if err != nil {
		t.Fatal(err)
	}
	defer folder.Close()
	name, err := folder.WriteSent(1, replies)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(doc.Work, filepath.FromSlash(name))
}

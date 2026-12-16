package reply

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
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
}

// What Read takes and WriteSent writes, the CLI takes as it is: each reply is kept where its kind is, with what it said,
// and words on a page land in its words.json with every box and what was written of it.
func takesWhatReadTook(t *testing.T, built clitest.Document) {
	for _, c := range screenWrites {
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
				pageWords
				ID     string
				Answer string
				Area   int
				Kind   string
			}
			if err := json.Unmarshal(out, &sent); err != nil {
				t.Fatal(err)
			}
			switch {
			case sent.ID == "":
				if len(got.Words) != 1 || got.Words[0].Page != sent.Page || got.Words[0].N != 1 {
					t.Fatalf("%s was not taken as words on its page:\n%s", out, got.Printed)
				}
				landed(t, doc, sent.pageWords)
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

// landed checks that the page's words.json holds sent and nothing else.
func landed(t *testing.T, doc clitest.Document, sent pageWords) {
	t.Helper()
	kept := doc.PageWords(t, sent.Page)
	if len(kept) != 1 {
		t.Fatalf("words.json holds %d of them, want the one sent", len(kept))
	}
	k := kept[0]
	if k.Said != sent.Said || k.Followed || k.Doubt != nil || len(k.Boxes) != len(sent.Boxes) {
		t.Fatalf("words.json holds %+v; sent %+v", k, sent)
	}
	size := doc.PageSize(t, sent.Page)
	for i, b := range sent.Boxes {
		kb := k.Boxes[i]
		if kb.Said != b.Said {
			t.Errorf("box %d landed saying %q, sent saying %q", i, kb.Said, b.Said)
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
				taken := got.Answers + len(got.Noted) + len(got.Words)
				if got.Refused != list.refused || got.LeftOpen != list.leftOpen || taken != list.taken {
					t.Errorf("%s: refused %d, left open %d, taken %d; want %d, %d, %d\n%s", in,
						got.Refused, got.LeftOpen, taken, list.refused, list.leftOpen, list.taken, got.Printed)
				}
			})
		}
	}
}

// Read takes an answer without the area or kind it needs, and a kind the CLI does not know. The CLI refuses them.
func onWhatOnlyReadTakes(t *testing.T, built clitest.Document) {
	for _, in := range []string{`{"page":1,"id":"kind-3","answer":"kind","kind":"zzz"}`, `{"page":1,"id":"kind-3","answer":"kind"}`, `{"page":1,"id":"loose","answer":"into"}`} {
		out, _, err := Read([]byte(in))
		if err != nil {
			t.Fatalf("Read(%s): %v", in, err)
		}
		doc := built.Copy(t)
		if got, err := doc.Answer(t, send(t, doc, out)); err != nil || got.Refused != 1 {
			t.Errorf("the CLI did not refuse %s: %v\n%s", in, err, got.Printed)
		}
	}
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

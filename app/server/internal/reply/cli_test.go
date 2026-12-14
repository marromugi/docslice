package reply

import (
	"encoding/json"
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
	t.Run("a kind the CLI does not know", func(t *testing.T) { onAnUnknownKind(t, built) })
}

// What Read takes and WriteSent writes, the CLI takes as it is: each reply goes where its kind goes, and boxes land in
// area_feedback.json with every member they were sent with.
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
				if len(got.OnFlows) != 1 || got.OnFlows[0].Page != sent.Page || got.OnFlows[0].Area != sent.Flow {
					t.Errorf("%s was not taken as written under its flow:\n%s", out, got.Printed)
				}
			case sent.Answer != "":
				if got.Answers != 1 {
					t.Errorf("%s was not taken as an answer:\n%s", out, got.Printed)
				}
			default:
				if len(got.Noted) != 1 || got.Noted[0].Page != sent.Page || got.Noted[0].Doubt != sent.ID {
					t.Errorf("%s was not taken as written beside its doubt:\n%s", out, got.Printed)
				}
			}
		})
	}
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
		if kb.Letter != letter(i) || kb.Kind != b.Kind || kb.Said != b.Said || kb.As != b.As || string(kb.To) != string(b.To) {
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

// What both refuse leaves nothing taken by the CLI. What only Read refuses, the CLI takes: one it comes to refuse moves
// to the other list.
func onWhatReadRefuses(t *testing.T, built clitest.Document) {
	for _, list := range []struct {
		name  string
		takes bool
		in    []string
	}{{"both refuse", false, bothRefuse}, {"only Read refuses", true, onlyReadRefuses}} {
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
				taken := got.Answers + len(got.Noted) + len(got.OnFlows) + len(got.OnAreas)
				if list.takes != (err == nil && taken == 1) || !list.takes && taken != 0 {
					t.Errorf("the CLI takes %s: %t, want %t (%v)\n%s", in, !list.takes, list.takes, err, got.Printed)
				}
			})
		}
	}
}

// Read takes a kind the CLI does not know. The CLI refuses it as a doubt's answer, and keeps a box of it as ?, the kind
// of a box nothing was chosen for.
func onAnUnknownKind(t *testing.T, built clitest.Document) {
	answer := func(in string) (clitest.Document, clitest.Taken) {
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
	if _, got := answer(`{"page":1,"id":"kind-3","answer":"kind","kind":"zzz"}`); got.Refused != 1 {
		t.Errorf("an answer of an unknown kind was not refused:\n%s", got.Printed)
	}
	doc, got := answer(overPage1(boxOf("zzz")))
	if len(got.OnAreas) != 1 {
		t.Fatalf("a box of an unknown kind was not taken:\n%s", got.Printed)
	}
	if kept := doc.AreaFeedback(t); len(kept) != 1 || len(kept[0].Boxes) != 1 || kept[0].Boxes[0].Kind != "?" {
		t.Errorf("a box of an unknown kind landed as %+v, want it of kind ?", kept)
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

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
}

// What Read takes and WriteSent writes, the CLI takes as it is: it lands in the page's words.json with every line and box
// and what was written of each.
func takesWhatReadTook(t *testing.T, built clitest.Document) {
	for _, c := range screenWrites {
		t.Run(c.target, func(t *testing.T) {
			t.Parallel()
			out, _, err := Read([]byte(c.in))
			if err != nil {
				t.Fatalf("Read(%s): %v", c.in, err)
			}
			var sent pageWords
			if err := json.Unmarshal(out, &sent); err != nil {
				t.Fatal(err)
			}
			doc := built.Copy(t)
			got, err := doc.TakeWords(t, send(t, doc, out))
			if err != nil || got.Refused != 0 || len(got.Words) != 1 || got.Words[0].Page != sent.Page || got.Words[0].N != 1 {
				t.Fatalf("the CLI did not take %s: %v\n%s", out, err, got.Printed)
			}
			landed(t, doc, sent)
		})
	}
}

// landed checks that the page's words.json holds sent and nothing else.
func landed(t *testing.T, doc clitest.Document, sent pageWords) {
	t.Helper()
	kept := doc.PageWords(t, sent.Page)
	if len(kept) != 1 {
		t.Fatalf("words.json holds %d of them, want the one sent", len(kept))
	}
	k := kept[0]
	if k.Said != sent.Said || k.Followed || len(k.Lines) != len(sent.Lines) || len(k.Boxes) != len(sent.Boxes) {
		t.Fatalf("words.json holds %+v; sent %+v", k, sent)
	}
	for i, l := range sent.Lines {
		if k.Lines[i] != clitest.Lines(l) {
			t.Errorf("lines %d landed as %+v, sent as %+v", i, k.Lines[i], l)
		}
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
		name           string
		refused, taken int
		in             []string
	}{{"both refuse", 1, 0, bothRefuse}, {"only Read refuses", 0, 1, onlyReadRefuses}} {
		for _, in := range list.in {
			t.Run(list.name, func(t *testing.T) {
				t.Parallel()
				doc := built.Copy(t)
				// Written as it is: WriteSent writes only what is JSON.
				file := filepath.Join(t.TempDir(), "replies.json")
				if err := os.WriteFile(file, []byte("["+in+"]"), 0o600); err != nil {
					t.Fatal(err)
				}
				got, err := doc.TakeWords(t, file)
				if err != nil { // refused with the whole file
					got.Refused = 1
				}
				if got.Refused != list.refused || len(got.Words) != list.taken {
					t.Errorf("%s: refused %d, taken %d; want %d, %d\n%s", in, got.Refused, len(got.Words), list.refused, list.taken, got.Printed)
				}
			})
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

package work

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func openFolder(t *testing.T, dir string) *Folder {
	t.Helper()
	f, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestWriteSentWritesTheListTheCLIReads(t *testing.T) {
	dir := t.TempDir()
	f := openFolder(t, dir)
	replies := []json.RawMessage{json.RawMessage(`{"page":1,"id":"loose","answer":"omit"}`), json.RawMessage(`{"page":2,"flow":3,"said":"線"}`)}
	name, err := f.WriteSent(2, replies)
	if err != nil {
		t.Fatalf("WriteSent: %v", err)
	}
	if name != "sent/replies-2.json" {
		t.Errorf("WriteSent named %q, want sent/replies-2.json", name)
	}
	data, err := os.ReadFile(filepath.Join(dir, "sent", "replies-2.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("the file is not a JSON list: %v\n%s", err, data)
	}
	want := []map[string]any{{"page": 1.0, "id": "loose", "answer": "omit"}, {"page": 2.0, "flow": 3.0, "said": "線"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the file holds %v, want %v", got, want)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "sent"))
	if err != nil || len(entries) != 1 {
		t.Errorf("sent holds %v, %v; want the one file", entries, err)
	}
	for _, p := range []string{filepath.Join(dir, "sent"), filepath.Join(dir, "sent", "replies-2.json")} {
		if info, err := os.Stat(p); err != nil || info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s: %v, %v; want it readable by its owner only", p, info.Mode(), err)
		}
	}

	if _, err := f.WriteSent(2, replies[:1]); err != nil {
		t.Fatalf("WriteSent again: %v", err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "sent", "replies-2.json")); json.Unmarshal(data, &got) != nil || len(got) != 1 {
		t.Errorf("a second write of the same send left %s, want the one reply", data)
	}
}

func TestWriteSentWritesNothingOutsideTheFolder(t *testing.T) {
	outside := t.TempDir()
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "sent")); err != nil {
		t.Fatal(err)
	}
	f := openFolder(t, dir)
	if name, err := f.WriteSent(1, []json.RawMessage{json.RawMessage(`{}`)}); err == nil {
		t.Errorf("WriteSent through a link out of WORK wrote %s", name)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("the folder outside WORK holds %v, want nothing", entries)
	}
}

func TestAFailedWriteLeavesNoPart(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sent", "replies-1.json", "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	f := openFolder(t, dir)
	if _, err := f.WriteSent(1, []json.RawMessage{json.RawMessage(`{}`)}); err == nil {
		t.Fatal("WriteSent over a folder in the way: no error")
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "sent"))
	if len(entries) != 1 || entries[0].Name() != "replies-1.json" {
		t.Errorf("sent holds %v, want the folder in the way only", entries)
	}
}

func TestWriteSentRefusesAReplyThatIsNotJSON(t *testing.T) {
	dir := t.TempDir()
	f := openFolder(t, dir)
	if name, err := f.WriteSent(1, []json.RawMessage{json.RawMessage(`{"page":`)}); err == nil {
		t.Errorf("WriteSent of a reply that is not JSON wrote %s", name)
	}
	if _, err := os.Stat(filepath.Join(dir, "sent")); !os.IsNotExist(err) {
		t.Errorf("sent after a refused write: %v, want nothing made", err)
	}
}

func TestWriteSentWritesTheListIndentedByOne(t *testing.T) {
	dir := t.TempDir()
	f := openFolder(t, dir)
	if _, err := f.WriteSent(1, []json.RawMessage{json.RawMessage(`{"page":1,"boxes":[]}`)}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "sent", "replies-1.json"))
	if want := "[\n {\n  \"page\": 1,\n  \"boxes\": []\n }\n]\n"; err != nil || string(data) != want {
		t.Errorf("the file holds %q, %v; want %q", data, err, want)
	}
}

func TestWriteSentWritesThroughNoLinkInsideTheFolder(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(dir, "p1", "doubts.json")
	for _, p := range []string{filepath.Join(dir, "p1"), filepath.Join(dir, "sent")} {
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(other, []byte(`{"areas":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "p1", "doubts.json"), filepath.Join(dir, "sent", ".replies-1.json.part")); err != nil {
		t.Fatal(err)
	}
	f := openFolder(t, dir)
	if _, err := f.WriteSent(1, []json.RawMessage{json.RawMessage(`{"page":1,"flow":1,"said":"x"}`)}); err != nil {
		t.Fatalf("WriteSent with a link where its part goes: %v", err)
	}
	if data, _ := os.ReadFile(other); string(data) != `{"areas":[]}` {
		t.Errorf("the file the link led to now holds %s", data)
	}
	if info, err := os.Lstat(filepath.Join(dir, "sent", "replies-1.json")); err != nil || !info.Mode().IsRegular() {
		t.Errorf("the sent file: %v, %v; want a file of its own", info, err)
	}
}

func TestAreaPlacesAreReadBackAsWritten(t *testing.T) {
	dir := t.TempDir()
	f := openFolder(t, dir)
	if got, err := f.AreaPlaces(1); got != nil || err != nil {
		t.Errorf("the places of a send that kept none = %v, %v; want none", got, err)
	}
	if err := f.WriteAreaPlaces(1, AreaPlaces{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sent")); !os.IsNotExist(err) {
		t.Errorf("no places left something in WORK: %v", err)
	}
	want := AreaPlaces{1: {4: {0, 1.5, 20, 30}}, 12: {2: {1, 2, 3, 4}}}
	if err := f.WriteAreaPlaces(1, want); err != nil {
		t.Fatal(err)
	}
	if got, err := f.AreaPlaces(1); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("AreaPlaces = %v, %v; want %v", got, err, want)
	}
	if err := os.WriteFile(filepath.Join(dir, "sent", "areas-1.json"), []byte("["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.AreaPlaces(1); err == nil {
		t.Error("AreaPlaces of a file that is not JSON: no error")
	}
}

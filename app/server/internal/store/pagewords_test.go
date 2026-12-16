package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
)

// A draft written before words on a page took the place of replies on its areas and flows keeps what was written.
func TestOpenTurnsADraftOnAreasAndFlowsIntoWords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(context.Background(), old, migrations()[:5]); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`
		INSERT INTO documents (id, name, work, created_at) VALUES (1, 'a', '/w/a', '2026-12-11T10:00:00Z');
		INSERT INTO feedback_sends (id, document_id, n, at, file) VALUES (1, 1, 1, '2026-12-11T10:00:00Z', 'sent/replies-1.json')`); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		target, reply string
		sent          any
	}{
		{"p1 flow 2", `{"page":1,"flow":2,"said":"線が違う"}`, 1},
		{"p1 doubt a", `{"page":1,"id":"a","said":"メモ"}`, nil},
		{"p1 flow 2", `{"page":1,"flow":2,"said":"矢印が逆"}`, nil},
		{"p1 areas", `{"page":1,"boxes":[{"kind":"table","at":[0,0.25,0.5,1],"said":"表","as":"on","to":2,"toArea":{"kind":"form","box":[10,20,30,40]}},{"kind":"?","at":[0,0,1,1],"said":"","reshape":"行が月"},{"kind":"?","at":[0,0,1,0.5],"said":""}],"said":"全体","ordered":true}`, nil},
		{"p2 areas", `{"page":2,"boxes":[],"said":"前に送ったこのページの領域への指摘は、すべて取り消す","takenBack":true}`, nil},
		{"p4 areas", `{"page":4,"boxes":[{"kind":"table","at":[0,0,1,1],"said":""}],"said":""}`, nil},
		{"p4 flow 1", `{"page":4,"flow":1,"said":"線が足りない"}`, nil},
		{"p3 areas", `{"page":3,"boxes":[],"said":"分けて"}`, nil},
	} {
		if _, err := old.Exec("INSERT INTO feedback_replies (document_id, target, reply, updated_at, send_id) VALUES (1, ?, ?, '2026-12-11T10:00:00Z', ?)", r.target, r.reply, r.sent); err != nil {
			t.Fatal(err)
		}
	}
	old.Close()
	replies, _, err := open(t, path).Feedback(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range replies {
		got[r.Target] = string(r.JSON)
	}
	want := map[string]string{
		"p1 flow 2":  `{"page":1,"flow":2,"said":"線が違う"}`,
		"p1 doubt a": `{"page":1,"id":"a","said":"メモ"}`,
		"p1 words":   `{"page":1,"said":"全体\nA, B, C… の順に読む\nflow_2: 矢印が逆","boxes":[{"at":[0,0.25,0.5,1],"said":"table / on 2 (form [10,20,30,40]) / 表"},{"at":[0,0,1,1],"said":"行が月"},{"at":[0,0,1,0.5],"said":""}]}`,
		"p4 words":   `{"page":4,"said":"flow_1: 線が足りない","boxes":[{"at":[0,0,1,1],"said":"table"}]}`,
		"p3 words":   `{"page":3,"said":"分けて","boxes":[]}`,
	}
	if len(replies) != len(want) || !reflect.DeepEqual(got, want) {
		t.Errorf("the replies are\n%v\nwant\n%v", got, want)
	}
}

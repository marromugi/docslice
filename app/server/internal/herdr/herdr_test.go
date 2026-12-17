package herdr

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// A fakeHerdr answers on a unix socket the way herdr 0.9.5 does: one request line per connection, one answer line.
type fakeHerdr struct {
	socket string
	answer func(method string) string // the answer's body after the id: `"result":{...}` or `"error":{...}`

	mu    sync.Mutex
	lines []string // each request line as it came, newline included, one per connection
}

func newFakeHerdr(t *testing.T, answer func(method string) string) *fakeHerdr {
	t.Helper()
	// macOS caps a socket's path near 104 bytes, and t.TempDir's is longer.
	dir, err := os.MkdirTemp("", "h")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	f := &fakeHerdr{socket: filepath.Join(dir, "herdr.sock"), answer: answer}
	l, err := net.Listen("unix", f.socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go f.serve(conn)
		}
	}()
	return f
}

func (f *fakeHerdr) serve(conn net.Conn) {
	defer conn.Close()
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return
	}
	f.mu.Lock()
	f.lines = append(f.lines, line)
	f.mu.Unlock()
	var req struct {
		ID     string `json:"id"`
		Method string `json:"method"`
	}
	if json.Unmarshal([]byte(line), &req) != nil {
		return
	}
	id, _ := json.Marshal(req.ID)
	conn.Write([]byte(`{"id":` + string(id) + `,` + f.answer(req.Method) + "}\n"))
}

func (f *fakeHerdr) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.lines...)
}

// Answers as herdr 0.9.5 gave them, cut to the fields the client reads and a few it doesn't.
var answers = map[string]string{
	"workspace.create":  `"result":{"type":"workspace_created","workspace":{"workspace_id":"w1"},"tab":{"tab_id":"w1:t1"},"root_pane":{"pane_id":"w1:p1","workspace_id":"w1","agent_status":"unknown","revision":0}}`,
	"agent.start":       `"result":{"type":"agent_started","agent":{"name":"docslice-1","agent_status":"unknown","pane_id":"w1:p1","launch_pending":true,"state_change_seq":0},"argv":["claude"]}`,
	"agent.list":        `"result":{"type":"agent_list","agents":[{"name":"docslice-1","agent":"claude","agent_status":"done","pane_id":"w1:p1","state_change_seq":4,"completion_seq":4},{"name":null,"agent_status":"working","pane_id":"w2:p1","state_change_seq":1}]}`,
	"agent.explain":     `"result":{"type":"agent_explain","explain":{"agent":"claude","evaluated_rules":[],"fallback_reason":null,"matched_rule":{"id":"live_prompt_box","priority":950,"region":"prompt_box_body","state":"idle"},"state":"idle"}}`,
	"agent.prompt":      `"result":{"type":"agent_prompted","agent":{"name":"docslice-1","agent_status":"working","pane_id":"w1:p1","state_change_seq":2,"completion_seq":null}}`,
	"pane.close":        `"result":{"type":"ok"}`,
	"notification.show": `"result":{"type":"notification_show","shown":false,"reason":"disabled"}`,
}

func answerAll(method string) string { return answers[method] }

func TestEachMethodSendsOneLineOnItsOwnConnection(t *testing.T) {
	f := newFakeHerdr(t, answerAll)
	c, ctx := New(f.socket), context.Background()

	pane, err := c.CreateWorkspace(ctx, "/Users/me/.docslice", "a.xlsx")
	if err != nil || pane != (Pane{ID: "w1:p1"}) {
		t.Errorf("CreateWorkspace = %#v, %v; want pane w1:p1", pane, err)
	}
	if err := c.StartAgent(ctx, "w1:p1", "docslice-1", []string{"--permission-mode", "auto"}); err != nil {
		t.Errorf("StartAgent: %v", err)
	}
	if err := c.StartAgent(ctx, "w1:p1", "docslice-2", nil); err != nil {
		t.Errorf("StartAgent with no args: %v", err)
	}
	if _, err := c.Agents(ctx); err != nil {
		t.Errorf("Agents: %v", err)
	}
	if _, err := c.Explain(ctx, "w1:p1"); err != nil {
		t.Errorf("Explain: %v", err)
	}
	if _, err := c.Prompt(ctx, "w1:p1", "/docslice:slice /d/a.xlsx /w/a"); err != nil {
		t.Errorf("Prompt: %v", err)
	}
	if err := c.ClosePane(ctx, "w1:p1"); err != nil {
		t.Errorf("ClosePane: %v", err)
	}
	if err := c.Notify(ctx, "docslice", "a.xlsx waits for you"); err != nil {
		t.Errorf("Notify: %v", err)
	}

	want := []map[string]any{
		{"method": "workspace.create", "params": map[string]any{"cwd": "/Users/me/.docslice", "label": "a.xlsx", "focus": false}},
		{"method": "agent.start", "params": map[string]any{"pane_id": "w1:p1", "name": "docslice-1", "kind": "claude", "args": []any{"--permission-mode", "auto"}}},
		{"method": "agent.start", "params": map[string]any{"pane_id": "w1:p1", "name": "docslice-2", "kind": "claude", "args": []any{}}},
		{"method": "agent.list", "params": map[string]any{}},
		{"method": "agent.explain", "params": map[string]any{"target": "w1:p1"}},
		{"method": "agent.prompt", "params": map[string]any{"target": "w1:p1", "text": "/docslice:slice /d/a.xlsx /w/a"}},
		{"method": "pane.close", "params": map[string]any{"pane_id": "w1:p1"}},
		{"method": "notification.show", "params": map[string]any{"title": "docslice", "body": "a.xlsx waits for you"}},
	}
	got := f.requests()
	if len(got) != len(want) {
		t.Fatalf("%d connections each carried a request, want %d: %q", len(got), len(want), got)
	}
	ids := map[string]bool{}
	for i, line := range got {
		if !strings.HasSuffix(line, "}\n") || strings.Count(line, "\n") != 1 {
			t.Errorf("request %d is not one JSON line ending in a newline: %q", i, line)
		}
		var req map[string]any
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Errorf("request %d: %v", i, err)
			continue
		}
		id, ok := req["id"].(string)
		if !ok || id == "" || ids[id] {
			t.Errorf("request %d has id %#v; want a string not used before", i, req["id"])
		}
		ids[id] = true
		delete(req, "id")
		if !reflect.DeepEqual(req, want[i]) {
			t.Errorf("request %d = %v\nwant %v", i, req, want[i])
		}
	}
}

func TestAgentsReadsNamesAndSequences(t *testing.T) {
	c := New(newFakeHerdr(t, answerAll).socket)
	agents, err := c.Agents(context.Background())
	four := uint64(4)
	want := []Agent{
		{PaneID: "w1:p1", Name: "docslice-1", Status: Done, StateChangeSeq: 4, CompletionSeq: &four},
		{PaneID: "w2:p1", Status: Working, StateChangeSeq: 1},
	}
	if err != nil || !reflect.DeepEqual(agents, want) {
		t.Errorf("Agents = %+v, %v; want %+v", agents, err, want)
	}
	prompted, err := c.Prompt(context.Background(), "w1:p1", "x")
	if want := (Agent{PaneID: "w1:p1", Name: "docslice-1", Status: Working, StateChangeSeq: 2}); err != nil || !reflect.DeepEqual(prompted, want) {
		t.Errorf("Prompt = %+v, %v; want %+v", prompted, err, want)
	}
}

func TestNoSocketIsUnavailable(t *testing.T) {
	dir, err := os.MkdirTemp("", "h")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	c := New(filepath.Join(dir, "herdr.sock"))
	if _, err := c.Agents(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Agents with no socket: %v, want ErrUnavailable", err)
	}
	if err := c.Notify(context.Background(), "t", "b"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Notify with no socket: %v, want ErrUnavailable", err)
	}
}

func TestAgentNotFoundIsErrNoAgent(t *testing.T) {
	c := New(newFakeHerdr(t, func(string) string {
		return `"error":{"code":"agent_not_found","message":"agent target w1:p1 not found"}`
	}).socket)
	ctx := context.Background()
	if _, err := c.Explain(ctx, "w1:p1"); !errors.Is(err, ErrNoAgent) {
		t.Errorf("Explain: %v, want ErrNoAgent", err)
	}
	if _, err := c.Prompt(ctx, "w1:p1", "x"); !errors.Is(err, ErrNoAgent) {
		t.Errorf("Prompt: %v, want ErrNoAgent", err)
	}
}

func TestOtherRefusalsKeepTheirCode(t *testing.T) {
	c := New(newFakeHerdr(t, func(string) string {
		return `"error":{"code":"pane_not_found","message":"pane w9:p9 not found"}`
	}).socket)
	err := c.ClosePane(context.Background(), "w9:p9")
	var he *Error
	if !errors.As(err, &he) || he.Code != "pane_not_found" || he.Method != "pane.close" {
		t.Errorf("ClosePane on a gone pane: %v, want *Error with code pane_not_found", err)
	}
	if errors.Is(err, ErrNoAgent) || errors.Is(err, ErrUnavailable) {
		t.Errorf("ClosePane on a gone pane: %v, is neither ErrNoAgent nor ErrUnavailable", err)
	}
}

func TestAResultOfAnotherTypeIsAnError(t *testing.T) {
	c := New(newFakeHerdr(t, func(string) string { return `"result":{"type":"ok"}` }).socket)
	if _, err := c.Agents(context.Background()); err == nil {
		t.Error("Agents took an ok result as a list")
	}
}

func TestExplainIsRealOnlyForAMatchedRuleThatIsNoFallback(t *testing.T) {
	for _, tc := range []struct {
		name    string
		explain string
		want    Explain
		real    bool
	}{
		{"the prompt box", `"fallback_reason":null,"matched_rule":{"id":"live_prompt_box","state":"idle"}`, Explain{Rule: "live_prompt_box"}, true},
		// As herdr 0.9.5 explains a Claude Code screen no rule matches.
		{"the idle fallback", `"fallback_reason":"default_known_agent_idle_fallback","matched_rule":null,"state":"idle"`, Explain{FallbackReason: "default_known_agent_idle_fallback"}, false},
		{"no rule", `"fallback_reason":null,"matched_rule":null`, Explain{}, false},
		{"a rule and a fallback reason", `"fallback_reason":"default_known_agent_idle_fallback","matched_rule":{"id":"live_prompt_box","state":"idle"}`, Explain{Rule: "live_prompt_box", FallbackReason: "default_known_agent_idle_fallback"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := New(newFakeHerdr(t, func(string) string {
				return `"result":{"type":"agent_explain","explain":{"agent":"claude",` + tc.explain + `}}`
			}).socket)
			e, err := c.Explain(context.Background(), "w1:p1")
			if err != nil || e != tc.want || e.Real() != tc.real {
				t.Errorf("Explain = %+v (Real %v), %v; want %+v (Real %v)", e, e.Real(), err, tc.want, tc.real)
			}
		})
	}
}

func TestACancelledContextStopsAWaitingRequest(t *testing.T) {
	never := make(chan struct{})
	t.Cleanup(func() { close(never) })
	c := New(newFakeHerdr(t, func(string) string { <-never; return "" }).socket)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.Agents(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Agents past its deadline: %v, want context.DeadlineExceeded", err)
	}
}

func TestSocketPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x/config")
	if got, err := SocketPath("docslice"); err != nil || got != "/x/config/herdr/sessions/docslice/herdr.sock" {
		t.Errorf("SocketPath under XDG_CONFIG_HOME = %q, %v", got, err)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/x/home")
	if got, err := SocketPath("docslice"); err != nil || got != "/x/home/.config/herdr/sessions/docslice/herdr.sock" {
		t.Errorf("SocketPath with no XDG_CONFIG_HOME = %q, %v", got, err)
	}
}

// rawHerdr answers every request with the bytes reply gives it for the request's id, and then closes the connection.
func rawHerdr(t *testing.T, reply func(id string) string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "h")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "herdr.sock")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				line, err := bufio.NewReader(conn).ReadString('\n')
				if err != nil {
					return
				}
				var req struct{ ID string }
				json.Unmarshal([]byte(line), &req)
				conn.Write([]byte(reply(req.ID)))
			}()
		}
	}()
	return socket
}

func TestABadAnswerIsAnError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply func(id string) string
		want  string // in the error's text
	}{
		{"closed without an answer", func(string) string { return "" }, "EOF"},
		{"not JSON", func(string) string { return "herdr\n" }, "invalid character"},
		{"to another request", func(id string) string { return `{"id":"x` + id + `","result":{"type":"ok"}}` + "\n" }, "not \""},
		{"a result that is no object", func(id string) string { return `{"id":"` + id + `","result":"ok"}` + "\n" }, "reading the result"},
		{"longer than the limit", func(string) string { return strings.Repeat("x", maxAnswer+1) }, "longer than"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := New(rawHerdr(t, tc.reply)).ClosePane(context.Background(), "w1:p1"); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ClosePane: %v, want an error saying %q", err, tc.want)
			}
		})
	}
}

func TestAnAnswerWithoutItsPaneIsAnError(t *testing.T) {
	ctx := context.Background()
	answer := func(result string) string {
		return rawHerdr(t, func(id string) string { return `{"id":"` + id + `","result":` + result + "}\n" })
	}
	if p, err := New(answer(`{"type":"workspace_created"}`)).CreateWorkspace(ctx, "/w", "a"); err == nil {
		t.Errorf("CreateWorkspace with no root_pane = %+v, nil error", p)
	}
	if a, err := New(answer(`{"type":"agent_prompted","agent":null}`)).Prompt(ctx, "w1:p1", "x"); err == nil {
		t.Errorf("Prompt with agent null = %+v, nil error", a)
	}
	if a, err := New(answer(`{"type":"agent_list","agents":[null]}`)).Agents(ctx); err == nil {
		t.Errorf("Agents with a null agent = %+v, nil error", a)
	}
}

func TestARefusedWorkspaceIsAnError(t *testing.T) {
	c := New(newFakeHerdr(t, func(string) string {
		return `"error":{"code":"invalid_request","message":"cwd does not exist"}`
	}).socket)
	var he *Error
	if _, err := c.CreateWorkspace(context.Background(), "/gone", "a"); !errors.As(err, &he) || he.Code != "invalid_request" {
		t.Errorf("CreateWorkspace refused: %v, want *Error with code invalid_request", err)
	}
	if got, want := he.Error(), "herdr workspace.create: cwd does not exist (invalid_request)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestACancelledContextIsNotTakenForHerdrStopped(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New(newFakeHerdr(t, answerAll).socket).Agents(ctx); !errors.Is(err, context.Canceled) || errors.Is(err, ErrUnavailable) {
		t.Errorf("Agents with a cancelled context: %v, want context.Canceled", err)
	}
}

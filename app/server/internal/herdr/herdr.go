// Package herdr talks to a running herdr server over its API socket: one line of JSON asked, one line answered, on a
// connection of its own. It knows the methods the app uses and nothing of the app.
package herdr

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
)

var (
	// ErrUnavailable is returned when nothing answers on the socket: herdr is not running in that session.
	ErrUnavailable = errors.New("herdr is not running")
	// ErrNoAgent is returned when herdr finds no agent in the pane asked about (code agent_not_found).
	ErrNoAgent = errors.New("no agent in that pane")
)

// An Error is herdr's answer refusing a request, for any code other than the ones given their own error above.
type Error struct {
	Method  string
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("herdr %s: %s (%s)", e.Method, e.Message, e.Code)
}

// SocketPath is the API socket of the named session: herdr/sessions/<session>/herdr.sock under $XDG_CONFIG_HOME, or
// under $HOME/.config when that is unset. herdr reads these two and no other, so os.UserConfigDir does not apply.
func SocketPath(session string) (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("finding herdr's socket: %w", err)
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "herdr", "sessions", session, "herdr.sock"), nil
}

// A Client asks one herdr server.
type Client struct {
	socket string
	lastID atomic.Uint64
}

// New returns a Client for the socket at that path. Nothing is dialed until a request.
func New(socket string) *Client {
	return &Client{socket: socket}
}

// A Pane is a terminal pane in herdr.
type Pane struct {
	ID string
}

// A Status is what herdr makes of an agent's screen.
type Status string

const (
	Idle    Status = "idle"
	Working Status = "working"
	Blocked Status = "blocked"
	Done    Status = "done"
	Unknown Status = "unknown"
)

// An Agent is an agent running in a pane.
type Agent struct {
	PaneID string
	Name   string // the name it was started with; empty for one herdr found on its own
	Status Status
	// StateChangeSeq goes up each time Status changes.
	StateChangeSeq uint64
	// CompletionSeq is the StateChangeSeq of the idle transition that completed work; nil when none has.
	CompletionSeq *uint64
}

// An Explain is why herdr gave an agent its status.
type Explain struct {
	Rule string // id of the rule that matched the screen; empty for none
	// FallbackReason is why herdr gave a status no rule matched, as default_known_agent_idle_fallback for a known agent
	// called idle; empty for none.
	FallbackReason string
}

// Real reports whether the status came from a rule that matched the screen, not from a fallback.
func (e Explain) Real() bool {
	return e.Rule != "" && e.FallbackReason == ""
}

// CreateWorkspace opens a workspace in cwd, without taking focus, and returns its one pane.
func (c *Client) CreateWorkspace(ctx context.Context, cwd, label string) (Pane, error) {
	var r struct {
		RootPane struct {
			PaneID string `json:"pane_id"`
		} `json:"root_pane"`
	}
	err := c.call(ctx, "workspace.create", map[string]any{"cwd": cwd, "label": label, "focus": false}, "workspace_created", &r)
	if err != nil {
		return Pane{}, err
	}
	if r.RootPane.PaneID == "" {
		return Pane{}, errors.New("herdr workspace.create: the answer names no pane")
	}
	return Pane{ID: r.RootPane.PaneID}, nil
}

// StartAgent starts Claude Code in the pane under the given name, with args on its command line.
func (c *Client) StartAgent(ctx context.Context, paneID, name string, args []string) error {
	if args == nil {
		args = []string{}
	}
	params := map[string]any{"pane_id": paneID, "name": name, "kind": "claude", "args": args}
	return c.call(ctx, "agent.start", params, "agent_started", nil)
}

// Agents lists every agent herdr knows.
func (c *Client) Agents(ctx context.Context) ([]Agent, error) {
	var r struct {
		Agents []agentInfo `json:"agents"`
	}
	if err := c.call(ctx, "agent.list", map[string]any{}, "agent_list", &r); err != nil {
		return nil, err
	}
	agents := make([]Agent, len(r.Agents))
	for i, a := range r.Agents {
		if a.PaneID == "" {
			return nil, errors.New("herdr agent.list: an agent in the answer has no pane")
		}
		agents[i] = a.agent()
	}
	return agents, nil
}

// Explain asks why the agent in the pane has its status.
func (c *Client) Explain(ctx context.Context, paneID string) (Explain, error) {
	var r struct {
		Explain struct {
			MatchedRule *struct {
				ID string `json:"id"`
			} `json:"matched_rule"`
			FallbackReason *string `json:"fallback_reason"`
		} `json:"explain"`
	}
	if err := c.call(ctx, "agent.explain", map[string]any{"target": paneID}, "agent_explain", &r); err != nil {
		return Explain{}, err
	}
	var e Explain
	if r.Explain.MatchedRule != nil {
		e.Rule = r.Explain.MatchedRule.ID
	}
	if r.Explain.FallbackReason != nil {
		e.FallbackReason = *r.Explain.FallbackReason
	}
	return e, nil
}

// Prompt types text into the agent in the pane and submits it, and returns the agent as it was then.
func (c *Client) Prompt(ctx context.Context, paneID, text string) (Agent, error) {
	var r struct {
		Agent agentInfo `json:"agent"`
	}
	if err := c.call(ctx, "agent.prompt", map[string]any{"target": paneID, "text": text}, "agent_prompted", &r); err != nil {
		return Agent{}, err
	}
	if r.Agent.PaneID == "" {
		return Agent{}, errors.New("herdr agent.prompt: the answer names no agent")
	}
	return r.Agent.agent(), nil
}

// ClosePane closes the pane and whatever runs in it.
func (c *Client) ClosePane(ctx context.Context, paneID string) error {
	return c.call(ctx, "pane.close", map[string]any{"pane_id": paneID}, "ok", nil)
}

// Notify shows a notification to the person. herdr may decline to show it, as when notifications are off; that is
// not an error.
func (c *Client) Notify(ctx context.Context, title, body string) error {
	return c.call(ctx, "notification.show", map[string]any{"title": title, "body": body}, "notification_show", nil)
}

type agentInfo struct {
	PaneID         string  `json:"pane_id"`
	Name           *string `json:"name"`
	AgentStatus    Status  `json:"agent_status"`
	StateChangeSeq uint64  `json:"state_change_seq"`
	CompletionSeq  *uint64 `json:"completion_seq"`
}

func (a agentInfo) agent() Agent {
	agent := Agent{PaneID: a.PaneID, Status: a.AgentStatus, StateChangeSeq: a.StateChangeSeq, CompletionSeq: a.CompletionSeq}
	if a.Name != nil {
		agent.Name = *a.Name
	}
	return agent
}

// call sends one request on a connection of its own and decodes the result, whose type must be want, into out.
func (c *Client) call(ctx context.Context, method string, params any, want string, out any) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", c.socket)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	id := strconv.FormatUint(c.lastID.Add(1), 10)
	line, err := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	if err != nil {
		return fmt.Errorf("herdr %s: %w", method, err)
	}
	reply, err := exchange(conn, append(line, '\n'))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("herdr %s: %w", method, err)
	}

	var resp struct {
		ID     string          `json:"id"`
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(reply, &resp); err != nil {
		return fmt.Errorf("herdr %s: reading the answer: %w", method, err)
	}
	if resp.ID != id {
		return fmt.Errorf("herdr %s: the answer is to request %q, not %q", method, resp.ID, id)
	}
	if resp.Error != nil {
		if resp.Error.Code == "agent_not_found" {
			return fmt.Errorf("herdr %s: %w: %s", method, ErrNoAgent, resp.Error.Message)
		}
		return &Error{Method: method, Code: resp.Error.Code, Message: resp.Error.Message}
	}
	var kind struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(resp.Result, &kind); err != nil {
		return fmt.Errorf("herdr %s: reading the result: %w", method, err)
	}
	if kind.Type != want {
		return fmt.Errorf("herdr %s: the result is %q, not %q", method, kind.Type, want)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(resp.Result, out); err != nil {
		return fmt.Errorf("herdr %s: reading the result: %w", method, err)
	}
	return nil
}

// maxAnswer bounds the answer line, so a server that never ends it cannot fill memory. agent.explain's, the longest the
// client reads, is tens of kilobytes.
const maxAnswer = 16 << 20

// exchange writes the request line and reads the one line that answers it.
func exchange(conn net.Conn, request []byte) ([]byte, error) {
	if _, err := conn.Write(request); err != nil {
		return nil, err
	}
	reply, err := bufio.NewReader(io.LimitReader(conn, maxAnswer)).ReadBytes('\n')
	if errors.Is(err, io.EOF) && len(reply) == maxAnswer {
		return nil, fmt.Errorf("the answer is longer than %d bytes", maxAnswer)
	}
	if err != nil {
		return nil, fmt.Errorf("reading the answer: %w", err)
	}
	return reply, nil
}

package ai

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// TestMain lets the test binary act as an MCP server: with IMMYGO_FAKE_MCP
// set, it serves stdin and stdout instead of running tests.
func TestMain(m *testing.M) {
	if mode := os.Getenv("IMMYGO_FAKE_MCP"); mode != "" {
		fakeMCPServer(mode, os.Stdin, os.Stdout)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fakeMCPServer answers JSON-RPC lines. Before each reply it writes the
// noise a real server may send: a log line, a notification, a reply to
// another request and an id that is not a number. mode picks the answer
// to tools/call: echo, tool-error, rpc-error, bad-result or exit; with
// init-error, initialize fails.
func fakeMCPServer(mode string, in io.Reader, out io.Writer) {
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		var req struct {
			ID     *int64 `json:"id"`
			Method string `json:"method"`
			Params struct {
				Name      string            `json:"name"`
				Arguments map[string]string `json:"arguments"`
			} `json:"params"`
		}
		if json.Unmarshal(sc.Bytes(), &req) != nil || req.ID == nil {
			continue // a notification
		}
		fmt.Fprintln(out, "fake server: log line")
		fmt.Fprintln(out, `{"jsonrpc":"2.0","method":"notifications/progress"}`)
		fmt.Fprintln(out, `{"jsonrpc":"2.0","id":"text-id","result":{}}`)
		fmt.Fprintln(out, `{"jsonrpc":"2.0","id":999,"result":{}}`)
		fmt.Fprintln(out)
		reply := func(body string) { fmt.Fprintf(out, `{"jsonrpc":"2.0","id":%d,%s}`+"\n", *req.ID, body) }
		switch {
		case req.Method == "initialize" && mode == "init-error":
			reply(`"error":{"code":-32000,"message":"not today"}`)
		case req.Method == "initialize":
			reply(`"result":{"protocolVersion":"2024-11-05"}`)
		case mode == "echo":
			content, _ := json.Marshal([]mcpContentBlock{
				{Type: "text", Text: "tool=" + req.Params.Name},
				{Type: "image"},
				{Type: "text", Text: req.Params.Arguments["description"]},
			})
			reply(`"result":{"content":` + string(content) + `}`)
		case mode == "tool-error":
			reply(`"result":{"isError":true,"content":[{"type":"text","text":"bad"},{"type":"text","text":"worse"}]}`)
		case mode == "rpc-error":
			reply(`"error":{"code":-32601,"message":"no such tool"}`)
		case mode == "bad-result":
			reply(`"result":"a string"`)
		case mode == "exit":
			return
		}
	}
}

// fakeMCP returns a provider that runs this test binary as a server in mode.
func fakeMCP(t *testing.T, mode, tool string) *MCPClientProvider {
	t.Setenv("IMMYGO_FAKE_MCP", mode)
	m := NewMCPClientProvider(os.Args[0], tool)
	t.Cleanup(m.Close)
	return m
}

func TestMCPClientCallsTheTool(t *testing.T) {
	m := fakeMCP(t, "echo", "make_ui")
	got, err := m.Complete(context.Background(), "sys", conversation)
	if err != nil {
		t.Fatal(err)
	}
	if got != "tool=make_ui\nmake it blue" {
		t.Errorf("reply %q; want the tool's text blocks, given the last user message", got)
	}
	// The server keeps running between calls.
	if got, err := m.Complete(context.Background(), "", conversation[:2]); err != nil || !strings.HasSuffix(got, "make a counter") {
		t.Errorf("second call: %q, %v", got, err)
	}
	toks := collect(m.CompleteStream(context.Background(), "", conversation))
	if len(toks) != 1 || !toks[0].Done || !strings.HasSuffix(toks[0].Text, "make it blue") {
		t.Errorf("stream: %+v", toks)
	}
}

func TestMCPClientDefaults(t *testing.T) {
	m := NewMCPClientProvider("srv --flag", "")
	if m.tool != "immygo_generate_code" || m.Name() != "mcp (srv --flag)" {
		t.Errorf("tool %q, name %q", m.tool, m.Name())
	}
}

func TestMCPClientErrors(t *testing.T) {
	cases := []struct {
		mode string
		msgs []Message
		want string
	}{
		{"init-error", conversation, "MCP initialize: MCP error -32000: not today"},
		{"tool-error", conversation, "MCP tool error: bad; worse"},
		{"rpc-error", conversation, "MCP error -32601: no such tool"},
		{"bad-result", conversation, "decode tool result"},
		{"exit", conversation, "MCP server closed connection"},
		{"echo", []Message{{Role: RoleAssistant, Content: "only me"}}, "no user message found"},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			_, err := fakeMCP(t, c.mode, "").Complete(context.Background(), "", c.msgs)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v, want it to contain %q", err, c.want)
			}
		})
	}
	for cmd, want := range map[string]string{"": "empty MCP command", "/nonexistent/mcp-server": "start MCP server"} {
		m := NewMCPClientProvider(cmd, "")
		if _, err := m.Complete(context.Background(), "", conversation); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("command %q: error %v, want %q", cmd, err, want)
		}
		toks := collect(m.CompleteStream(context.Background(), "", conversation))
		if len(toks) != 1 || toks[0].Error == nil {
			t.Errorf("command %q: stream %+v, want one error", cmd, toks)
		}
	}
}

// After Close, the next call starts a new server.
func TestMCPClientRestartsAfterClose(t *testing.T) {
	m := fakeMCP(t, "echo", "")
	if _, err := m.Complete(context.Background(), "", conversation); err != nil {
		t.Fatal(err)
	}
	m.Close()
	if got, err := m.Complete(context.Background(), "", conversation); err != nil || !strings.HasSuffix(got, "make it blue") {
		t.Errorf("after Close: %q, %v", got, err)
	}
}

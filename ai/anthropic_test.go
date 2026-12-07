package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeAnthropic serves the Messages API: reply is written with status for
// every request, and the last request is kept for inspection.
type fakeAnthropic struct {
	status  int
	reply   string
	headers http.Header
	body    anthropicRequest
}

func (f *fakeAnthropic) start(t *testing.T) *AnthropicProvider {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.headers = r.Header.Clone()
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &f.body); err != nil {
			t.Errorf("request body is not JSON: %v", err)
		}
		w.WriteHeader(f.status)
		io.WriteString(w, f.reply)
	}))
	t.Cleanup(srv.Close)
	a := NewAnthropicProvider("sk-test", "")
	a.endpoint = srv.URL
	return a
}

var conversation = []Message{
	{Role: RoleSystem, Content: "ignored: the system prompt is a parameter"},
	{Role: RoleUser, Content: "make a counter"},
	{Role: RoleAssistant, Content: "here it is"},
	{Role: RoleUser, Content: "make it blue"},
}

func TestAnthropicDefaults(t *testing.T) {
	a := NewAnthropicProvider("k", "")
	if a.endpoint != "https://api.anthropic.com/v1/messages" {
		t.Errorf("endpoint %q, want the Messages API", a.endpoint)
	}
	if a.Name() != "anthropic (claude-sonnet-4-20250514)" {
		t.Errorf("Name() = %q", a.Name())
	}
	if n := NewAnthropicProvider("k", "m").Name(); n != "anthropic (m)" {
		t.Errorf("Name() with a model = %q", n)
	}
}

func TestAnthropicComplete(t *testing.T) {
	f := &fakeAnthropic{status: 200, reply: `{"content":[{"type":"text","text":"package "},{"type":"tool_use"},{"type":"text","text":"main"}]}`}
	a := f.start(t)
	got, err := a.Complete(context.Background(), "be brief", conversation)
	if err != nil {
		t.Fatal(err)
	}
	if got != "package main" {
		t.Errorf("reply %q, want the text blocks joined", got)
	}
	if f.headers.Get("x-api-key") != "sk-test" || f.headers.Get("anthropic-version") != "2023-06-01" {
		t.Errorf("headers %v lack the key or the API version", f.headers)
	}
	if f.body.System != "be brief" || f.body.MaxTokens != 4096 || f.body.Model != "claude-sonnet-4-20250514" {
		t.Errorf("request %+v", f.body)
	}
	if len(f.body.Messages) != 3 || f.body.Messages[0].Role != "user" || f.body.Messages[2].Content != "make it blue" {
		t.Errorf("messages %+v; want the 3 non-system messages in order", f.body.Messages)
	}
}

func TestAnthropicErrors(t *testing.T) {
	cases := []struct {
		name, reply, want string
		status            int
	}{
		{"status", `{"error":"overloaded"}`, "anthropic returned 529", 529},
		{"error object", `{"error":{"type":"invalid_request_error","message":"bad model"}}`, "anthropic error: bad model", 200},
		{"not JSON", `<html>`, "decode response", 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := (&fakeAnthropic{status: c.status, reply: c.reply}).start(t)
			_, err := a.Complete(context.Background(), "", conversation)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v, want it to contain %q", err, c.want)
			}
		})
	}
}

func TestAnthropicUnreachable(t *testing.T) {
	a := NewAnthropicProvider("k", "")
	a.endpoint = closedServer(t)
	if _, err := a.Complete(context.Background(), "", conversation); err == nil || !strings.Contains(err.Error(), "anthropic request failed") {
		t.Errorf("error %v, want a request failure", err)
	}
}

func TestAnthropicStream(t *testing.T) {
	a := (&fakeAnthropic{status: 200, reply: `{"content":[{"type":"text","text":"hi"}]}`}).start(t)
	toks := collect(a.CompleteStream(context.Background(), "", conversation))
	if len(toks) != 1 || toks[0].Text != "hi" || !toks[0].Done {
		t.Errorf("tokens %+v, want one final token \"hi\"", toks)
	}
	b := (&fakeAnthropic{status: 500, reply: "down"}).start(t)
	toks = collect(b.CompleteStream(context.Background(), "", conversation))
	if len(toks) != 1 || toks[0].Error == nil {
		t.Errorf("tokens %+v, want one error", toks)
	}
}

// closedServer returns the URL of a server that is no longer listening.
func closedServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return srv.URL
}

func collect(ch <-chan StreamToken) []StreamToken {
	var out []StreamToken
	for tok := range ch {
		out = append(out, tok)
	}
	return out
}

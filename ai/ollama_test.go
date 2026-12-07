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

// fakeOllama serves /api/chat with reply and status, and /api/tags with
// 200; it keeps the last chat request.
type fakeOllama struct {
	status int
	reply  string
	body   ollamaChatRequest
}

func (f *fakeOllama) start(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &f.body); err != nil {
			t.Errorf("request body is not JSON: %v", err)
		}
		w.WriteHeader(f.status)
		io.WriteString(w, f.reply)
	})
	mux.HandleFunc("GET /api/tags", func(w http.ResponseWriter, r *http.Request) {})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestOllamaDefaults(t *testing.T) {
	o := NewOllamaProvider("", "")
	if o.host != "http://localhost:11434" || o.model != "qwen2.5-coder" {
		t.Errorf("defaults: host %q, model %q", o.host, o.model)
	}
	if o := NewOllamaProvider("http://h:1/", "m"); o.host != "http://h:1" || o.Name() != "ollama (m)" {
		t.Errorf("host %q (want the trailing slash trimmed), Name %q", o.host, o.Name())
	}
}

func TestOllamaComplete(t *testing.T) {
	f := &fakeOllama{status: 200, reply: `{"message":{"role":"assistant","content":"package main"},"done":true}`}
	o := NewOllamaProvider(f.start(t)+"/", "coder")
	got, err := o.Complete(context.Background(), "be brief", conversation)
	if err != nil {
		t.Fatal(err)
	}
	if got != "package main" {
		t.Errorf("reply %q", got)
	}
	b := f.body
	if b.Model != "coder" || b.Stream || b.Options == nil || b.Options.NumCtx != 8192 {
		t.Errorf("request %+v; want model coder, no streaming, an 8192-token context", b)
	}
	// The system prompt comes first, once; system messages in the history are dropped.
	if len(b.Messages) != 4 || b.Messages[0] != (ollamaMessage{"system", "be brief"}) || b.Messages[3].Content != "make it blue" {
		t.Errorf("messages %+v", b.Messages)
	}
}

func TestOllamaNoSystemPrompt(t *testing.T) {
	f := &fakeOllama{status: 200, reply: `{"message":{"content":"x"}}`}
	o := NewOllamaProvider(f.start(t), "")
	if _, err := o.Complete(context.Background(), "", conversation); err != nil {
		t.Fatal(err)
	}
	if len(f.body.Messages) != 3 || f.body.Messages[0].Role != "user" {
		t.Errorf("messages %+v; want only the 3 conversation messages", f.body.Messages)
	}
}

func TestOllamaErrors(t *testing.T) {
	for _, c := range []struct {
		name, reply, want string
		status            int
	}{
		{"status", "model not found", "ollama returned 404: model not found", 404},
		{"not JSON", "<html>", "decode response", 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := NewOllamaProvider((&fakeOllama{status: c.status, reply: c.reply}).start(t), "")
			if _, err := o.Complete(context.Background(), "", conversation); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v, want it to contain %q", err, c.want)
			}
		})
	}
	o := NewOllamaProvider(closedServer(t), "")
	if _, err := o.Complete(context.Background(), "", conversation); err == nil || !strings.Contains(err.Error(), "ollama request failed") {
		t.Errorf("unreachable: error %v", err)
	}
}

func TestOllamaStream(t *testing.T) {
	chunks := `{"message":{"content":"pack"}}
{"message":{"content":"age"}}
{"message":{"content":" main"},"done":true}
{"message":{"content":"after done: never read"}}
`
	f := &fakeOllama{status: 200, reply: chunks}
	o := NewOllamaProvider(f.start(t), "")
	toks := collect(o.CompleteStream(context.Background(), "s", conversation))
	var text strings.Builder
	for _, tok := range toks {
		if tok.Error != nil {
			t.Fatal(tok.Error)
		}
		text.WriteString(tok.Text)
	}
	if text.String() != "package main" || !toks[len(toks)-1].Done {
		t.Errorf("streamed %q in %d tokens; want \"package main\", ending Done", text.String(), len(toks))
	}
	if !f.body.Stream {
		t.Error("the request did not ask for streaming")
	}
}

func TestOllamaStreamEndsWithoutDone(t *testing.T) {
	o := NewOllamaProvider((&fakeOllama{status: 200, reply: `{"message":{"content":"a"}}`}).start(t), "")
	toks := collect(o.CompleteStream(context.Background(), "", conversation))
	if len(toks) != 1 || toks[0].Text != "a" || toks[0].Error != nil {
		t.Errorf("tokens %+v; a stream that just ends is not an error", toks)
	}
}

func TestOllamaStreamErrors(t *testing.T) {
	for _, c := range []struct {
		name, reply, want string
		status            int
	}{
		{"status", "busy", "ollama returned 503: busy", 503},
		{"bad chunk", `{"message":{"content":"a"}}` + "\n{oops", "invalid character", 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := NewOllamaProvider((&fakeOllama{status: c.status, reply: c.reply}).start(t), "")
			toks := collect(o.CompleteStream(context.Background(), "", conversation))
			last := toks[len(toks)-1]
			if last.Error == nil || !strings.Contains(last.Error.Error(), c.want) {
				t.Errorf("last token %+v, want an error containing %q", last, c.want)
			}
		})
	}
	o := NewOllamaProvider(closedServer(t), "")
	toks := collect(o.CompleteStream(context.Background(), "", conversation))
	if len(toks) != 1 || toks[0].Error == nil || !strings.Contains(toks[0].Error.Error(), "ollama request failed") {
		t.Errorf("unreachable: tokens %+v", toks)
	}
}

func TestOllamaAvailable(t *testing.T) {
	if !OllamaAvailable((&fakeOllama{}).start(t)) {
		t.Error("a server answering /api/tags is not available")
	}
	if OllamaAvailable(closedServer(t)) {
		t.Error("a closed server is available")
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	if OllamaAvailable(srv.URL) {
		t.Error("a server answering 404 is available")
	}
}

package ai

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

// scripted is a Provider that answers from a function and records what
// it was sent.
type scripted struct {
	mu     sync.Mutex
	answer func(last string) (string, error)
	system string
	sent   []Message
}

func (s *scripted) Name() string { return "scripted" }

func (s *scripted) Complete(_ context.Context, system string, msgs []Message) (string, error) {
	s.mu.Lock()
	s.system, s.sent = system, append([]Message(nil), msgs...)
	s.mu.Unlock()
	return s.answer(msgs[len(msgs)-1].Content)
}

// CompleteStream sends the answer one word at a time.
func (s *scripted) CompleteStream(ctx context.Context, system string, msgs []Message) <-chan StreamToken {
	ch := make(chan StreamToken, 16)
	go func() {
		defer close(ch)
		resp, err := s.Complete(ctx, system, msgs)
		if err != nil {
			ch <- StreamToken{Error: err}
			return
		}
		words := strings.SplitAfter(resp, " ")
		for i, w := range words {
			ch <- StreamToken{Text: w, Done: i == len(words)-1}
		}
	}()
	return ch
}

func echo(last string) (string, error) { return "re: " + last, nil }

func fail(string) (string, error) { return "", errors.New("boom") }

func roles(msgs []Message) string {
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(string(m.Role)[:1])
	}
	return b.String()
}

func TestEngineNeedsLoad(t *testing.T) {
	e := NewEngine(DefaultConfig())
	if e.IsLoaded() || e.ProviderName() != "none" {
		t.Errorf("new engine: loaded %v, provider %q", e.IsLoaded(), e.ProviderName())
	}
	if _, err := e.Complete(context.Background(), "hi"); err == nil {
		t.Error("Complete before Load succeeded")
	}
	toks := collect(e.CompleteStream(context.Background(), "hi"))
	if len(toks) != 1 || toks[0].Error == nil {
		t.Errorf("CompleteStream before Load: %+v, want one error", toks)
	}
}

func TestEngineLoadResolvesTheConfiguredProvider(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ProviderConfig = ProviderConfig{Provider: "simulation"}
	e := NewEngine(cfg)
	if err := e.Load(); err != nil || !e.IsLoaded() || e.ProviderName() != "simulation" {
		t.Fatalf("Load: %v, loaded %v, provider %q", err, e.IsLoaded(), e.ProviderName())
	}
	if err := e.Load(); err != nil {
		t.Errorf("second Load: %v", err)
	}
	if got, _ := e.Complete(context.Background(), "ping"); got != "ping" {
		t.Errorf("simulation answered %q, want the prompt echoed", got)
	}
}

func TestEngineKeepsTheConversation(t *testing.T) {
	p := &scripted{answer: echo}
	cfg := DefaultConfig()
	cfg.SystemPrompt = "sys"
	e := NewEngineWithProvider(cfg, p)
	if e.ProviderName() != "scripted" {
		t.Errorf("provider %q", e.ProviderName())
	}
	ctx := context.Background()
	if got, err := e.Complete(ctx, "one"); err != nil || got != "re: one" {
		t.Fatalf("Complete: %q, %v", got, err)
	}
	e.Complete(ctx, "two")
	if p.system != "sys" || roles(p.sent) != "suau" {
		t.Errorf("sent system %q and %q; want the whole conversation", p.system, roles(p.sent))
	}
	if h := e.History(); roles(h) != "suaua" || h[4].Content != "re: two" {
		t.Errorf("history %q", roles(h))
	}
	e.History()[0].Content = "changed"
	if e.History()[0].Content != "sys" {
		t.Error("History returned the engine's own slice")
	}
	e.ClearHistory()
	if h := e.History(); roles(h) != "s" || h[0].Content != "sys" {
		t.Errorf("after ClearHistory: %q", roles(h))
	}
}

func TestEngineDropsAFailedPrompt(t *testing.T) {
	e := NewEngineWithProvider(DefaultConfig(), &scripted{answer: fail})
	if _, err := e.Complete(context.Background(), "x"); err == nil || err.Error() != "boom" {
		t.Errorf("error %v", err)
	}
	if h := e.History(); roles(h) != "s" {
		t.Errorf("history after a failure: %q, want only the system prompt", roles(h))
	}
}

func TestEngineStream(t *testing.T) {
	e := NewEngineWithProvider(DefaultConfig(), &scripted{answer: echo})
	var text string
	for tok := range e.CompleteStream(context.Background(), "a b") {
		if tok.Error != nil {
			t.Fatal(tok.Error)
		}
		text += tok.Text
	}
	if text != "re: a b" {
		t.Errorf("streamed %q", text)
	}
	if h := e.History(); roles(h) != "sua" || h[2].Content != "re: a b" {
		t.Errorf("history %q; want the streamed reply recorded whole", roles(h))
	}
}

func TestEngineStreamError(t *testing.T) {
	e := NewEngineWithProvider(DefaultConfig(), &scripted{answer: fail})
	toks := collect(e.CompleteStream(context.Background(), "x"))
	if len(toks) != 1 || toks[0].Error == nil {
		t.Errorf("tokens %+v, want one error", toks)
	}
	// As with Complete, a prompt that got no answer is not kept.
	if h := e.History(); roles(h) != "s" {
		t.Errorf("history after a failed stream: %q, want only the system prompt", roles(h))
	}
}

func TestEngineStreamBeforeLoadKeepsNoPrompt(t *testing.T) {
	e := NewEngine(DefaultConfig())
	collect(e.CompleteStream(context.Background(), "x"))
	if h := e.History(); roles(h) != "s" {
		t.Errorf("history after streaming before Load: %q, want only the system prompt", roles(h))
	}
}

func TestSimulationProvider(t *testing.T) {
	s := &simulationProvider{}
	if got, _ := s.Complete(context.Background(), "", nil); got != "" {
		t.Errorf("no messages: %q", got)
	}
	toks := collect(s.CompleteStream(context.Background(), "", conversation))
	if len(toks) != 1 || toks[0].Text != "make it blue" || !toks[0].Done {
		t.Errorf("tokens %+v, want the last message echoed", toks)
	}
}

func TestAssistant(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ProviderConfig = ProviderConfig{Provider: "simulation"}
	a := NewAssistant("Helper", NewEngine(cfg))
	if a.Name() != "Helper" || a.IsReady() || a.IsLoading() {
		t.Errorf("new assistant: name %q, ready %v, loading %v", a.Name(), a.IsReady(), a.IsLoading())
	}
	done := make(chan error)
	a.LoadAsync(func(err error) { done <- err })
	a.LoadAsync(nil) // already loading or loaded: ignored
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !a.IsReady() || a.IsLoading() || a.LoadErr() != nil {
		t.Errorf("after loading: ready %v, loading %v, err %v", a.IsReady(), a.IsLoading(), a.LoadErr())
	}
	a.LoadAsync(func(error) { t.Error("LoadAsync on a ready assistant loaded again") })
}

func TestAssistantChat(t *testing.T) {
	p := &scripted{answer: echo}
	a := NewAssistant("A", NewEngineWithProvider(DefaultConfig(), p))
	ctx := context.Background()
	if got, _ := a.Chat(ctx, "hi"); got != "re: hi" {
		t.Errorf("Chat: %q", got)
	}
	var streamed string
	for tok := range a.ChatStream(ctx, "x y") {
		streamed += tok.Text
	}
	if streamed != "re: x y" {
		t.Errorf("ChatStream: %q", streamed)
	}
	if _, err := a.Summarize(ctx, "long text"); err != nil || !strings.HasPrefix(p.sent[len(p.sent)-1].Content, "Summarize the following text concisely:\n\nlong text") {
		t.Errorf("Summarize sent %q (err %v)", p.sent[len(p.sent)-1].Content, err)
	}
	a.ClearHistory()
	p.answer = func(string) (string, error) { return "first\n\nsecond\nthird", nil }
	got, err := a.Suggest(ctx, "hel")
	if err != nil || strings.Join(got, "|") != "first|second|third" {
		t.Errorf("Suggest: %q, %v; want three lines, blank ones dropped", got, err)
	}
	if !strings.HasSuffix(p.sent[len(p.sent)-1].Content, "\nhel") || roles(p.sent) != "su" {
		t.Errorf("Suggest sent %q after ClearHistory: %q", p.sent[len(p.sent)-1].Content, roles(p.sent))
	}
	p.answer = fail
	if _, err := a.Suggest(ctx, "x"); err == nil {
		t.Error("Suggest hid the provider's error")
	}
}

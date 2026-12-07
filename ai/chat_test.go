package ai_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"

	"github.com/amken3d/immygo/ai"
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/ui/uitest"
)

// replier answers every prompt with reply, or fails with err.
type replier struct {
	reply string
	err   error
}

func (r replier) Name() string { return "replier" }

func (r replier) Complete(context.Context, string, []ai.Message) (string, error) {
	return r.reply, r.err
}

func (r replier) CompleteStream(context.Context, string, []ai.Message) <-chan ai.StreamToken {
	ch := make(chan ai.StreamToken, 1)
	ch <- ai.StreamToken{Text: r.reply, Done: true, Error: r.err}
	close(ch)
	return ch
}

func chatApp(t *testing.T, p ai.Provider) (*ai.ChatPanel, *uitest.App) {
	t.Helper()
	cp := ai.NewChatPanel(ai.NewAssistant("A", ai.NewEngineWithProvider(ai.DefaultConfig(), p)))
	app := uitest.New(t, func() ui.View {
		return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions { return cp.Layout(gtx, th) })
	})
	return cp, app
}

// waitFor moves time until label is on screen: the reply comes from
// another goroutine, and the panel checks for it every 50 ms.
func waitFor(t *testing.T, app *uitest.App, label string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if app.Has(label) {
			return
		}
		app.Advance(50 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("%q never appeared", label)
}

// The send button: 32 dp, inset 12 dp from the right and 8 dp from the top.
const sendX, sendY = 800 - 12 - 16, 8 + 16

func TestChatPanelShowsTheReply(t *testing.T) {
	cp, app := chatApp(t, replier{reply: "Hello, Ada"})
	cp.SendMessage("")
	cp.SendMessage("hi there")
	if !app.Has("hi there") {
		t.Fatal("the message is not shown at once")
	}
	waitFor(t, app, "Hello, Ada")
	if n := len(cp.Messages); n != 2 {
		t.Errorf("%d messages, want the message and the reply (an empty message is not sent)", n)
	}
}

func TestChatPanelSendButtonAndEnter(t *testing.T) {
	cp, app := chatApp(t, replier{reply: "ok"})
	app.ClickAt(sendX, sendY) // nothing typed: nothing sent
	cp.Input.SetText("by button")
	app.ClickAt(sendX, sendY)
	waitFor(t, app, "ok")
	if cp.Input.Text() != "" {
		t.Errorf("the input still holds %q after sending", cp.Input.Text())
	}
	cp.Input.SetText("by enter")
	app.ClickAt(100, sendY) // focus the input
	app.Press(key.NameReturn)
	waitFor(t, app, "by enter")
	if n := len(cp.Messages); n < 3 || cp.Messages[0].Content != "by button" || cp.Messages[2].Content != "by enter" {
		t.Errorf("messages %+v", cp.Messages)
	}
}

func TestChatPanelShowsErrors(t *testing.T) {
	cp, app := chatApp(t, replier{err: errors.New("no model")})
	cp.SendMessage("hi")
	waitFor(t, app, "Error: no model")
}

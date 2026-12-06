package ui

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/amken3d/immygo/theme"
)

var checkSize = image.Pt(400, 300)

func TestCheckViewClean(t *testing.T) {
	resetRedraw(t)
	build := func() View { return VStack(Text("hi"), Button("ok")) }
	if w := CheckView(theme.FluentLight(), checkSize, 0, build); len(w) != 0 {
		t.Fatalf("warnings for a clean view: %q", w)
	}
}

func TestCheckViewStatefulInBuild(t *testing.T) {
	resetRedraw(t)
	build := func() View { return DataGrid(Col("a")) } // a new grid every frame
	w := CheckView(theme.FluentLight(), checkSize, 0, build)
	if len(w) != 1 || !strings.Contains(w[0], "stateful widget") {
		t.Fatalf("want one stateful-widget warning, got %q", w)
	}
}

func TestCheckViewStateSetInBuild(t *testing.T) {
	resetRedraw(t)
	s := NewState(0)
	build := func() View {
		s.Set(s.Get() + 1) // changes state while building
		return Text("n")
	}
	w := CheckView(theme.FluentLight(), checkSize, 0, build)
	if len(w) != 1 || !strings.Contains(w[0], "changed a State") {
		t.Fatalf("want one changed-a-State warning, got %q", w)
	}
}

func TestCheckViewRepeatable(t *testing.T) {
	resetRedraw(t)
	build := func() View { return DataGrid(Col("a")) }
	for i := 0; i < 2; i++ {
		if w := CheckView(theme.FluentLight(), checkSize, 0, build); len(w) != 1 {
			t.Fatalf("call %d: want one warning, got %q", i+1, w)
		}
	}
}

func TestCheckViewRestoresDebug(t *testing.T) {
	resetRedraw(t)
	oldOut, oldDebug := buildWarnOut, debugEnabled
	CheckView(theme.FluentLight(), checkSize, 0, func() View { return DataGrid(Col("a")) })
	if buildWarnOut != oldOut || debugEnabled != oldDebug {
		t.Fatal("CheckView did not restore the debug writer and flag")
	}
}

// A goroutine started by New() that sets State while CheckView runs is the
// pattern the skill teaches for live data; it must not race with CheckView
// switching the checks on and off (go test -race).
func TestCheckViewWithLiveGoroutine(t *testing.T) {
	resetRedraw(t)
	s := NewState(0)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
				s.Set(i)
			}
		}
	}()
	for i := 0; i < 3; i++ {
		CheckView(theme.FluentLight(), checkSize, 0, func() View { return Text(fmt.Sprint(s.Get())) })
	}
	close(stop)
	<-done
}

// Inputs made in build are caught too, not only grids and trees.
func TestCheckViewInputInBuild(t *testing.T) {
	resetRedraw(t)
	w := CheckView(theme.FluentLight(), checkSize, 0, func() View { return Input() })
	if len(w) != 1 || !strings.Contains(w[0], "stateful widget") {
		t.Fatalf("want one stateful-widget warning for Input in build, got %q", w)
	}
}

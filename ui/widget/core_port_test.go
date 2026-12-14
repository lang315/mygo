package widget

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The behavior of the core the port to ui 1.0 has to keep: what builds read,
// the focus and the state of widgets that move, and what a change costs.

// mounted makes a Tester of w on a goroutine of its own, so that a deadlock
// fails the test that has it and not those after it.
func mounted(t *testing.T, w Control) *ui.Tester {
	t.Helper()
	done := make(chan *ui.Tester, 1)
	go func() { done <- ui.NewTester(View(w), 800, 600) }()
	return received(t, done)
}

func TestCustomBindingCallsAGetter(t *testing.T) {
	l := Label("first")
	tt := mounted(t, VBox(0).Add(l, Custom(func(*ui.Context) ui.Element {
		return ui.Text(func() string { return "copy of " + l.Text() })
	})))
	if !tt.HasText("copy of first") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestCustomBuildCallsGettersAndSetters(t *testing.T) {
	l := Label("first")
	tt := mounted(t, VBox(0).Add(l, Custom(func(*ui.Context) ui.Element {
		l.SetTooltip("read")
		return ui.Text("copy of " + l.Text())
	})))
	if !tt.HasText("copy of first") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestChangeCallsSetters(t *testing.T) {
	l := Label("first")
	done := make(chan struct{})
	go func() {
		defer close(done)
		Change(func() { l.SetText(l.Text() + " and second") })
	}()
	received(t, done)
	if got := l.Text(); got != "first and second" {
		t.Fatalf("text %q", got)
	}
}

func TestCustomInACustom(t *testing.T) {
	inner := newGauge().SetValue(1)
	tt := mounted(t, Custom(func(*ui.Context) ui.Element {
		return ui.Column().Children(func() {
			ui.Text("outer " + strconv.Itoa(inner.value))
			View(inner)()
		})
	}))
	inner.SetValue(2)
	tt.Frame()
	for _, want := range []string{"outer 2", "value 2"} {
		if !tt.HasText(want) {
			t.Errorf("texts %q, want %q", tt.Texts(), want)
		}
	}
}

// pair is a control whose two fields change together.
type pair struct {
	*CustomWidget
	a, b int
}

// A build sees what a Change on another goroutine writes whole or not at all,
// in a Custom inside another too, and go test -race sees no race.
func TestCustomBuildSeesAWholeChange(t *testing.T) {
	p, torn := &pair{}, 0
	p.CustomWidget = Custom(func(*ui.Context) ui.Element {
		if p.a != p.b {
			torn++
		}
		return ui.Text(strconv.Itoa(p.a))
	})
	tt := mounted(t, Custom(func(*ui.Context) ui.Element {
		if p.a != p.b {
			torn++
		}
		return ui.Column().Children(View(p))
	}))
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 300 {
			Change(func() { p.a++; p.b++ })
		}
	}()
	for running := true; running; {
		tt.Frame()
		select {
		case <-done:
			running = false
		default:
		}
	}
	tt.Frame()
	if torn != 0 || !tt.HasText("300") {
		t.Fatalf("%d builds saw half a change; texts %q, want 300", torn, tt.Texts())
	}
}

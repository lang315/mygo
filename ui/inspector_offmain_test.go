//go:build !mygo_noinspector

package ui

import (
	"bytes"
	"log"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/internal/surface"
	"github.com/egoist/mygo/internal/wait"
)

// A Tester driven on its test's goroutine once a window showed holds the
// graph's turn (graphTurn): its frames and handlers use the signals off
// the main thread, which nothing else uses then, and are not reported;
// its view's untracked read is still found. A goroutine of its own is.
func TestInspectorTesterAfterAWindowIsNotOffMain(t *testing.T) {
	n, once := NewSignal(0), NewSignal(0)
	tt := NewTester(func() {
		_ = once.Get() // in the body, once: untracked
		Textf("n %d", n)
		Button("more").OnClick(func() { n.Set(n.Peek() + 1) })
	}, 400, 300)
	defer tt.Close()
	host := windowsMain.Load()
	windowsMain.Store(&graphHost{post: func(func()) bool { return false }, isMain: func() bool { return false }})
	seen, order := inspOffMain.seen, inspOffMain.order
	inspOffMain.seen, inspOffMain.order = nil, nil
	var logged bytes.Buffer
	w := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() {
		log.SetOutput(w)
		windowsMain.Store(host)
		inspOffMain.seen, inspOffMain.order = seen, order
	})
	// The window's inspector, which watches for uses off the main thread.
	attachInspector(&windowHost{e: tt.e, conn: &surface.Conn{DevTools: true}})
	for range 2 {
		tt.Click("more")
		tt.Frame()
	}
	if logged.Len() > 0 || len(inspOffMain.order) > 0 {
		t.Fatalf("a Tester's own work reported off the main thread: %s", logged.String())
	}
	if tt.Find("n 2"); n.Peek() != 2 {
		t.Fatalf("n = %d after two clicks", n.Peek())
	}
	if len(tt.Untracked()) == 0 {
		t.Error("the view's untracked read was not found")
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		n.Get()
		n.Set(9)
	}()
	wait.For(t, "the goroutine", done)
	if !strings.Contains(logged.String(), "reads a signal on a goroutine") || !strings.Contains(logged.String(), "writes a signal on a goroutine") {
		t.Errorf("a goroutine of its own was not reported: %q", logged.String())
	}
}

// A signal read or written on a goroutine is logged with its place, once,
// and listed among the issues; on the main thread it is not.
func TestInspectorSignalsOffMain(t *testing.T) {
	n := NewSignal(0)
	tt := NewTester(func() { Textf("n %d", n) }, 1000, 600)
	defer tt.Close()
	var elsewhere atomic.Bool
	host, hook := windowsMain.Load(), reactive.UsedOffMain
	windowsMain.Store(&graphHost{
		post:   func(func()) bool { return false },
		isMain: func() bool { return !elsewhere.Load() },
	})
	reactive.UsedOffMain = nil
	seen, order := inspOffMain.seen, inspOffMain.order
	inspOffMain.seen, inspOffMain.order = nil, nil
	var logged bytes.Buffer
	w := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() {
		log.SetOutput(w)
		windowsMain.Store(host)
		reactive.UsedOffMain = hook
		inspOffMain.seen, inspOffMain.order = seen, order
	})
	attachInspector(&windowHost{e: tt.e, conn: &surface.Conn{DevTools: true}})
	in := tt.e.insp.(*inspector)

	n.Get()
	n.Set(1)
	if logged.Len() > 0 {
		t.Fatalf("logged on the main thread: %s", logged.String())
	}
	// One goroutine at a time, waited for: the test breaks nothing.
	done := make(chan struct{})
	elsewhere.Store(true)
	go func() {
		defer close(done)
		for i := range 3 {
			n.Get()
			n.Set(i + 2)
		}
	}()
	wait.For(t, "the goroutine", done)
	elsewhere.Store(false)

	lines := strings.Split(strings.TrimSpace(logged.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "reads a signal on a goroutine") || !strings.Contains(lines[1], "writes a signal on a goroutine") {
		t.Fatalf("logged %q, want one read and one write", lines)
	}
	for _, l := range lines {
		if !strings.Contains(l, "inspector_offmain_test.go:") {
			t.Errorf("%q does not name the place", l)
		}
	}
	openInspector(tt, in)
	tt.Click("Issues")
	for _, want := range []string{"A signal is read on a goroutine at ", "A signal is written on a goroutine at "} {
		found := false
		for _, s := range shownTexts(tt) {
			found = found || strings.HasPrefix(s, want)
		}
		if !found {
			t.Errorf("the Issues tab is missing %q: %q", want, shownTexts(tt))
		}
	}
}

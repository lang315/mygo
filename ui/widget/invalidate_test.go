package widget

import (
	"runtime"
	"sync"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
)

// recordInvalidations has a change record the windows it redraws, instead
// of redrawing them, until the test ends.
func recordInvalidations(t *testing.T) (redrawn func() map[*mygo.Window]int) {
	t.Helper()
	var rec sync.Mutex
	got := map[*mygo.Window]int{}
	prev := tell
	tell = func(win *window) {
		defer prev(win)
		// Telling a window may wait for the main thread, where a binding
		// reads a widget under mu: change tells once mu is released.
		// Another window's thread may hold mu for a moment; one who told
		// under it never lets go while this spins.
		locked := false
		for range 1_000_000 {
			if locked = mu.TryLock(); locked {
				break
			}
			runtime.Gosched()
		}
		if !locked {
			t.Error("told under mu")
			return
		}
		var w *mygo.Window
		if win.form != nil {
			w = win.form.win
		}
		mu.Unlock()
		if w == nil {
			return // a Tester's
		}
		rec.Lock()
		got[w]++
		rec.Unlock()
	}
	t.Cleanup(func() { tell = prev })
	// A window takes a change on its thread, and one change it has not
	// taken yet holds the next. A window that takes without a pause puts
	// the take off on a timer (come), so a turn of the main thread is not
	// enough: wait until the forms' windows took what they were told.
	taken := func() {
		t.Helper()
		// A form's view may be a Tester's, which takes at its frames only,
		// or a closed window's, which never does: wait for those that run
		// what is posted to them.
		var views []*window
		mu.Lock()
		for _, w := range windows {
			if w.form != nil && w.form.win != nil {
				views = append(views, w)
			}
		}
		mu.Unlock()
		live := map[*window]bool{}
		for _, w := range views {
			w.c.Post(func() { live[w] = true })
		}
		mygo.RunOnMain(func() {})
		wait.Until(t, "the windows to take their changes", func() (done bool) {
			// On the main thread, so that the take under way has ended.
			mygo.RunOnMain(func() {
				mu.Lock()
				defer mu.Unlock()
				done = true
				for w := range live {
					done = done && !w.posted
				}
			})
			return done
		})
	}
	taken()
	return func() map[*mygo.Window]int {
		t.Helper()
		taken()
		rec.Lock()
		defer rec.Unlock()
		out := map[*mygo.Window]int{}
		for w, n := range got {
			out[w] = n
		}
		clear(got)
		return out
	}
}

// showFrame shows content in a window and draws a frame, so the window's
// keeper has seen what it holds.
func showFrame(t *testing.T, content Control) (*Form, *mygo.Window) {
	t.Helper()
	f := NewForm("Invalidate", 300, 200)
	f.SetContent(content)
	return f, showFormFrame(t, f)
}

func showFormFrame(t *testing.T, f *Form) *mygo.Window {
	t.Helper()
	f.Show()
	t.Cleanup(f.Close)
	fw := lastFake(t)
	mygo.RunOnMain(func() { fw.FakeSurface().Frame() })
	return f.Native()
}

func wantRedrawn(t *testing.T, got map[*mygo.Window]int, want ...*mygo.Window) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("redrew %d windows, want %d", len(got), len(want))
	}
	for _, w := range want {
		if got[w] == 0 {
			t.Errorf("did not redraw a window that shows the widget")
		}
	}
}

func TestChangeRedrawsOnlyTheWindowHoldingTheWidget(t *testing.T) {
	a, b := Label("a"), Label("b")
	_, wa := showFrame(t, a)
	_, wb := showFrame(t, b)
	redrawn := recordInvalidations(t)
	a.SetText("a2")
	wantRedrawn(t, redrawn(), wa)
	b.SetText("b2")
	wantRedrawn(t, redrawn(), wb)
}

func TestChangeRedrawsEveryWindowHoldingTheWidget(t *testing.T) {
	l := Label("both")
	_, wa := showFrame(t, VBox(0).Add(l))
	_, wb := showFrame(t, VBox(0).Add(l))
	redrawn := recordInvalidations(t)
	l.SetText("changed")
	wantRedrawn(t, redrawn(), wa, wb)
}

func TestChangeOfAWidgetNoWindowBuiltRedrawsNothing(t *testing.T) {
	showFrame(t, Label("shown"))
	lost := Label("never added")
	redrawn := recordInvalidations(t)
	lost.SetText("still nowhere")
	wantRedrawn(t, redrawn())
}

func TestChangeOfAHiddenWidgetRedrawsItsWindow(t *testing.T) {
	l := Label("hidden soon")
	_, w := showFrame(t, VBox(0).Add(l))
	l.SetVisible(false)
	fw := lastFake(t)
	mygo.RunOnMain(func() { fw.FakeSurface().Frame() })
	redrawn := recordInvalidations(t)
	l.SetText("while hidden")
	wantRedrawn(t, redrawn(), w)
}

func TestFormSetterRedrawsOnlyItsOwnWindow(t *testing.T) {
	fa, wa := showFrame(t, Label("a"))
	showFrame(t, Label("b"))
	redrawn := recordInvalidations(t)
	fa.SetTitle("renamed")
	wantRedrawn(t, redrawn(), wa)
}

func TestAddToABoxRedrawsTheBoxsWindows(t *testing.T) {
	box := VBox(0)
	_, wa := showFrame(t, box)
	showFrame(t, Label("elsewhere"))
	redrawn := recordInvalidations(t)
	box.Add(Label("new"))
	wantRedrawn(t, redrawn(), wa)
}

// With 20 windows, one change redraws one, where it redrew 20.
func TestOneChangeAmongTwentyWindowsRedrawsOne(t *testing.T) {
	labels := make([]*LabelWidget, 20)
	wins := make([]*mygo.Window, 20)
	for i := range labels {
		labels[i] = Label("l")
		_, wins[i] = showFrame(t, labels[i])
	}
	redrawn := recordInvalidations(t)
	labels[7].SetText("changed")
	wantRedrawn(t, redrawn(), wins[7])
}

// A widget hidden when its window first draws, as an error label is until
// there is an error, still tells the window when it shows.
func TestShowingAWidgetHiddenFromTheStartRedrawsItsWindow(t *testing.T) {
	l := Label("error").SetVisible(false)
	_, w := showFrame(t, VBox(0).Add(l))
	redrawn := recordInvalidations(t)
	l.SetVisible(true)
	wantRedrawn(t, redrawn(), w)
}

func TestDialogSubtitleShownAfterBeingEmptyRedrawsTheDialog(t *testing.T) {
	d := NewDialog(nil, "Title", "", 300, 200, Label("content"))
	w := showFormFrame(t, d.Form)
	redrawn := recordInvalidations(t)
	d.SetSubtitle("later")
	wantRedrawn(t, redrawn(), w)
}

// A widget in two windows, hidden in both, is held by both.
func TestShowingAWidgetHiddenInTwoWindowsRedrawsBoth(t *testing.T) {
	l := Label("both")
	_, wa := showFrame(t, VBox(0).Add(l))
	_, wb := showFrame(t, VBox(0).Add(l))
	l.SetVisible(false)
	for _, fw := range fb.Windows()[len(fb.Windows())-2:] {
		mygo.RunOnMain(func() { fw.FakeSurface().Frame() })
	}
	redrawn := recordInvalidations(t)
	l.SetVisible(true)
	wantRedrawn(t, redrawn(), wa, wb)
}

// A widget hidden in a Grid's cell when its window first draws still tells
// the window when it shows, as one in a box does.
func TestShowingAGridWidgetHiddenFromTheStartRedrawsItsWindow(t *testing.T) {
	l := Label("error").SetVisible(false)
	_, w := showFrame(t, Grid(0, 0).Attach(Label("shown"), 0, 0, 1, 1).Attach(l, 1, 0, 1, 1))
	redrawn := recordInvalidations(t)
	l.SetVisible(true)
	wantRedrawn(t, redrawn(), w)
}

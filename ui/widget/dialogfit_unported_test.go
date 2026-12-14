//go:build widget_unported

package widget

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
)

// Measuring builds the content headless: it must start nothing, post nothing
// and call no handler, so the real build after it is the first as far as the
// app can tell.
func TestDialogFitMeasureIsInert(t *testing.T) {
	var calls atomic.Int32
	hook := func() { calls.Add(1) }
	webViewCreateHook.Store(&hook)
	t.Cleanup(func() { webViewCreateHook.Store(nil) })
	items := make([]litem, 50)
	for i := range items {
		items[i] = litem{fmt.Sprint("k", i), fmt.Sprint("Item ", i)}
	}
	handler := func() { calls.Add(1) }
	content := VBox(4).Add(
		Label("title"),
		WebBrowser(),
		ComboBox(Option{"a", "A"}, Option{"b", "B"}).SetValue("b").OnChange(handler),
		TextBox().SetText("x").OnChange(handler).OnFocusOut(handler).Focus(),
		NumericUpDown(0, 10, 1).SetValue(3).OnChange(handler),
		newListBox().SetItems(items).OnSelect(func([]string) { calls.Add(1) }),
		TabControl().AddPage("one", Label("p1")).AddPage("two", Label("p2")),
	)
	d := NewDialog(nil, "Fit inert", "", 500, 0, content)
	qmu.Lock()
	before := posts
	qmu.Unlock()
	opts := mygo.WindowOptions{Width: 500}
	d.fitWindow(&opts)
	qmu.Lock()
	after := posts
	qmu.Unlock()
	if after != before || calls.Load() != 0 {
		t.Errorf("measuring made %d Posts and %d calls (handlers, web views)", after-before, calls.Load())
	}
	if opts.Height == 0 {
		t.Error("no height")
	}
}

// A request made before Show is for the real window, not for the headless
// build that measures: it fires there, once, whatever the dialog's height.
func TestDialogFitLeavesOneShotRequestsToTheRealWindow(t *testing.T) {
	for _, h := range []int{300, 0} {
		// Focus
		tb := TextBox().SetText("abc").Focus()
		fw := fitShow(t, fmt.Sprintf("Fit focus %d", h), 400, h, VBox(4).Add(Label("x"), tb))
		if st := fw.FakeSurface().TextInputState(); !st.Active {
			t.Errorf("height %d: Focus() lost (%+v)", h, st)
		}
		// EnsureVisible
		items := make([]litem, 300)
		for i := range items {
			items[i] = litem{fmt.Sprint("k", i), fmt.Sprint("Item ", i)}
		}
		lb := newListBox().SetItems(items).EnsureVisible("k250")
		fw = fitShow(t, fmt.Sprintf("Fit reveal %d", h), 400, h, lb)
		n, ok := nodeByLabel(fw, "Item 250")
		if !ok || n.Bounds.Y < 0 || n.Bounds.Y+n.Bounds.H > float64(fw.Opts.Height) {
			t.Errorf("height %d: EnsureVisible lost: %v %+v (window %d high)", h, ok, n.Bounds, fw.Opts.Height)
		}
	}
}

// The focus bookkeeping of the measure must not leave a focus-out for the real
// window to report.
func TestDialogFitDoesNotReportAFocusOutOnShow(t *testing.T) {
	for _, h := range []int{300, 0} {
		var outs atomic.Int32
		tb := TextBox().Focus()
		tb.OnFocusOut(func() { outs.Add(1) })
		fitShow(t, fmt.Sprintf("Fit out %d", h), 400, h, VBox(4).Add(Label("x"), tb))
		<-posted()
		if outs.Load() != 0 {
			t.Errorf("height %d: %d focus-outs on show", h, outs.Load())
		}
	}
}

// A web view has no height of its own: a dialog of one counts 300 DIPs for it.
func TestDialogFitCountsAWebBrowserAsThreeHundred(t *testing.T) {
	fw := fitShow(t, "Fit web", 500, 0, WebBrowser())
	if h := fw.Opts.Height; h < 300 {
		t.Errorf("height %d for a dialog of a WebBrowser, want at least 300", h)
	}
}

// A long text counts a few lines, as a list a few rows.
func TestDialogFitCapsAMultilineTextBox(t *testing.T) {
	text := ""
	for i := range 500 {
		text += fmt.Sprintf("line %d\n", i)
	}
	fw := fitShow(t, "Fit text", 500, 0, MultilineTextBox().SetText(text))
	if h := fw.Opts.Height; h > 400 {
		t.Errorf("height %d for 500 lines: want about 8", h)
	}
}

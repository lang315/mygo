package widget

import (
	"fmt"
	"sync/atomic"
	"testing"
)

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
	}
}

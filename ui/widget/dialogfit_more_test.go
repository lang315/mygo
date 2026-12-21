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

type fitRow struct{ ID, Name string }

// A list counts eight rows in a dialog fitted to its content, as the fork's ui
// counted them in its measure (ui 1.0's counts them all): 300 rows open the
// dialog as high as 8 do, and 7 lower.
func TestDialogFitCountsEightRowsOfAList(t *testing.T) {
	key := func(r *fitRow) string { return r.ID }
	text := func(r *fitRow) string { return r.Name }
	col := Column[fitRow]{Title: "Name", Text: text}
	for _, kind := range []string{"ListBox", "DataGridView", "ListView", "TreeView"} {
		height := func(n int) int {
			rows := make([]fitRow, n)
			for i := range rows {
				rows[i] = fitRow{fmt.Sprint(i), fmt.Sprint("Row ", i)}
			}
			var w Control
			switch kind {
			case "ListBox":
				w = ListBox(key, text).SetItems(rows)
			case "DataGridView":
				w = DataGridView(key, col).SetRows(rows)
			case "ListView":
				w = ListView(key, col).SetRows(rows)
			case "TreeView":
				w = TreeView(key, text).SetRoots(rows)
			}
			return fitShow(t, fmt.Sprintf("Fit %s %d", kind, n), 400, 0, w).Opts.Height
		}
		if h7, h8, h300 := height(7), height(8), height(300); h300 != h8 || h7 >= h8 {
			t.Errorf("%s: a fitted dialog of 7, 8 and 300 rows is %d, %d and %d high, want 300 as 8, and 7 lower", kind, h7, h8, h300)
		}
	}
}

//go:build widget_unported

package widget

import (
	"fmt"
	"testing"
)

// Red on ui 1.0, though ListBox is ported: in a dialog fitted to its content
// (height 0) the list is as high as all its items, under the form's scroll
// view, and EnsureVisible scrolls the list, not the view around it.
// A request made before Show is for the real window, not for the headless
// build that measures: it fires there, once, whatever the dialog's height.
func TestDialogFitLeavesOneShotRequestsToTheRealWindowUnported(t *testing.T) {
	for _, h := range []int{300, 0} {
		// EnsureVisible
		items := make([]litem, 300)
		for i := range items {
			items[i] = litem{fmt.Sprint("k", i), fmt.Sprint("Item ", i)}
		}
		lb := newListBox().SetItems(items).EnsureVisible("k250")
		fw := fitShow(t, fmt.Sprintf("Fit reveal %d", h), 400, h, lb)
		n, ok := nodeByLabel(fw, "Item 250")
		if !ok || n.Bounds.Y < 0 || n.Bounds.Y+n.Bounds.H > float64(fw.Opts.Height) {
			t.Errorf("height %d: EnsureVisible lost: %v %+v (window %d high)", h, ok, n.Bounds, fw.Opts.Height)
		}
	}
}

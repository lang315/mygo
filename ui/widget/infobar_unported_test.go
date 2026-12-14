//go:build widget_unported

package widget

import "testing"

// The row of TestInfoBarWarning that the inspector tells.
func TestInfoBarWarningUnported(t *testing.T) {
	useCalm(t, true)
	t.Cleanup(calmOff)
	// The title in semibold, read from the inspector.
	wt := NewTester(t, InfoBar(StatusWarning, "Tiêu đề", "Nội dung"), 600, 400)
	if _, w := inspected(t, wt, "Tiêu đề"); w != 600 {
		t.Errorf("the title's weight is %d, want 600", w)
	}
}

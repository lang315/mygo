package widget

import "testing"

// A hide closes the popup as ClosePopup does: IsOpen is false while it is
// hidden, and OnClosed does not run, then or as it shows again.
func TestPopupEditHideIsNoUserClose(t *testing.T) {
	closed := make(chan struct{}, 4)
	p := newPopupEdit().OnClosed(func() { closed <- struct{}{} })
	tt, f := popupTester(t, p)
	opened(t, p, f)
	p.SetVisible(false)
	tt.Settle()
	if p.IsOpen() {
		t.Fatal("IsOpen is true while the control is hidden")
	}
	p.SetVisible(true)
	noneWithin(t, tt, closed, "OnClosed after a hide")
}

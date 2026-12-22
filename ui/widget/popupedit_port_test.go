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

// A ShowPopup with a hide, either order, leaves it closed, as the fork's
// hide did: closed while hidden, closed as it shows again, and no OnClosed.
func TestPopupEditShowPopupWithAHide(t *testing.T) {
	for _, showFirst := range []bool{true, false} {
		closed := make(chan struct{}, 4)
		p := newPopupEdit().OnClosed(func() { closed <- struct{}{} })
		tt, _ := popupTester(t, p)
		if showFirst {
			p.ShowPopup()
			p.SetVisible(false)
		} else {
			p.SetVisible(false)
			tt.Settle()
			p.ShowPopup()
		}
		tt.Settle()
		if p.IsOpen() {
			t.Fatalf("show first %v: IsOpen is true while hidden", showFirst)
		}
		p.SetVisible(true)
		tt.Settle()
		if p.IsOpen() || tt.Has(ByLabel("Inside")) {
			t.Fatalf("show first %v: the popup shows after the hide", showFirst)
		}
		noneWithin(t, tt, closed, "OnClosed after a hide")
	}
}

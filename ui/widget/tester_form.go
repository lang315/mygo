//go:build widget_unported

package widget

// TestForm returns a Tester of f's view: its header, tool strip, content
// and status strip, in a window of the form's size (600 by 800 where it
// has none, as a form of natural size).
func TestForm(t TB, f *Form) *Tester {
	mu.Lock()
	w, h := f.width, f.height
	mu.Unlock()
	tt := newTester(t, f.view, w, h)
	tt.form = f
	mu.Lock()
	f.tester = tt
	mu.Unlock()
	return tt
}

// Frame draws a frame. A SetSize(width, 0) of the form since the last frame
// first fits the viewport to the content, as it does the window of a shown
// form.
func (t *Tester) Frame() {
	if f := t.form; f != nil {
		mu.Lock()
		width := f.refit
		f.refit = 0
		mu.Unlock()
		if width > 0 {
			h, scroll := f.measureFit(width, nil)
			f.change(func() { f.fitScroll = scroll })
			t.SetSize(width, h)
		}
	}
	t.Tester.Frame()
}

// RequestClose asks to close the form, as its window's close button does:
// OnClose answers, and the form closes unless it says no or a dialog's
// SetDeletable(false) forbids the user to. It settles, so OnClose has
// answered, and reports whether the form closed: an OnClose that runs a
// dialog (Confirm) is still asking when it returns, and the form open. Only a Tester of
// TestForm or TestDialog has a form to close.
func (t *Tester) RequestClose() (closed bool) {
	t.tb.Helper()
	if t.form == nil {
		t.fatalf("RequestClose: not a Tester of a form")
		return false
	}
	if !t.form.closeRequest() {
		t.form.Close()
	}
	t.Settle()
	mu.Lock()
	defer mu.Unlock()
	return t.form.closing
}

// newTester's Tester of a form also held it (Tester.form), and its first
// Frame drew the form's view.

package ui

import "testing"

// A dialog opened from one that closes first gives the focus, as it closes, to
// what had it as the first of those that went opened, whatever the order they
// close in.
func TestFocusReturnsPastADialogGoneFirst(t *testing.T) {
	for _, tc := range []struct {
		name  string
		close []int
	}{
		{"the one it was opened from first", []int{1, 2, 3}},
		{"the two it stands on, the upper first", []int{2, 1, 3}},
		{"the one on top first", []int{3, 2, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := []*Signal[bool]{NewSignal(true), NewSignal(false), NewSignal(false), NewSignal(false)}
			var opener, first Element
			buttons := make([]Element, 4)
			tt := NewTester(func() {
				Dialog(open[0], func(Element) {
					first = Button("first")
					opener = Button("opener")
				})
				for i := 1; i < 4; i++ {
					Dialog(open[i], func(Element) { buttons[i] = Button("inside") })
				}
			}, 400, 400)
			defer tt.Close()
			tt.Frame()
			opener.Focus()
			tt.Frame()
			for i := 1; i < 4; i++ {
				open[i].Set(true)
				tt.Frame()
				if !buttons[i].Focused() {
					t.Fatalf("dialog %d did not take the focus", i)
				}
			}
			for n, i := range tc.close {
				open[i].Set(false)
				tt.Frame()
				if n < 2 && tc.close[0] != 3 && !buttons[3].Focused() {
					t.Fatalf("dialog %d closing took the focus from the one on top", i)
				}
			}
			tt.Frame()
			if !opener.Focused() {
				t.Errorf("the focus is not on the opener; on the first element of its dialog: %v", first.Focused())
			}
		})
	}
}

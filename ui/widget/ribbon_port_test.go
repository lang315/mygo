package widget

import "testing"

// A large button stays large as it changes on a live form: its face, and the
// button itself as it becomes a toggle, are made anew outside the ribbon's
// build.
func TestRibbonLargeStaysLargeAfterChanges(t *testing.T) {
	k := newRibbonKit(t)
	tt := k.tester(800)
	check := func(step, name string) {
		t.Helper()
		img := tt.Image()
		if ink, ok := ribbonRedInk(img, rnode(t, tt, name)); !ok || ink.H < 30 {
			t.Fatalf("%s: Paste's icon is %v (shown %v), want 32 high", step, ink, ok)
		}
	}
	check("at first", "Paste")
	k.paste.SetText("Pasta")
	tt.Frame()
	check("after SetText", "Pasta")
	k.paste.SetIconPNG(testPNG(t, ribbonRed))
	tt.Frame()
	check("after SetIconPNG", "Pasta")
	k.paste.SetToggle(true)
	tt.Frame()
	check("after SetToggle", "Pasta")
}

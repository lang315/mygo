package widget

import "testing"

// Off means unchanged: a form no splash waits on shows one window and has no
// hook, and a hook that ran is cleared.
func TestSplashOffIsUnchanged(t *testing.T) {
	before := len(fb.Windows())
	f := NewForm("SplashOff", 300, 200)
	f.Show()
	defer f.Close()
	if n := len(fb.Windows()) - before; n != 1 {
		t.Fatalf("%d windows made, want 1", n)
	}
	mu.Lock()
	hooked := f.onShown != nil
	mu.Unlock()
	if hooked {
		t.Fatal("a form no splash waits on has a hook")
	}
}

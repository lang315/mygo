package widget

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/wait"
)

func minimumOf(fw interface{ MinimumSize() platform.Size }) [2]int {
	s := fw.MinimumSize()
	return [2]int{s.Width, s.Height}
}

// The minimum size is in the window's options at Show, goes to a window that is
// shown, and is asked again by the next Show.
func TestFormMinimumSizeReachesTheBackend(t *testing.T) {
	f := NewForm("Min form", 600, 400).SetMinimumSize(300, 200)
	f.SetContent(Label("x"))
	f.Show()
	fw := waitFake(t, "Min form")
	if fw.Opts.MinSize != (platform.Size{Width: 300, Height: 200}) {
		t.Errorf("options %v at Show, want 300x200", fw.Opts.MinSize)
	}
	f.SetMinimumSize(350, 250)
	wait.Until(t, "the live minimum size", func() bool { return minimumOf(fw) == [2]int{350, 250} })
	f.Close()
	wait.Until(t, "the window to close", fw.IsClosed)
	f.Show()
	var again bool
	wait.Until(t, "the second window", func() bool {
		for _, w := range fb.Windows() {
			if w != fw && w.Title() == "Min form" && !w.IsClosed() {
				again = w.Opts.MinSize == platform.Size{Width: 350, Height: 250}
				return true
			}
		}
		return false
	})
	if !again {
		t.Error("a reshow lost the minimum size")
	}
	f.Close()
}

func TestDialogSetMinimumSizeReturnsTheDialog(t *testing.T) {
	d := NewDialog(nil, "Min dialog", "", 400, 300, Label("x"))
	if d.SetMinimumSize(200, 100) != d {
		t.Fatal("SetMinimumSize returned another dialog")
	}
	d.Show()
	t.Cleanup(d.Close)
	if fw := waitFake(t, "Min dialog"); fw.Opts.MinSize != (platform.Size{Width: 200, Height: 100}) {
		t.Errorf("options %v, want 200x100", fw.Opts.MinSize)
	}
}

// A dialog that fits to its content is no lower than its minimum height.
func TestFitIsNoLowerThanTheMinimumHeight(t *testing.T) {
	d := NewDialog(nil, "Fit min", "", 500, 0, Label("short")).SetMinimumSize(0, 400)
	d.Show()
	t.Cleanup(d.Close)
	if h := waitFake(t, "Fit min").Opts.Height; h < 400 {
		t.Errorf("fitted to %d, below the minimum 400", h)
	}
}

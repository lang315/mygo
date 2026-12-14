//go:build widget_unported

package widget

import (
	"testing"
)

// A form of badges, info bars and empty states allocates in a frame only
// what ui allocates for the buttons in it: as many allocations as a form of
// those buttons alone, with and without a skin.
func TestStatusControlsFrameAllocs(t *testing.T) {
	status := func(i int) Control {
		return VBox(4).Add(
			HBox(0).Add(Badge("Live").SetStatus(StatusRunning).SetDetail("Bước 2/5")),
			InfoBar(StatusWarning, "Cần xác minh", "Tài khoản cần xác minh.").SetAction("Xác minh", func() {}).SetClosable(true),
			EmptyState("Chưa có tài khoản", "Thêm một tài khoản.").SetIcon(emptyIcon).SetAction("Thêm", func() {}),
		)
	}
	// The buttons the three hold: the info bar's action and close (an icon
	// button), and the empty state's Suggested action.
	buttons := func(i int) Control {
		return VBox(4).Add(Button("Xác minh").OnClick(func() {}), Button("").SetIcon(closeIcon).OnClick(func() {}),
			Button("Thêm").Suggested().OnClick(func() {}))
	}
	for _, skin := range []bool{false, true} {
		if skin {
			useCalm(t, true)
			t.Cleanup(calmOff)
		}
		got := (frameAllocs(status, 40) - frameAllocs(status, 20)) / 20
		want := (frameAllocs(buttons, 40) - frameAllocs(buttons, 20)) / 20
		if got > want+0.2 {
			t.Errorf("skin %v: a form of the three allocates %.2f a frame, its buttons alone %.2f", skin, got, want)
		}
	}
}

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// What a scroll area as large as the window shows in part is as large as that
// part, and a click on it lands there; what the window alone cuts keeps its box.
func TestTesterBoundsOfWhatAScrollAreaCuts(t *testing.T) {
	clicks := make(chan bool, 1)
	content := func() Control {
		return VBox(0).Add(MultilineTextBox().SetSize(100, 95), Button("ok").OnClick(func() { clicks <- true }), Button("under"))
	}
	ok := ByRole(ui.RoleButton).Label("ok")
	tt := NewTester(t, ScrollPanel(content()).Vertical(), 300, 100)
	if r := tt.Find(ok).Bounds(); r.Y != 95 || r.H != 5 {
		t.Errorf("in a scroll area: %v, want the 5 that show at 95", r)
	}
	tt.Find(ok).Click()
	received(t, clicks)
	if r := NewTester(t, content(), 300, 100).Find(ok).Bounds(); r.Y != 95 || r.H < 20 {
		t.Errorf("cut by the window alone: %v, want its whole box", r)
	}
}

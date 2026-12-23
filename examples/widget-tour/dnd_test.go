package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

func TestTourDragChipOntoTheZone(t *testing.T) {
	tt := widget.NewTester(t, tour(nil), 1000, 700)
	tt.Find(widget.ByLabel("Containers")).Click()
	tt.Find(widget.ByRole(ui.RoleTreeItem).Label("Drag and drop")).Click()
	a, b := tt.Find(widget.ByLabel("Drag me")).Bounds(), tt.Find(widget.ByLabel("Drop here")).Bounds()
	from, to := a.Center(), b.Center()
	tt.Press(from, 0)
	for i := float32(1); i <= 4; i++ {
		tt.MoveTo(ui.Point{X: from.X + (to.X-from.X)*i/4, Y: from.Y + (to.Y-from.Y)*i/4})
	}
	tt.Release(to)
	tt.Settle()
	if !tt.Has(widget.ByLabel("Dropped a chip")) {
		t.Fatalf("texts %q", tt.Texts())
	}
}

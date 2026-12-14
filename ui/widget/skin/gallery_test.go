package skin

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

type galleryRow struct{ ID, Name, State string }

type galleryNode struct{ ID string }

// galleryStates puts the gallery's controls in the states a still frame can
// show: a chosen grid row, and the pointer over the plain button.
func galleryStates(tt *widget.Tester) {
	tt.Find(widget.ByRole(ui.RoleRow).Label("Grace").Nth(0)).Click() // the grid's; the list view's is next
	r := tt.Find(widget.ByLabel("Plain")).Bounds()
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
}

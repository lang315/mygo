package skin

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The cell being edited reads, its text all chosen as F2 leaves it and typed
// anew, and its row keeps its height: the editor stands in the row chosen,
// whose text has another color.
func TestGridEditor(t *testing.T) {
	for _, l := range looks() {
		t.Run(l.String(), func(t *testing.T) {
			grid := gridOf().EditColumn("Name", widget.CellEditor[sizeRow]{Set: func(r *sizeRow, s string) { r.Name = s }})
			tt, _ := showIn(t, grid, 400, 300, l)
			at := nodeOf(t, tt, ui.RoleRow, "Grace")
			tt.ClickAt(ui.Point{X: at.X + 40, Y: at.Y + at.H/2})
			tt.Settle()
			under := nodeOf(t, tt, ui.RoleRow, "Edsger")
			tt.Key(0, ui.KeyF2)
			tt.Settle()
			read := func(state string) {
				t.Helper()
				in := nodeOf(t, tt, ui.RoleTextField, "Name")
				if r := nodeOf(t, tt, ui.RoleRow, "Grace"); in.Y < r.Y || in.Y+in.H > r.Y+r.H {
					t.Errorf("%s: the editor %v is not within its row %v", state, in, r)
				}
				// The first letters, away from the border and the caret, and what
				// is most under them: the field, or the selection.
				in.X, in.Y, in.W, in.H = in.X+9, in.Y+4, 20, in.H-8
				var ground style.Color
				seen := map[style.Color]int{}
				for y := range int(in.H) {
					for x := range int(in.W) {
						c := px(tt, in.X+float32(x), in.Y+float32(y))
						if seen[c]++; seen[c] > seen[ground] {
							ground = c
						}
					}
				}
				if _, k := strongest(tt, in, ground); k < 4.5 {
					t.Errorf("%s: the text's contrast with %v is %.2f, want 4.5", state, ground, k)
				}
			}
			read("chosen")
			tt.Type("WWWWWW")
			tt.Settle()
			read("typed")
			if r := nodeOf(t, tt, ui.RoleRow, "Edsger"); r != under {
				t.Errorf("the row under the one edited went from %v to %v", under, r)
			}
		})
	}
}

// The row of the cell being edited keeps its height where its text gives it,
// over the rows' least: a line taller than the editor's least would make (a
// large text scale here, Windows' metrics at 1.1).
func TestGridEditorKeepsATallRow(t *testing.T) {
	for _, scale := range []float32{1.5, 2} {
		grid := gridOf().EditColumn("Name", widget.CellEditor[sizeRow]{Set: func(r *sizeRow, s string) { r.Name = s }})
		tt, _ := showIn(t, grid, 400, 300, look{nil, false, scale})
		at := nodeOf(t, tt, ui.RoleRow, "Grace")
		tt.ClickAt(ui.Point{X: at.X + 40, Y: at.Y + at.H/2})
		tt.Settle()
		before := nodeOf(t, tt, ui.RoleRow, "Grace")
		tt.Key(0, ui.KeyF2)
		tt.Settle()
		if r := nodeOf(t, tt, ui.RoleRow, "Grace"); r != before {
			t.Errorf("at %v the row edited went from %v to %v", scale, before, r)
		}
	}
}

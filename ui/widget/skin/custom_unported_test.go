//go:build widget_unported

package skin

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui/widget"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// The rows a grid keeps take the row height of a skin made with New, after
// Calm's.
func TestKeptRowsResizeOnNew(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	var builds atomic.Int32
	grid := widget.DataGridView(func(r *sizeRow) string { return r.ID },
		widget.Column[sizeRow]{Title: "Name", Text: func(r *sizeRow) string { builds.Add(1); return r.Name }},
	).SetRows([]sizeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).SetSize(0, 180)
	note := widget.Label("one")
	tt := widget.NewTester(t, widget.VBox(8).Add(note, grid), 600, 400)
	Use(Calm)
	tt.Frame()
	rows, _ := gridHeights(t, tt)
	wantRows(t, "after Use(Calm)", rows, 30)
	builds.Store(0)
	note.SetText("two")
	tt.Frame()
	if n := builds.Load(); n != 0 {
		t.Fatalf("a frame that changed only a label built %d cells: the grid keeps no rows, and the test sees nothing", n)
	}
	l, d := Calm.Tokens(false), Calm.Tokens(true)
	l.RowHeight, d.RowHeight = 40, 40
	Use(New("Tall", l, d))
	tt.Frame()
	rows, _ = gridHeights(t, tt)
	wantRows(t, "after Use(New) with RowHeight 40", rows, 40)
	if l, d := skinhook.Get(false), skinhook.Get(true); l == nil || d == nil || l.RowHeight != 40 || d.RowHeight != 40 {
		t.Errorf("the hook's tokens are %p and %p, want the new skin's, RowHeight 40", l, d)
	}
}

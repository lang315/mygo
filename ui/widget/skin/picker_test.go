package skin

import (
	"testing"

	_ "github.com/egoist/mygo/locales/vi"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The picker's boxes, in their order.
const (
	skinBox = iota
	paletteBox
	densityBox
)

func box(tt *widget.Tester, i int) *widget.Node {
	return tt.Find(widget.ByRole(ui.RolePopUpButton).Nth(i))
}

// choose opens box i and clicks its option text, as the user does.
func choose(t *testing.T, tt *widget.Tester, i int, text string) {
	t.Helper()
	box(tt, i).Click()
	tt.Find(widget.ByRole(ui.RoleListItem).Label(text)).Click()
}

// options opens box i and returns its options' texts, then closes it.
func options(t *testing.T, tt *widget.Tester, i int) []string {
	t.Helper()
	box(tt, i).Click()
	var out []string
	for _, n := range tt.FindAll(widget.ByRole(ui.RoleListItem)) {
		out = append(out, n.Label())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Settle()
	return out
}

// shows reports whether the window shows the text s.
func shows(tt *widget.Tester, s string) bool { return tt.HasText(s) }

func activeID(t *testing.T) string {
	t.Helper()
	a := Active()
	if a == nil {
		t.Fatal("no skin is active")
	}
	return a.ID()
}

package widget

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// With a skin, a ListBox's chosen row is the skin's RowSelected while the
// list has the focus, and the theme's gray without it, as the fork's: in
// the light theme and in the dark one, as the theme turns after the list
// shows.
func TestListBoxChosenRowFollowsTheSkinAndTheFocus(t *testing.T) {
	useCalm(t, true)
	items := make([]litem, 10)
	for i := range items {
		items[i] = litem{fmt.Sprint("k", i), fmt.Sprint("Item ", i)}
	}
	lb := newListBox().SetItems(items).SetSelected("k2")
	other := TextBox().SetAccessibleName("other")
	tt := NewTester(t, VBox(4).Add(other, lb.SetSize(300, 200)), 400, 300)
	row := func(label string) color.RGBA {
		t.Helper()
		tt.Settle()
		b := tt.Find(ByRole(ui.RoleListItem).Label(label)).Bounds()
		return tt.Image().RGBAAt(int(b.X+b.W-20), int(b.Y+b.H/2))
	}
	// want over an unchosen row, which shows the list's ground.
	same := func(got color.RGBA, want style.Color) bool {
		ground, a := row("Item 0"), float64(want.A)/255
		near := func(g, w, b uint8) bool {
			v := float64(w)*a + float64(b)*(1-a)
			return float64(g) > v-2 && float64(g) < v+2
		}
		return near(got.R, want.R, ground.R) && near(got.G, want.G, ground.G) && near(got.B, want.B, ground.B)
	}
	unfocusedLight := row("Item 2")
	tt.Find(ByRole(ui.RoleListItem).Label("Item 2")).Click()
	if got, want := row("Item 2"), skinhook.Get(false).RowSelected; !same(got, want) {
		t.Errorf("light, focused: the chosen row is %v, want the skin's %v", got, want)
	}
	if same(unfocusedLight, skinhook.Get(false).RowSelected) {
		t.Errorf("light, without the focus: the chosen row is the skin's %v, want the theme's gray", unfocusedLight)
	}
	tt.SetDark(true)
	if got, want := row("Item 2"), skinhook.Get(true).RowSelected; !same(got, want) {
		t.Errorf("dark after the list showed, focused: the chosen row is %v, want the skin's %v", got, want)
	}
	tt.Find(ByLabel("other")).Click()
	got := row("Item 2")
	if same(got, skinhook.Get(true).RowSelected) || int(got.R)+int(got.G)+int(got.B) > 3*128 {
		t.Errorf("dark, without the focus: the chosen row is %v, want the dark theme's gray", got)
	}
	// Another skin after the list showed: its color.
	tt.Find(ByRole(ui.RoleListItem).Label("Item 2")).Click()
	useSkinNamed(t, "Classic", false)
	if got, want := row("Item 2"), skinhook.Get(true).RowSelected; !same(got, want) {
		t.Errorf("Classic after Calm, dark, focused: the chosen row is %v, want Classic's %v", got, want)
	}
}

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A setter that has the window make the list, or the strip of tabs, anew leaves
// Focus, the focus and OnFocusOut to the one that shows.
func TestFocusOfWhatASetterHadMadeAnew(t *testing.T) {
	calmOff()
	for _, c := range []struct {
		name string
		make func() (w Control, focus, remake func())
	}{
		{"ListBox", func() (Control, func(), func()) {
			l := fruitBox()
			return l, func() { l.Focus() }, func() { l.SetImage(func(*litem) *ui.Bitmap { return nil }) }
		}},
		{"TabControl", func() (Control, func(), func()) {
			n := TabControl().AddPage("A", Label("a")).AddPage("B", Label("b"))
			return n, func() { n.Focus() }, func() { n.SetClosable(true) }
		}},
	} {
		for _, asked := range []string{"before", "after"} {
			t.Run(c.name+" focused "+asked, func(t *testing.T) {
				w, focus, remake := c.make()
				left := make(chan struct{}, 4)
				w.base().onFocusOut = func() { left <- struct{}{} }
				other := TextBox()
				tt := tester(t, VBox(0).Add(w, other))
				has := func() bool {
					for _, n := range nodesOf(tt) {
						if n.Focused && (n.Role == ui.RoleList || n.Role == ui.RoleListItem || n.Role == ui.RoleTab) {
							return true
						}
					}
					return false
				}
				if asked == "before" {
					focus()
					settle(tt)
				}
				remake()
				settle(tt)
				if asked == "after" {
					focus()
					settle(tt)
				}
				if !has() {
					t.Fatal("the control made anew has no focus")
				}
				select {
				case <-left:
					t.Error("OnFocusOut ran though the control kept the focus")
				default:
				}
				other.Focus()
				settle(tt)
				received(t, left)
			})
		}
	}
}

//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/platform"
)

// A menu item's handler opens a Confirm.
func TestMenuItemOpensAConfirm(t *testing.T) {
	answer := make(chan bool, 1)
	l := Label("Row").ContextMenu(MenuItem{Text: "Delete", OnClick: func() {
		answer <- Confirm(nil, Question, "Really delete?", "")
	}})
	tt := tester(t, l)
	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	press(t, waitFake(t, "Really delete?"), "Yes")
	if !received(t, answer) {
		t.Fatal("Confirm in a menu handler returned false")
	}
}

func TestSetMenuBarClicks(t *testing.T) {
	opened := make(chan struct{}, 1)
	w := NewForm("Menus", 300, 200).SetMenuBar(
		MenuItem{Text: "File", Children: []MenuItem{{Text: "Open", OnClick: func() { opened <- struct{}{} }}}},
	)
	w.Show()
	defer w.Close()
	fw := lastFake(t)
	var id int
	mygo.RunOnMain(func() {
		var find func(m *platform.Menu)
		find = func(m *platform.Menu) {
			if m == nil {
				return
			}
			for _, it := range m.Items {
				if it.Label == "Open" {
					id = it.ID
				}
				find(it.Submenu)
			}
		}
		find(fw.Menu())
		if id != 0 {
			fw.ClickMenuItem(id)
		}
	})
	if id == 0 {
		t.Fatal("no Open item in the window's menu bar")
	}
	received(t, opened)
}

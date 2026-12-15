//go:build widget_unported

package widget

import (
	"slices"
	"testing"
)

func TestListViewFocusInDetailsFocusesTheTable(t *testing.T) {
	if !focusPutsFocusInList(t, newView()) {
		t.Error("Focus did not put the focus in the table")
	}
}

func TestListViewFocusInIconViewsFocusesTheGrid(t *testing.T) {
	for _, m := range allModes[1:] {
		t.Run(m.name, func(t *testing.T) {
			if !focusPutsFocusInList(t, newView().SetView(m.mode)) {
				t.Error("Focus did not put the focus in the grid")
			}
		})
	}
}

func TestListViewFocusWithAnEmptyStateFocusesTheList(t *testing.T) {
	calmOff()
	for _, m := range allModes {
		t.Run(m.name, func(t *testing.T) {
			if !focusPutsFocusInList(t, emptyView().SetEmptyState(redState()).SetView(m.mode)) {
				t.Error("Focus did not put the focus in the list")
			}
		})
	}
}

func TestListViewFocusWithNoRowsFocusesTheList(t *testing.T) {
	for _, m := range allModes {
		t.Run(m.name, func(t *testing.T) {
			if !focusPutsFocusInList(t, emptyView().SetView(m.mode)) {
				t.Error("Focus did not put the focus in the list")
			}
		})
	}
}

func TestListViewSwitchedWhileFocusedKeepsTheFocus(t *testing.T) {
	lv := newView()
	tt := tester(t, lv)
	lv.Focus()
	tt.Frame()
	tt.Frame()
	lv.SetView(ViewLargeIcon)
	tt.Frame()
	tt.Frame()
	if !focusInList(tt) {
		t.Error("the focus left the list when the view switched")
	}
}

func TestListViewFocusAfterSwitchingBackFocusesTheTable(t *testing.T) {
	lv := newView().SetView(ViewList)
	tt := tester(t, lv)
	lv.SetView(ViewDetails)
	tt.Frame()
	lv.Focus()
	tt.Frame()
	tt.Frame()
	if !focusInList(tt) {
		t.Error("Focus did not put the focus in the table")
	}
}

func TestListViewFocusDoesNotTakeBackTheFocusFromALaterFocus(t *testing.T) {
	lv := newView()
	other := TextBox()
	tt := tester(t, VBox(0).Add(lv).Add(other))
	lv.Focus()
	tt.Frame()
	tt.Frame()
	other.Focus()
	tt.Frame()
	tt.Frame()
	if focusInList(tt) {
		t.Error("the list took the focus back from the text box")
	}
}

func focusPutsFocusInList(t *testing.T, lv *ListViewWidget[vitem, string]) bool {
	t.Helper()
	tt := tester(t, lv)
	if focusInList(tt) {
		t.Fatal("the list has the focus before Focus was asked for")
	}
	lv.Focus()
	tt.Frame()
	tt.Frame()
	return focusInList(tt)
}

// The rows of TestSharedKeyMovesFromAListIntoEveryInputKind that wait on DateTimePicker.
func TestSharedKeyMovesFromAListIntoEveryInputKindUnported(t *testing.T) {
	calmOff()
	withMac(t, false)
	kinds := map[string]func() Control{
		"DateTimePicker": func() Control { return DateTimePicker() },
		"DateOnly":       func() Control { return DateTimePicker().SetFormat(DateOnly) },
		"TimeOnly":       func() Control { return DateTimePicker().SetFormat(TimeOnly) },
	}
	for name, mk := range kinds {
		t.Run(name, func(t *testing.T) {
			tt := formOf(t, Fields().Row("&Files", newListBox()).Row("&Find", mk()))
			if got, want := focusAfterEachAltF(tt, 2), []string{"list", "other"}; !slices.Equal(got, want) {
				t.Errorf("Alt+F focused %v, want %v", got, want)
			}
		})
	}
}

// The rows of TestFocusOfAnInputKindTakesTheFocusFromAList that wait on DateTimePicker.
func TestFocusOfAnInputKindTakesTheFocusFromAListUnported(t *testing.T) {
	calmOff()
	withMac(t, false)
	kinds := map[string]func() Control{
		"DateTimePicker": func() Control { return DateTimePicker() },
	}
	for name, mk := range kinds {
		t.Run(name, func(t *testing.T) {
			lb, c := newListBox(), mk()
			tt := formOf(t, Fields().Row("&Files", lb).Row("&Find", c))
			lb.Focus()
			tt.Settle()
			if focusKind(tt) != "list" {
				t.Fatal("the list did not take the focus")
			}
			c.base().change(c.base().askFocus)
			tt.Settle()
			if got := focusKind(tt); got != "other" {
				t.Errorf("focus is %q after Focus, want it on the control's input", got)
			}
		})
	}
}

// The rows of TestSharedKeyMovesOutOfEveryInputKind that wait on DateTimePicker.
func TestSharedKeyMovesOutOfEveryInputKindUnported(t *testing.T) {
	skipWhereOptionTypes(t)
	calmOff()
	withMac(t, false)
	kinds := map[string]func() Control{
		"DateTimePicker": func() Control { return DateTimePicker() },
	}
	for name, mk := range kinds {
		t.Run(name, func(t *testing.T) {
			tt := formOf(t, Fields().Row("&Files", newListBox()).Row("&Find", mk()))
			if got, want := focusAfterEachAltF(tt, 3), []string{"list", "other", "list"}; !slices.Equal(got, want) {
				t.Errorf("Alt+F focused %v, want %v", got, want)
			}
		})
	}
}

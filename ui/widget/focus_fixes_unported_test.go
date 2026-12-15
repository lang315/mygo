//go:build widget_unported

package widget

import (
	"slices"
	"testing"
)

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

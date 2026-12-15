package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// A list keeping its rows makes none again as the items of their keys change,
// and names them as it is told.
func TestListKeepsItsRows(t *testing.T) {
	made := 0
	turns := NewSignal(0)
	names := []string{"a", "b", "c"}
	var l *ListElement[int, string]
	tt := NewTester(func() {
		l = List(func() []int { turns.Get(); return []int{0, 1, 2} }, func(i int) string { return names[i] }, func(int, ListRow) { made++; Text("row") }).
			KeepRows().RowLabel(func(i int) string { return names[i] })
	}, 200, 200)
	tt.Frame()
	names = []string{"c", "a", "b"}
	turns.Set(1)
	l.SetRowName("a", "A")
	tt.Frame()
	if made != 3 {
		t.Errorf("made %d rows, want the 3 kept", made)
	}
	if _, ok := tt.AccessByRole(RoleListItem, "A"); !ok {
		t.Errorf("no row is named A: %v", tt.AccessAll())
	}
}

// Cmd+Shift with the keys chooses rows beside those chosen, and gives up those
// it chose as it turns back.
func TestListExtendWithCmd(t *testing.T) {
	set, sel := NewSet[string](), NewSignal("")
	tt := NewTester(func() {
		List([]string{"a", "b", "c", "d", "e"}, func(s string) string { return s }, func(s string, _ ListRow) { Text(s) }).
			Select(sel).SelectMany(set).ExtendWithCmd()
	}, 200, 300)
	tt.Frame()
	tt.Click("e")
	tt.HoldModifiers(Cmd)
	tt.Click("a")
	tt.HoldModifiers(0)
	want := func(what string, keys ...string) {
		t.Helper()
		got := set.PeekKeys()
		slices.Sort(got)
		if !slices.Equal(got, keys) {
			t.Errorf("%s chose %v, want %v", what, got, keys)
		}
	}
	for range 3 {
		tt.Key(Cmd|Shift, KeyDown)
	}
	want("Cmd+Shift+Down three times", "a", "b", "c", "d", "e")
	tt.Key(Cmd|Shift, KeyUp)
	want("and back once", "a", "b", "c", "e")
}

// The place of a list is where one made in its stead shows.
func TestListPlace(t *testing.T) {
	items := make([]int, 100)
	for i := range items {
		items[i] = i
	}
	var l *ListElement[int, int]
	var at ListPlace
	list := func() {
		l = List(items, func(i int) int { return i }, func(int, ListRow) { Box().Style(style.Height(20)) })
		l.SetPlace(at)
	}
	tt := NewTester(list, 200, 200)
	tt.Frame()
	l.ScrollTo(50, style.Start)
	tt.Frame()
	first, _ := l.Visible()
	at = l.Place()
	tt = NewTester(list, 200, 200)
	tt.Frame()
	if got, _ := l.Visible(); got != first || first < 40 {
		t.Errorf("the new list shows from row %d, the old one from %d", got, first)
	}
}

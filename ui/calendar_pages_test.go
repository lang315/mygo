package ui

import (
	"testing"
	"time"
)

// With PagesShow the buttons show another month and choose nothing, while
// a click and the arrows still choose.
func TestCalendarPagesShow(t *testing.T) {
	date := NewSignal(time.Date(2026, 10, 29, 9, 41, 0, 0, time.UTC))
	var changed *int
	tt := NewTester(func() {
		changed = changes(date)
		Calendar(date).PagesShow()
	}, 400, 400)
	if err := tt.Click("Next month"); err != nil {
		t.Fatal(err)
	}
	if d := date.Peek(); *changed != 0 || d.Day() != 29 || d.Month() != time.October {
		t.Fatalf("paging to the next month chose %s (%d changes)", d.Format("2006-01-02"), *changed)
	}
	if !tt.HasText("November 2026") {
		t.Fatalf("Next month shows %q", shownTexts(tt))
	}
	if err := tt.Click("November 12, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, KeyRight)
	if want := time.Date(2026, 11, 13, 9, 41, 0, 0, time.UTC); !date.Peek().Equal(want) || *changed != 2 {
		t.Fatalf("a click on the 12th then Right: %v (%d changes)", date.Peek(), *changed)
	}
	if err := tt.Click("Previous month"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("October 2026") || *changed != 2 {
		t.Fatalf("Previous month shows %q (%d changes)", shownTexts(tt), *changed)
	}
}

// With PagesShow, after the buttons showed another month, the keys move in
// the month shown, from the chosen day's number there (the last day where the
// month is shorter), as the fork's MonthCalendar; Shift with Page Up or Page
// Down does nothing.
func TestCalendarPagesShowKeysInTheMonthShown(t *testing.T) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 9, 41, 0, 0, time.UTC) }
	for _, c := range []struct {
		name string
		from time.Time
		mods Modifiers
		key  Key
		want time.Time
	}{
		{"Right", day(10, 29), 0, KeyRight, day(11, 30)},
		{"Enter", day(10, 29), 0, KeyEnter, day(11, 29)},
		{"Home", day(10, 29), 0, KeyHome, day(11, 1)},
		{"PageDown", day(10, 29), 0, KeyPageDown, day(12, 29)},
		{"Right, shorter", day(1, 31), 0, KeyRight, day(3, 1)},
		{"Enter, shorter", day(1, 31), 0, KeyEnter, day(2, 28)},
		{"Shift+PageDown", day(10, 29), Shift, KeyPageDown, day(10, 29)},
	} {
		date := NewSignal(c.from)
		tt := NewTester(func() { Calendar(date).PagesShow() }, 400, 400)
		if err := tt.Click("Next month"); err != nil {
			t.Fatal(err)
		}
		shown := day(c.from.Month()+1, 1).Format("January 2006")
		if err := tt.Focus(shown); err != nil { // the grid, named by the month it shows
			t.Fatal(err)
		}
		tt.Key(c.mods, c.key)
		if got := date.Peek(); !got.Equal(c.want) {
			t.Errorf("%s: Next month, then the key: %v, want %v", c.name, got, c.want)
		}
	}
}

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

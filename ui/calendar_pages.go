package ui

import "time"

// PagesShow makes the calendar's buttons only show the month before or
// after, without choosing a day in it, as WinForms' MonthCalendar pages:
// the arrows, Page Up and Page Down still choose, unless Browse.
func (cal *CalendarElement) PagesShow() *CalendarElement {
	cal.cal.pages = true
	return cal
}

// page shows the month n months away, as a button of the calendar of v does:
// move goes there, or, with PagesShow, the cursor alone.
func (cal *calendar) page(v *calView, move func(day time.Time), n int) {
	if cal.pages {
		v.cursor.Set(v.monthsAway(n))
		return
	}
	move(v.monthsAway(n))
}

// choiceComes runs what BeforeInput set as the user chooses a day in a
// calendar, by the pointer too: the day keeps the time of day of the date
// of now, which a setter may have changed since the frame the user saw.
func (e *engine) choiceComes() {
	if e.beforeInput != nil {
		e.handle(e.beforeInput)
	}
}

// fromChosen returns the day the keys move from with PagesShow, the day
// chosen, and whether they do.
func (v *calView) fromChosen() (time.Time, bool) {
	if v.from == nil {
		return time.Time{}, false
	}
	return v.from()
}

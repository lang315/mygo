package widget

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// DateTimeFormat says what a DateTimePicker edits.
type DateTimeFormat uint8

const (
	// DateAndTime shows a date field and a time field side by side.
	DateAndTime DateTimeFormat = iota
	// DateOnly shows the date field alone.
	DateOnly
	// TimeOnly shows the time field alone.
	TimeOnly
)

// DateTimePickerWidget edits a time.Time: a date field that opens a
// calendar, a time field, or both. It is ui.DateInput and ui.TimeInput
// underneath, in the formats of the user's region.
type DateTimePickerWidget struct {
	common[DateTimePickerWidget]
	value    mirror[time.Time]
	format   DateTimeFormat
	onChange func()
}

// DateTimePicker makes a picker of the current time, for a date and a
// time.
func DateTimePicker() *DateTimePickerWidget {
	p := &DateTimePickerWidget{}
	p.value.set(time.Now())
	p.init(p)
	return p
}

// Value returns the time as the user left it. Choosing a day keeps the
// time of day and the location of the value, and changing the time keeps
// the day.
func (p *DateTimePickerWidget) Value() time.Time {
	mu.Lock()
	defer mu.Unlock()
	return p.value.value
}

// SetValue changes the time, without running OnChange.
func (p *DateTimePickerWidget) SetValue(t time.Time) *DateTimePickerWidget {
	p.change(func() { p.value.set(t) })
	return p
}

// SetFormat chooses what the picker shows: DateAndTime (the default),
// DateOnly or TimeOnly.
func (p *DateTimePickerWidget) SetFormat(f DateTimeFormat) *DateTimePickerWidget {
	p.change(func() { p.format = f })
	return p
}

// OnChange runs fn, on the event goroutine, after the user changed the
// time. A setter does not run it.
func (p *DateTimePickerWidget) OnChange(fn func()) *DateTimePickerWidget {
	p.change(func() { p.onChange = fn })
	return p
}

// remake makes the picker anew as SetFormat changes its fields.
func (p *DateTimePickerWidget) remake(c *ui.Context, place func()) {
	ui.DynamicOn(read(&p.core, func() DateTimeFormat { return p.format }), func(DateTimeFormat) { place() })
}

func (p *DateTimePickerWidget) build(c *ui.Context) ui.Element {
	v := p.value.signal(&p.core, "value")
	changed := edited(&p.core, &p.value, v, &p.onChange)
	mu.Lock()
	format := p.format
	mu.Unlock()
	row := ui.Row()
	row.Style(style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(2)) }))
	row.Children(func() {
		if format != TimeOnly {
			in := ui.DateInput(v).OnChange(changed)
			p.takesFocus(in)
			p.field(c, in)
		}
		if format != DateOnly {
			// Its value, the time, keeps the field in the tree of assistive
			// technology, as on the fork: a group without one is left out.
			p.field(c, ui.TimeInput(v).OnChange(changed).Value(func() string { return timeText(c, v.Get()) }))
		}
	})
	return row
}

// timeText is t's time of day as ui's TimeInput shows it, in the user's
// regional formats: 2:30 PM in the United States.
func timeText(c *ui.Context, t time.Time) string {
	lang := c.Locale()
	if lang == "" {
		lang = "en"
	}
	r := c.Region().Get()
	if r.HourCycle != 12 && r.HourCycle != 24 {
		r = i18n.RegionFor(lang)
		r.Locale = ""
	}
	return i18n.FormatDate(r.FormatLocale(lang), t, i18n.DateOptions{Skeleton: "jmm", HourCycle: r.HourCycle})
}

// field gives e, a field of the picker, a TextBox's border and background,
// the skin's Field look (skinField) and its ControlHeight. The app's height
// wins over that height: the fields fill the picker instead. Without a skin
// they take a TextBox's padding over and under the text, so that the date
// field is as high as the time field and a TextBox, as the fork's.
func (p *DateTimePickerWidget) field(c *ui.Context, e ui.Element) {
	fieldLook(c, e, true)
	follow := windowOf(c).skin
	own := read(&p.core, func() bool { return p.style.set&pHeight != 0 })
	e.Style(style.Dynamic(func() style.Attr {
		follow.Get()
		if tk, _ := skinOf(c); tk == nil {
			return style.PaddingY(6) // ui's TextInput's
		}
		if own() {
			return style.Of(style.MinHeight(0), style.Height(style.Percent(100)))
		}
		return partHeight(c)
	}))
	p.skinField(c, e)
}

// skinField gives e, a box of the control typed into or showing its value,
// the skin's Field look, which styles that box while Apply styles the
// control around it.
func (b *core) skinField(c *ui.Context, e ui.Element) {
	follow := windowOf(c).skin
	disabled := read(b, func() bool { return b.disabled })
	e.Style(style.Dynamic(func() style.Attr {
		follow.Get()
		look := lookOf(skinhook.KindField)
		if look == nil {
			return style.Attr{}
		}
		t, hc := c.Theme(), c.Preferences().HighContrast
		focused := look.v[vFocused] != nil && e.Focused()
		return stateAttrs(t, hc, look, nil, ownEdges{e.BorderWidths(), e.Radii()}, looked{focused: focused, disabled: disabled()})
	}))
}

// MonthCalendarWidget shows a month and chooses a day of a time.Time. It
// is ui.Calendar underneath.
type MonthCalendarWidget struct {
	common[MonthCalendarWidget]
	value    mirror[time.Time]
	onChange func()
}

// MonthCalendar makes a calendar of the current day.
func MonthCalendar() *MonthCalendarWidget {
	m := &MonthCalendarWidget{}
	m.value.set(time.Now())
	m.init(m)
	return m
}

// Value returns the chosen day, with the time of day and the location of
// the value kept.
func (m *MonthCalendarWidget) Value() time.Time {
	mu.Lock()
	defer mu.Unlock()
	return m.value.value
}

// SetValue chooses a day, without running OnChange, and shows its month.
func (m *MonthCalendarWidget) SetValue(t time.Time) *MonthCalendarWidget {
	m.change(func() { m.value.set(t) })
	return m
}

// OnChange runs fn, on the event goroutine, after the user chose a day.
// Paging to another month is not a choice. A setter does not run it.
func (m *MonthCalendarWidget) OnChange(fn func()) *MonthCalendarWidget {
	m.change(func() { m.onChange = fn })
	return m
}

func (m *MonthCalendarWidget) build(c *ui.Context) ui.Element {
	v := m.value.signal(&m.core, "value")
	// As wide as its days in a stretching container, as the fork's.
	return ui.Calendar(v).PagesShow().Style(style.Width(style.Fit)).OnChange(edited(&m.core, &m.value, v, &m.onChange))
}

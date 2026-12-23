package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnFilter keeps the rows of a DataGridView whose cell in one column
// passes it (SetColumnFilter). The zero value filters nothing.
type ColumnFilter struct {
	// Contains keeps the rows whose cell text holds it, whatever its case,
	// or, for a column with its own Filter, the rows Filter keeps for it, as
	// the bottom panel's search does. "" keeps every row.
	Contains string
	// Values, when not nil, keeps only the rows whose cell Text is one of
	// them; an empty, non-nil Values keeps none.
	Values []string
	// From and To keep the rows whose value in a column with a RangeFilter
	// is From or more, and To or less, as its compare reads them; "" leaves
	// that end open.
	From, To string
}

// isZero reports whether f filters nothing.
func (f ColumnFilter) isZero() bool {
	return f.Contains == "" && f.Values == nil && f.From == "" && f.To == ""
}

// clone returns a copy of f whose Values the caller's slice does not share,
// nil staying nil and empty staying empty.
func (f ColumnFilter) clone() ColumnFilter {
	if f.Values != nil {
		f.Values = append(make([]string, 0, len(f.Values)), f.Values...)
	}
	return f
}

// sameFilter reports whether a and b filter the same rows.
func sameFilter(a, b ColumnFilter) bool {
	return a.Contains == b.Contains && a.From == b.From && a.To == b.To && (a.Values == nil) == (b.Values == nil) && slices.Equal(a.Values, b.Values)
}

// filterListCap is how many distinct values a filter drop-down lists.
const filterListCap = 1000

// gridFilters is a DataGridView's column filters and the state of the
// controls that edit them. The grid makes it at the first filter call, so
// that a grid without filters has none. Not generic, so that it links once.
type gridFilters struct {
	// cols are the filters by index in the grid's columns, zero for none;
	// off is set while the filter panel's check box turns them off. Under mu.
	cols     []ColumnFilter
	off      bool
	onChange func() // OnFilterChange's

	dropDowns, autoRow bool

	// sets counts, by column, how often a setter, or the drop-down, gave the
	// auto filter row's field its text: the user's typing is the field's own
	// until then. Under mu.
	sets []int

	// The values the last drop-down opened lists, which of them are checked,
	// and whether they were cut at filterListCap. Under mu.
	vals   []string
	checks []bool
	capped bool
}

// fl returns the grid's filters, nil before the first filter call. The grid
// holds them as an any, so that a grid without filters does not link their
// type. Under mu.
func (t *DataGridViewWidget[T, K]) fl() *gridFilters {
	fl, _ := t.flAny.(*gridFilters)
	return fl
}

// filters returns the grid's filters, made at the first call. Under mu.
func (t *DataGridViewWidget[T, K]) filters() *gridFilters {
	if t.fl() == nil {
		fl := &gridFilters{cols: make([]ColumnFilter, len(t.cols)), sets: make([]int, len(t.cols))}
		t.flAny = fl
		t.withFilters = t.withColumns // the search's path reaches the columns' filters only from here
	}
	return t.fl()
}

// SetColumnFilter filters the rows by the column titled title, which needs
// not be Filterable: a row shows when it passes every column's filter and
// the bottom panel's search. ColumnFilter{} takes the column's filter away;
// a title no column has is ignored. It turns the filters on again if the
// filter panel's check box turned them off. Setting a filter does not run
// OnFilterChange.
func (t *DataGridViewWidget[T, K]) SetColumnFilter(title string, f ColumnFilter) *DataGridViewWidget[T, K] {
	t.change(func() {
		if i := slices.IndexFunc(t.cols, func(cl Column[T]) bool { return cl.Title == title }); i >= 0 {
			t.setFilter(i, f.clone(), true)
		}
	})
	return t
}

// ColumnFilter returns a copy of the filter of the column titled title; the
// zero value for a column without one, or a title no column has.
func (t *DataGridViewWidget[T, K]) ColumnFilter(title string) ColumnFilter {
	mu.Lock()
	defer mu.Unlock()
	i := slices.IndexFunc(t.cols, func(cl Column[T]) bool { return cl.Title == title })
	if i < 0 || t.fl() == nil {
		return ColumnFilter{}
	}
	return t.fl().cols[i].clone()
}

// ClearFilters takes away every column's filter. The bottom panel's search
// stays.
func (t *DataGridViewWidget[T, K]) ClearFilters() *DataGridViewWidget[T, K] {
	t.change(func() { t.clearFilters() })
	return t
}

// OnFilterChange runs fn on the event goroutine after the user changed a
// filter: in a drop-down, the auto filter row or the filter panel. A
// program's SetColumnFilter and ClearFilters do not run it.
func (t *DataGridViewWidget[T, K]) OnFilterChange(fn func()) *DataGridViewWidget[T, K] {
	t.change(func() { t.filters().onChange = fn })
	return t
}

// SetFilterDropDowns gives the header of each Filterable column a funnel,
// filled while the column has a filter. A click on it opens a drop-down: a
// Contains field, the column's distinct Texts as a check list, sorted, and
// "Select all", which checks them all, and "Clear", which takes the
// column's filter away. Each change applies at once. The list holds the
// values of the rows the grid has (those loaded so far, from a RowSource
// still loading), at most 1000 of them, and says so when there are more.
func (t *DataGridViewWidget[T, K]) SetFilterDropDowns(on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.filters().dropDowns = on
		t.hookFilterHeader() // closes an open drop-down
	})
	return t
}

// SetAutoFilterRow puts a row of text fields under the header's titles, one
// for each Filterable column, each bound to its column's Contains: typing
// filters at once. The fields scroll sideways with their columns, and a
// Frozen column's stays pinned with it.
func (t *DataGridViewWidget[T, K]) SetAutoFilterRow(on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.filters().autoRow = on
		t.tallHead = on
		t.hookFilterHeader()
	})
	return t
}

// SetFilterPanel shows a strip under the table while a column has a filter:
// the filters as text (Name contains "an" and Kind is Doc, Sheet), a check
// box that turns them all off and on again, keeping them, and "Clear", as
// ClearFilters.
func (t *DataGridViewWidget[T, K]) SetFilterPanel(on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		fl := t.filters()
		t.filterStrip = nil
		if on {
			t.filterStrip = func() { t.filterPanel(fl) }
		}
		t.remade()
	})
	return t
}

// hookFilterHeader gives headerCell the filters' part of the header while a
// drop-down or the auto filter row is on. Under mu.
func (t *DataGridViewWidget[T, K]) hookFilterHeader() {
	t.filterHead = nil
	if fl := t.fl(); fl != nil && (fl.dropDowns || fl.autoRow) {
		t.filterHead = func(f *gridFrame[T, K], cell ui.Element, ci int) { f.filterHeader(fl, cell, ci) }
	}
	t.remade()
}

// setFilter sets the filter of column i, turns the filters on and filters
// the rows again; sync gives the auto filter row's field f's Contains. Under
// mu.
func (t *DataGridViewWidget[T, K]) setFilter(i int, f ColumnFilter, sync bool) {
	fl := t.filters()
	fl.cols[i] = f
	if sync {
		fl.sets[i]++
	}
	fl.off = false
	t.refilter()
}

// clearFilters takes every column's filter away, and reports whether one
// was set. Under mu.
func (t *DataGridViewWidget[T, K]) clearFilters() bool {
	fl := t.fl()
	if fl == nil {
		return false
	}
	had := false
	for i := range fl.cols {
		had = had || !fl.cols[i].isZero()
		fl.cols[i] = ColumnFilter{}
		fl.sets[i]++
	}
	t.refilter()
	return had
}

// withColumns returns search, nil for none, with the columns' filters:
// search alone when no column has one, or while the filter panel turned
// them off. It is withFilters once the grid has filters. Under mu.
func (t *DataGridViewWidget[T, K]) withColumns(search func(*T) bool) func(*T) bool {
	if t.fl().off {
		return search
	}
	var keeps []func(*T) bool
	for i, f := range t.fl().cols {
		if k := t.keepFilter(i, f); k != nil {
			keeps = append(keeps, k)
		}
		if t.ranges != nil && t.ranges[i] != nil {
			if k := t.ranges[i].keep(f); k != nil {
				keeps = append(keeps, k)
			}
		}
	}
	if len(keeps) == 0 {
		return search
	}
	if search != nil {
		keeps = append(keeps, search)
	}
	return func(r *T) bool {
		for _, k := range keeps {
			if !k(r) {
				return false
			}
		}
		return true
	}
}

// keepFilter returns the filter of f on column i, nil when it keeps every
// row. Under mu.
func (t *DataGridViewWidget[T, K]) keepFilter(i int, f ColumnFilter) func(*T) bool {
	contains := t.keepColumn(i, f.Contains)
	if f.Values == nil {
		return contains
	}
	in := make(map[string]struct{}, len(f.Values))
	for _, v := range f.Values {
		in[v] = struct{}{}
	}
	text := t.cols[i].Text
	return func(r *T) bool {
		if _, ok := in[text(r)]; !ok {
			return false
		}
		return contains == nil || contains(r)
	}
}

// filtering reports whether column i has a filter: From and To are one only
// with a RangeFilter. Under mu.
func (t *DataGridViewWidget[T, K]) filtering(i int) bool {
	f := t.fl().cols[i]
	if t.ranges == nil || t.ranges[i] == nil {
		f.From, f.To = "", ""
	}
	return !f.isZero()
}

// filterHeader adds the filters' part to the header cell of column ci: a
// Filterable column's funnel and its drop-down, and the auto filter row's field
// under the title.
func (f *gridFrame[T, K]) filterHeader(fl *gridFilters, cell ui.Element, ci int) {
	t := f.t
	mu.Lock()
	dropDowns, autoRow := fl.dropDowns, fl.autoRow
	mu.Unlock()
	if autoRow {
		// The title keeps the top of the cell, the field the room below.
		sp := f.c.Theme().Space(2.5)
		cell.Style(style.Padding(0, sp, f.lineHeight(), sp))
	}
	if ci < 0 || !t.cols[ci].Filterable {
		return
	}
	if dropDowns {
		f.funnel(fl, ci)
	}
	if !autoRow {
		return
	}
	given := func() string { return t.filterOf(ci).Contains }
	text := ui.NewSignal(given())
	ui.Watch(read(&t.core, func() int { return fl.sets[ci] }), func(_, _ int) { text.Set(given()) })
	ui.TextInput(text).OnChange(func() {
		s := text.Peek()
		Post(func() { t.userContains(ci, s, false) })
	}).Label("Filter "+t.cols[ci].Title).Style(style.Position(style.Absolute), style.Bottom(2), style.InsetStart(2), style.InsetEnd(2),
		style.Height(f.lineHeight()-4), style.MinHeight(0), style.MinWidth(0), style.PaddingTop(0), style.PaddingBottom(0))
}

// funnelSVG are the funnel, empty and filled, parsed at their first use by
// funnelIcons: a var with no initializer, so that the package's init does
// nothing for them. Under mu.
var funnelSVG [2]*ui.SVG

// funnelIcons returns funnelSVG, parsing them at the first call.
func funnelIcons() [2]*ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	if funnelSVG[0] == nil {
		const d = `d="M10 20a1 1 0 0 0 .553.895l2 1A1 1 0 0 0 14 21v-7a2 2 0 0 1 .517-1.341L21.74 4.67A1 1 0 0 0 21 3H3a1 1 0 0 0-.742 1.67l7.225 7.989A2 2 0 0 1 10 14z"`
		funnelSVG = [2]*ui.SVG{lucide(`<path ` + d + `/>`), lucide(`<path fill="currentColor" ` + d + `/>`)}
	}
	return funnelSVG
}

// funnel makes the funnel of column ci, which opens its drop-down.
func (f *gridFrame[T, K]) funnel(fl *gridFilters, ci int) {
	t, th := f.t, f.c.Theme()
	open := ui.NewSignal(false)
	filtered := read(&t.core, func() bool { return t.filtering(ci) })
	b := ui.ButtonBase().Label("Filter "+t.cols[ci].Title).Checked(filtered).
		Style(style.Padding(th.Space(0.5)), style.Radius(th.Radius), style.Hover(style.Background(th.Text.Alpha(0.12)))).
		OnClick(func() {
			if open.Peek() {
				open.Set(false)
				return
			}
			locked(func() { t.listValues(fl, ci) })
			open.Set(true)
		}).
		Children(func() {
			ui.DynamicOn(filtered, func(on bool) {
				icon := funnelIcons()[0]
				if on {
					icon = funnelIcons()[1]
				}
				ui.Icon(icon).Style(style.Dynamic(func() style.Attr { return style.FontSize(12 * f.c.Preferences().TextScale) }))
			})
		})
	ui.Popover(b, open, func(ui.Element) { f.dropDown(fl, ci) })
}

// listValues gives the drop-down of column ci the distinct Texts of the rows the
// grid has, sorted, at most filterListCap. Under mu.
func (t *DataGridViewWidget[T, K]) listValues(fl *gridFilters, ci int) {
	text := t.cols[ci].Text
	seen := make(map[string]struct{})
	var vals []string
	for i := range t.src.rows {
		s := text(&t.src.rows[i])
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			vals = append(vals, s)
		}
	}
	slices.Sort(vals)
	fl.capped = len(vals) > filterListCap
	if fl.capped {
		vals = vals[:filterListCap]
	}
	f := fl.cols[ci]
	fl.checks = make([]bool, len(vals))
	for i, v := range vals {
		fl.checks[i] = f.Values == nil || slices.Contains(f.Values, v)
	}
	fl.vals = vals
}

// dropDown makes the drop-down of column ci. A change applies on the event
// goroutine, as the user's.
func (f *gridFrame[T, K]) dropDown(fl *gridFilters, ci int) {
	t, th := f.t, f.c.Theme()
	mu.Lock()
	vals, capped, cur := fl.vals, fl.capped, fl.cols[ci]
	var rg *gridRange[T]
	if t.ranges != nil {
		rg = t.ranges[ci]
	}
	mu.Unlock()
	all := ui.NewSignal(0) // moves as the buttons check every value
	checkAll := func() {
		mu.Lock()
		for i := range fl.checks {
			fl.checks[i] = true
		}
		mu.Unlock()
		bump(all)
	}
	ui.Column().Style(style.Gap(th.Space(1.5)), style.Padding(th.Space(2))).Children(func() {
		var clearText func()
		if rg != nil {
			clearText = rg.fields(cur)
		} else {
			contains := ui.NewSignal(cur.Contains)
			ui.TextInput(contains).Placeholder("Contains").OnChange(func() {
				s := contains.Peek()
				Post(func() { t.userContains(ci, s, true) })
			}).Label("Contains").Style(style.Width(220))
			clearText = func() { contains.Set("") }
		}
		ui.Row().Style(style.Gap(th.Space(1.5))).Children(func() {
			ui.Button("Select all").OnClick(func() {
				checkAll()
				Post(func() { t.userValues(ci, nil) })
			})
			ui.Button("Clear").OnClick(func() {
				checkAll()
				clearText()
				Post(func() { t.userFilter(ci, ColumnFilter{}, true) })
			})
		})
		// The list makes the rows in view alone, whatever the number of values.
		at := make([]int, len(vals))
		for i := range at {
			at[i] = i
		}
		row := th.Space(8)
		ui.List(at, func(i int) int { return i }, func(i int, _ ui.ListRow) {
			on := ui.NewSignal(false)
			ui.Effect(func() {
				all.Get()
				mu.Lock()
				v := fl.checks[i]
				mu.Unlock()
				on.Set(v)
			})
			checkSized(ui.Current(), ui.Checkbox(on, vals[i]), on.Get).OnChange(func() {
				mu.Lock()
				fl.checks[i] = on.Peek()
				checked := fl.checkedValues()
				mu.Unlock()
				Post(func() { t.userValues(ci, checked) })
			})
		}).RowHeight(row).Style(style.Width(220), style.Height(min(float32(len(vals))*row, 240)))
		if capped {
			ui.Text("Only the first 1000 values are listed").Style(style.TextColor(style.Palette.TextMuted))
		}
	})
}

// checkedValues returns the values checked in the drop-down: nil when all
// are, so that rows loaded later show. Under mu.
func (fl *gridFilters) checkedValues() []string {
	if !slices.Contains(fl.checks, false) {
		return nil
	}
	vals := []string{}
	for i, on := range fl.checks {
		if on {
			vals = append(vals, fl.vals[i])
		}
	}
	return vals
}

// userContains and userValues set a part of the filter of column ci as the user
// changed it. On the event goroutine.
func (t *DataGridViewWidget[T, K]) userContains(ci int, s string, sync bool) {
	f := t.filterOf(ci)
	f.Contains = s
	t.userFilter(ci, f, sync)
}

func (t *DataGridViewWidget[T, K]) userValues(ci int, vals []string) {
	f := t.filterOf(ci)
	f.Values = vals
	t.userFilter(ci, f, true)
}

// filterOf returns the filter of column ci.
func (t *DataGridViewWidget[T, K]) filterOf(ci int) ColumnFilter {
	mu.Lock()
	defer mu.Unlock()
	return t.fl().cols[ci].clone()
}

// userFilter sets the filter of column ci as the user changed it, and runs
// OnFilterChange if that changed it; sync gives the auto filter row's field
// its Contains (the field's own edits have it). On the event goroutine.
func (t *DataGridViewWidget[T, K]) userFilter(ci int, f ColumnFilter, sync bool) {
	var fire func()
	t.change(func() {
		fl := t.filters()
		if sameFilter(fl.cols[ci], f) && !fl.off {
			return
		}
		t.setFilter(ci, f, sync)
		fire = fl.onChange
	})
	if fire != nil {
		fire()
	}
}

// userFilters turns the filters on or off, or clears them (clear), as the
// filter panel's user did, and runs OnFilterChange if that changed what is
// filtered. On the event goroutine.
func (t *DataGridViewWidget[T, K]) userFilters(on, clear bool) {
	var fire func()
	t.change(func() {
		fl := t.filters()
		switch {
		case clear:
			if !t.clearFilters() {
				return
			}
		case fl.off != on:
			return
		default:
			fl.off = !on
			t.refilter()
		}
		fire = fl.onChange
	})
	if fire != nil {
		fire()
	}
}

// filterPanel makes the strip of the filters under the table, there while a
// column has one.
func (t *DataGridViewWidget[T, K]) filterPanel(fl *gridFilters) {
	th := ui.Current().Theme()
	filtered := read(&t.core, func() bool {
		for i := range fl.cols {
			if t.filtering(i) {
				return true
			}
		}
		return false
	})
	text := read(&t.core, t.filterText)
	applied := ui.NewMemo(read(&t.core, func() bool { return !fl.off }))
	ui.Show(filtered, func() {
		ui.Row().Style(style.Gap(th.Space(3)), style.Align(style.Center), style.Shrink(0)).Children(func() {
			on := ui.NewSignal(true)
			ui.Effect(func() { on.Set(applied.Get()) })
			checkSized(ui.Current(), ui.Checkbox(on, ""), on.Get).OnChange(func() {
				v := on.Peek()
				Post(func() { t.userFilters(v, false) })
			}).Label(text).Children(func() { ui.Text(text) })
			ui.Row().Style(style.Grow(1))
			ui.Button("Clear").Label("Clear filters").OnClick(func() { Post(func() { t.userFilters(true, true) }) })
		})
	})
}

// filterText is the filters as text, in the columns' order: Name contains
// "an" and Kind is Doc, Sheet. Under mu.
func (t *DataGridViewWidget[T, K]) filterText() string {
	var parts []string
	for i, f := range t.fl().cols {
		title := t.cols[i].Title
		if f.Contains != "" {
			parts = append(parts, title+` contains "`+f.Contains+`"`)
		}
		if f.Values != nil {
			vals := "(none)"
			if len(f.Values) > 0 {
				vals = strings.Join(f.Values, ", ")
			}
			parts = append(parts, title+" is "+vals)
		}
		if t.ranges != nil && t.ranges[i] != nil {
			if s := t.ranges[i].text(title, f); s != "" {
				parts = append(parts, s)
			}
		}
	}
	return strings.Join(parts, " and ")
}

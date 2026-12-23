package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// gridRange is the range filter of one column (RangeFilter). The grid holds
// it by functions, so that only a grid that calls RangeFilter links them.
type gridRange[T any] struct {
	// keep returns the rows f's From and To keep, nil for all of them.
	keep func(f ColumnFilter) func(*T) bool
	// ask reports which of f's From and To are no value: those none of the
	// rows the grid has can compare with. bad is what keep last got. Under mu.
	ask func(f ColumnFilter) [2]bool
	bad [2]bool
	// text is f's From and To for the filter panel, "" for none.
	text func(title string, f ColumnFilter) string
	// fields makes the drop-down's From and To fields, holding f's, and
	// returns what empties them.
	fields func(f ColumnFilter) (clear func())
}

// RangeFilter filters the column titled title, which needs not be
// Filterable, by the From and To of its ColumnFilter. compare reads a bound
// as the user typed it and says how the row's value compares with it:
// negative, 0 or positive, as cmp.Compare(value, bound). ok is false for what
// it cannot compare: a bound no row can compare with filters nothing and shows
// its field as an error, and, with a good bound set, rows with no value are
// left out. "" leaves that end open. compare runs under the package's lock, for
// every row filtered.
func (t *DataGridViewWidget[T, K]) RangeFilter(title string, compare func(row *T, bound string) (c int, ok bool)) *DataGridViewWidget[T, K] {
	t.change(func() {
		i := slices.IndexFunc(t.cols, func(cl Column[T]) bool { return cl.Title == title })
		if i < 0 {
			return
		}
		t.filters()
		if t.ranges == nil {
			t.ranges = make([]*gridRange[T], len(t.cols))
		}
		r := &gridRange[T]{text: func(title string, f ColumnFilter) string {
			switch {
			case f.From != "" && f.To != "":
				return title + " from " + f.From + " to " + f.To
			case f.From != "":
				return title + " from " + f.From
			case f.To != "":
				return title + " to " + f.To
			}
			return ""
		}}
		noValue := func(bound string) bool {
			rows := t.src.rows
			for i := range rows {
				if _, ok := compare(&rows[i], bound); ok {
					return false
				}
			}
			return len(rows) > 0
		}
		r.ask = func(f ColumnFilter) [2]bool {
			return [2]bool{f.From != "" && noValue(f.From), f.To != "" && noValue(f.To)}
		}
		r.keep = func(f ColumnFilter) func(*T) bool {
			r.bad = r.ask(f)
			from, to := f.From, f.To
			if r.bad[0] {
				from = ""
			}
			if r.bad[1] {
				to = ""
			}
			if from == "" && to == "" {
				return nil
			}
			return func(row *T) bool {
				if from != "" {
					if c, ok := compare(row, from); !ok || c < 0 {
						return false
					}
				}
				if to != "" {
					if c, ok := compare(row, to); !ok || c > 0 {
						return false
					}
				}
				return true
			}
		}
		r.fields = func(f ColumnFilter) func() {
			from, to := ui.NewSignal(f.From), ui.NewSignal(f.To)
			field := func(end int, label string, v *ui.Signal[string]) {
				ui.TextInput(v).Placeholder(label).OnChange(func() {
					s := v.Peek()
					Post(func() { t.userBound(i, end, s) })
				}).Label(label).Style(style.Width(220)).Error(read(&t.core, func() string {
					if r.bad[end] {
						return "Not a value"
					}
					return ""
				}))
			}
			field(0, "From", from)
			field(1, "To", to)
			return func() {
				from.Set("")
				to.Set("")
			}
		}
		t.ranges[i] = r
		t.rangeCheck = t.checkRanges()
		t.refilter()
	})
	return t
}

// checkRanges returns the grid's rangeCheck, which filters again when rows
// that came or went changed which bounds are values.
func (t *DataGridViewWidget[T, K]) checkRanges() func() {
	var seq uint64
	rows := -1
	return func() {
		// Appended rows move no seq.
		if seq == t.src.seq && rows == len(t.src.rows) {
			return
		}
		seq, rows = t.src.seq, len(t.src.rows)
		for i, r := range t.ranges {
			if r != nil && r.ask(t.fl().cols[i]) != r.bad {
				t.refilter()
				t.core.changed()
				return
			}
		}
	}
}

// userBound sets From (end 0) or To of column ci as the user changed it. On
// the event goroutine.
func (t *DataGridViewWidget[T, K]) userBound(ci, end int, s string) {
	f := t.filterOf(ci)
	if end == 0 {
		f.From = s
	} else {
		f.To = s
	}
	t.userFilter(ci, f, true)
}

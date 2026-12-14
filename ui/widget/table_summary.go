package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// enableSummaries gives the grid its row of summaries: a column has a
// Summary. Every grid of an app links this, as Summary is a field, once for
// each shape of its rows: so it is only the adapter that runs a column's
// Summary over the rows shown; the row's state and work are gridFooter's.
// Before the table is shared.
func (t *DataGridViewWidget[T, K]) enableSummaries() {
	s := &gridFooter{cols: len(t.cols)}
	s.summary = func(i int) string {
		fn := t.cols[i].Summary
		if fn == nil {
			return ""
		}
		return fn(func(yield func(*T) bool) { // the rows shown, in their order
			for p := range t.view.Len() {
				if !yield(&t.src.rows[t.view.Row(p)]) {
					return
				}
			}
		})
	}
	t.footer, t.summarize = s, s.update
}

// gridFooter is the state of a DataGridView's row of summaries, whose cells ui
// places under the columns (TableElement.Totals).
type gridFooter struct {
	// summary runs the Summary of the grid's column i, "" for none, of cols.
	summary func(i int) string
	cols    int
	// texts are the columns' Summary texts, as of the view's version atVer and
	// the source's change atSeq; gen counts their changes.
	texts        []string
	gen          uint64
	atVer, atSeq uint64
	builds       int // test hook: how many times the row was made
}

// update is the grid's summarize: it works the texts out again when the rows
// shown changed, and returns their gen. A Summary's panic is reported as a
// handler's, on the event goroutine, and leaves its text empty. Under mu.
func (s *gridFooter) update(ver, seq uint64) uint64 {
	if s.gen > 0 && ver == s.atVer && seq == s.atSeq {
		return s.gen
	}
	s.atVer, s.atSeq = ver, seq
	s.gen++
	s.texts = make([]string, s.cols)
	for i := range s.texts {
		if v, stack, panicked := runColumnFn(func() { s.texts[i] = s.summary(i) }); panicked {
			Post(func() { report(v, stack) })
		}
	}
	return s.gen
}

// footer makes the row of summaries under the table: the header's height and its
// look, a cell under each of the header's, the index column's empty. The check
// boxes' column has none.
func (f *gridFrame[T, K]) footer(s *gridFooter) {
	s.builds++
	row := f.tb.Totals(func(cell ui.Element, col int) {
		ci, ok := f.columnOf(col)
		if !ok {
			cell.Role(ui.RoleNone)
			return
		}
		f.headerCell(cell)
		if ci < 0 {
			return
		}
		ui.Text(func() string {
			f.sums.Get()
			mu.Lock()
			defer mu.Unlock()
			return s.texts[ci]
		}).Style(style.SingleLine(true), style.FontWeight(style.Semibold))
	})
	row.Style(style.Height(f.headerHeight() + 2)) // its border takes 1 DIP above and below
	f.t.frameList(f.c, row)
}

// columnOf returns the index in the grid's columns of ui's column col, -1 for
// the index column, and false for the check boxes' column.
func (f *gridFrame[T, K]) columnOf(col int) (ci int, ok bool) {
	if f.checks {
		if col--; col < 0 {
			return 0, false
		}
	}
	if f.numbered {
		if col--; col < 0 {
			return -1, true
		}
	}
	return f.vis[col], true
}

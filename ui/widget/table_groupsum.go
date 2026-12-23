package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// enableGroupSummaries gives the groups' header lines their totals: a
// column has a GroupSummary. As enableSummaries, it is only the adapter that
// runs a column's GroupSummary over a group's rows; the state and the work
// are gridGroupSums'. Before the table is shared.
func (t *DataGridViewWidget[T, K]) enableGroupSummaries() {
	g := &gridGroupSums{cols: len(t.cols)}
	g.summary = func(start, n, i int) string {
		s := t.cols[i].GroupSummary
		if s == nil {
			return ""
		}
		return s(func(yield func(*T) bool) { // the group's rows shown, in their order
			for p := start; p < start+n; p++ {
				if !yield(&t.src.rows[t.view.Row(p)]) {
					return
				}
			}
		})
	}
	t.groupSums = g
}

// gridGroupSums is the state of the totals in a DataGridView's group header
// lines, whose cells ui places under the columns (TableElement.SectionCells).
type gridGroupSums struct {
	// summary runs the GroupSummary of the grid's column i, of cols, over the n
	// rows shown from position start, "" for none.
	summary func(start, n, i int) string
	cols    int
	// texts are the totals by the group's title, then by column, as of the
	// view's version atVer and the source's change atSeq; gen counts their
	// changes.
	texts        map[string][]string
	gen          uint64
	atVer, atSeq uint64
	cells        int // test hook: how many totals' texts were made
}

// update works the totals out again when the rows shown changed, for the
// groups gs of the view, and returns their gen; without groups none runs. A
// GroupSummary's panic is reported as a handler's, on the event goroutine, and
// leaves its text empty. Under mu.
func (g *gridGroupSums) update(gs ui.TableGroups, ver, seq uint64) uint64 {
	if g.gen > 0 && ver == g.atVer && seq == g.atSeq {
		return g.gen
	}
	g.atVer, g.atSeq = ver, seq
	g.gen++
	g.texts = make(map[string][]string, len(gs))
	for _, gr := range gs {
		texts := make([]string, g.cols)
		for i := range texts {
			if v, stack, panicked := runColumnFn(func() { texts[i] = g.summary(gr.Start, gr.Len, i) }); panicked {
				Post(func() { report(v, stack) })
			}
		}
		g.texts[gr.Title] = texts
	}
	return g.gen
}

// groupTotals puts each group's totals on its header line, under their
// columns.
func (f *gridFrame[T, K]) groupTotals(g *gridGroupSums) {
	f.tb.SectionCells(func(item, col int) {
		ci, _ := f.columnOf(col)
		if ci < 0 || f.t.cols[ci].GroupSummary == nil {
			return
		}
		title := f.groups[-1-item].Title // the line's as long as it is
		total := func() string {
			f.sums.Get()
			mu.Lock()
			defer mu.Unlock()
			if texts := g.texts[title]; texts != nil {
				return texts[ci]
			}
			return ""
		}
		// An empty total makes nothing.
		ui.Show(func() bool { return total() != "" }, func() {
			g.cells++
			text := ui.Text(total).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			if fold := f.t.fold; fold != nil && fold.on { // over the header, it folds as it does
				text.OnClick(func() { f.t.toggleGroup(title) })
			}
		})
	})
}

package ui

import "github.com/egoist/mygo/internal/reactive"

// recordKeys is what a choice that moves as RecordKeys says keeps besides.
type recordKeys[K comparable] struct {
	// past says the row the keys moved from went with every row after it: they
	// move from no row, and go to the last, above and below there alike.
	past bool
	// end is the key of the row the last extension reached, rev the set's
	// revision then, and except the rows it reached that were chosen already,
	// which going back leaves chosen.
	end    K
	rev    uint64
	except map[K]struct{}
}

// RecordKeys has the keys and Shift choose rows as a grid of records does,
// where a Table of SelectMany, given first, differs:
//
//   - once the row the keys move from is deleted, and taken out of the rows
//     chosen, they go on from the one that took its place, not from the top;
//   - Shift with a click or a key chooses that row alone while the user chose
//     none before, rather than those from the first;
//   - Cmd+Shift (Ctrl+Shift on Linux and Windows) with the keys chooses to
//     where they go beside the rows chosen before, and going back takes out
//     those it added.
//
// Set it before the table shows.
func (tb *TableElement[T, K]) RecordKeys() *TableElement[T, K] {
	ch := tb.Rows.ch
	if ch.set == nil {
		panic("ui: RecordKeys moves among the rows SelectMany chooses: give SelectMany first")
	}
	ch.records = &recordKeys[K]{}
	ch.sel.OwnedWrite() // standIn may write it wherever cursor is asked
	return tb
}

// standIn makes the row that took the place of the one of key k, where the
// keys moved from, theirs, if k was deleted: a row only hidden is still among
// those chosen.
func (ch *choice[K]) standIn(k K) bool {
	g := ch.records
	if g == nil {
		return false
	}
	if g.past = false; ch.set.PeekHas(k) {
		return false
	}
	n, i := ch.count(), ch.at
	for i < n && ch.skipped(i) {
		i++
	}
	if g.past = i >= n; g.past {
		return false
	}
	ch.at, ch.atKey, ch.ok = i, ch.key(i), true
	ch.sel.Set(ch.atKey)
	return true
}

// past reports whether the keys move from after the last row (recordKeys).
func (ch *choice[K]) past() bool { return ch.records != nil && ch.records.past }

// extended notes that the choice was extended to item i.
func (ch *choice[K]) extended(i int) {
	if g := ch.records; g != nil {
		g.end, g.rev = ch.key(i), reactive.SetRevision(ch.set)
	}
}

// extendBeside chooses the items from the pivot to i beside those chosen, and
// with back takes out those the last extension added that are not among them.
func (ch *choice[K]) extendBeside(i int, back bool) {
	n, s, g := ch.count(), ch.set, ch.records
	p := ch.pivotAt()
	if p < 0 || p >= n {
		ch.choose(i)
		return
	}
	last := max(0, min(p+ch.span, n-1))
	if !back || ch.span == 0 || ch.key(last) != g.end || reactive.SetRevision(s) != g.rev {
		// The choice is another's since, or the first one extended.
		last, g.except = p, nil
	}
	lo, hi := min(p, i), max(p, i)
	oldLo, oldHi := min(p, last), max(p, last)
	reactive.Batch(func() {
		for j := oldLo; j <= oldHi; j++ {
			if (j < lo || j > hi) && !ch.skipped(j) {
				k := ch.key(j)
				if _, ok := g.except[k]; !ok && s.Set(k, false) {
					ch.dirty = true
				}
			}
		}
		for j := lo; j <= hi; j++ {
			if ch.skipped(j) {
				continue
			}
			k := ch.key(j)
			switch {
			case s.Set(k, true):
				ch.dirty = true
			case j < oldLo || j > oldHi:
				if g.except == nil {
					g.except = map[K]struct{}{}
				}
				g.except[k] = struct{}{}
			}
		}
	})
	ch.rangeSet = nil
	ch.span = i - p
	ch.extended(i)
	ch.lead(i, false)
}

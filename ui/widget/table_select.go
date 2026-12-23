package widget

import (
	"iter"
	"maps"
	"slices"

	"github.com/egoist/mygo/internal/reactive"
)

// keySet is a set of row keys.
type keySet[K comparable] struct{ m map[K]struct{} }

func (s *keySet[K]) Has(k K) bool     { _, ok := s.m[k]; return ok }
func (s *keySet[K]) Len() int         { return len(s.m) }
func (s *keySet[K]) All() iter.Seq[K] { return maps.Keys(s.m) }
func (s *keySet[K]) Remove(k K)       { delete(s.m, k) }
func (s *keySet[K]) Clear()           { s.m = nil }
func (s *keySet[K]) Add(k K) {
	if s.m == nil {
		s.m = map[K]struct{}{}
	}
	s.m[k] = struct{}{}
}

// keys is a set of row keys of the grid's: the rows checked, or those chosen,
// which ui changes too: value is the grid's, under mu, and shown ui's, on the
// window's thread, which bind gives the setters' changes and commit reads the
// user's from.
type keys[K comparable] struct {
	value keySet[K]
	shown shownKeys[K]
	// changed holds the keys setters changed in value since the last
	// bind, which shown then takes alone; nil with dirty, shown takes
	// all of value.
	changed []K
	dirty   bool
	// gen counts the changes of value, for what is worked out from it.
	gen uint64
}

// bind brings shown up to date with value, on the window's thread, without mu:
// the cells reading shown take it.
func (s *keys[K]) bind() {
	mu.Lock()
	all, ks := s.dirty, make([]lineKey[K], 0, len(s.changed))
	var on []bool
	if all {
		ks = slices.Grow(ks, s.value.Len())
		for k := range s.value.All() {
			ks = append(ks, lineKey[K]{k: k})
		}
	} else {
		for _, k := range s.changed {
			ks, on = append(ks, lineKey[K]{k: k}), append(on, s.value.Has(k))
		}
	}
	s.changed, s.dirty = s.changed[:0], false
	mu.Unlock()
	set := s.shown.keys()
	switch {
	case all:
		set.Replace(ks...)
	case len(ks) > 0:
		reactive.Batch(func() {
			for i, k := range ks {
				set.Set(k, on[i])
			}
		})
	}
	s.shown.seen()
}

// set adds or removes k. Under mu.
func (s *keys[K]) set(k K, on bool) {
	s.gen++
	if on {
		s.value.Add(k)
	} else {
		s.value.Remove(k)
	}
	if !s.dirty {
		// Past an eighth of value, copying all of it costs less: a key
		// added costs about what cloning eight does.
		if s.changed = append(s.changed, k); len(s.changed)*8 > s.value.Len() {
			s.dirty = true
		}
	}
}

// keep drops the keys of rows gone from index. Under mu.
func (s *keys[K]) keep(index map[K]int) {
	var gone []K
	for k := range s.value.All() {
		if _, ok := index[k]; !ok {
			gone = append(gone, k)
		}
	}
	for _, k := range gone {
		s.set(k, false)
	}
}

// CheckboxColumn shows a check box first in each row, and one in the
// header that checks the rows shown.
func (t *DataGridViewWidget[T, K]) CheckboxColumn() *DataGridViewWidget[T, K] {
	t.change(func() { t.checks = true; t.remade() })
	return t
}

// shown returns the keys in that the rows shown hold, in the order shown.
// Under mu.
func (t *DataGridViewWidget[T, K]) shown(in *keySet[K]) []K {
	t.catchUp()
	n := in.Len()
	if n == 0 {
		return nil
	}
	t.sync()
	if n <= t.view.Len()/8 {
		return t.shownByPosition(in)
	}
	var ks []K
	for i := range t.view.Len() {
		if k := t.key(&t.src.rows[t.view.Row(i)]); in.Has(k) {
			if ks = append(ks, k); len(ks) == n {
				break
			}
		}
	}
	return ks
}

// at is a key and the place of its row in the view.
type at[K comparable] struct {
	pos int32
	key K
}

// placeRows brings the view, which holds rows deleted since until then, and
// posOf, each row's place in it, up to date. Under mu.
func (t *DataGridViewWidget[T, K]) placeRows() {
	t.sync()
	if t.posOf == nil || t.posVersion != t.view.Version() || len(t.posOf) != len(t.src.rows) {
		t.posOf = slices.Grow(t.posOf[:0], len(t.src.rows))[:len(t.src.rows)]
		for i := range t.posOf {
			t.posOf[i] = -1
		}
		for i := range t.view.Len() {
			t.posOf[t.view.Row(i)] = int32(i)
		}
		t.posVersion = t.view.Version()
	}
}

// positionOf returns where the row of key k shows in the view, -1
// if it is hidden or gone. Under mu.
func (t *DataGridViewWidget[T, K]) positionOf(k K) int {
	t.placeRows()
	if row, ok := t.src.index[k]; ok && row < len(t.posOf) {
		return int(t.posOf[row])
	}
	return -1
}

// lineOf returns the line ui shows the row of key k at, which counts the
// headers of the groups: -1 if it is hidden or gone. Under mu.
func (t *DataGridViewWidget[T, K]) lineOf(k K) int {
	if pos := t.positionOf(k); pos >= 0 {
		return t.lineAt(pos)
	}
	return -1
}

// lineAt returns the line of the row at position pos of the view, -1 when its
// group is folded. Under mu.
func (t *DataGridViewWidget[T, K]) lineAt(pos int) int {
	if t.fold != nil {
		return t.fold.line(t.view.Groups(), pos)
	}
	return t.view.PlaceOf(pos)
}

// placed returns the keys of in whose rows show in the view, with
// their places, in order. Under mu.
func (t *DataGridViewWidget[T, K]) placed(in *keySet[K]) []at[K] {
	t.placeRows()
	found := make([]at[K], 0, in.Len())
	for k := range in.All() {
		if row, ok := t.src.index[k]; ok && row < len(t.posOf) && t.posOf[row] >= 0 {
			found = append(found, at[K]{t.posOf[row], k})
		}
	}
	slices.SortFunc(found, func(a, b at[K]) int { return int(a.pos) - int(b.pos) })
	return found
}

// shownByPosition is shown for few keys: it looks each key's row up and
// sorts them by their place in the view, instead of walking the view.
func (t *DataGridViewWidget[T, K]) shownByPosition(in *keySet[K]) []K {
	found := t.placed(in)
	ks := make([]K, len(found))
	for i, f := range found {
		ks[i] = f.key
	}
	return ks
}

// chosenRows returns the lines the window shows that the user chose, when they
// are few and the window shows the view as it is; else false. On the window's
// thread.
func (t *DataGridViewWidget[T, K]) chosenRows() ([]int, bool) {
	mu.Lock()
	defer mu.Unlock()
	t.sync()
	in, f := &t.chosen.value, t.frame
	if f.removed != t.src.removedSeq || f.version != t.view.Version() || in.Len() > t.view.Len()/8 {
		return nil, false
	}
	found := t.placed(in)
	rows := make([]int, 0, len(found))
	for _, f := range found {
		if line := t.lineAt(int(f.pos)); line >= 0 {
			rows = append(rows, line)
		}
	}
	return rows, true
}

// toggleCheck checks the row of key k, or unchecks it, as the user did: from
// what it is now, whatever a setter did since the window showed it.
func (t *DataGridViewWidget[T, K]) toggleCheck(k K) {
	locked(func() {
		t.changed()
		if _, ok := t.src.index[k]; !ok {
			return // gone since
		}
		if on := !t.checked.value.Has(k); on {
			t.checked.set(k, true)
			t.fireCheck([]K{k}, nil)
		} else {
			t.checked.set(k, false)
			t.fireCheck(nil, []K{k})
		}
	})
}

// checkRows checks or unchecks the lines first to last of those the window
// shows in one pass under the lock, as the user did, and reports whether that
// changed any. Rows gone are left out.
func (t *DataGridViewWidget[T, K]) checkRows(first, last int, on bool) (changed bool) {
	locked(func() {
		c, f, before := &t.checked, t.frame, t.checked.value.Len()
		gone := f.removed != t.src.removedSeq
		// flipped are the keys this call checked or unchecked, for OnCheck.
		var flipped []K
		// Clear is right exactly when the window shows every row: rows added
		// since, or a filter or a view that changed since, are not its. The
		// lines of a grouped grid are its rows and a header for each group.
		if !on && !gone && first == 0 && last+1-len(f.groups) == len(t.src.rows) {
			if t.onCheck != nil {
				flipped = slices.Collect(c.value.All())
			}
			c.value.Clear()
			c.gen++
		} else {
			for i := first; i <= last; i++ {
				r := f.rowAt(i)
				if r == nil {
					continue
				}
				k := t.key(r)
				if _, ok := t.src.index[k]; !ok && gone {
					continue
				}
				if c.value.Has(k) != on {
					c.set(k, on)
					if t.onCheck != nil {
						flipped = append(flipped, k)
					}
				}
			}
		}
		if len(flipped) > 0 {
			// The header's box is the user's: it reports what it flipped.
			if on {
				t.fireCheck(flipped, nil)
			} else {
				t.fireCheck(nil, flipped)
			}
		}
		t.changed()
		changed = c.value.Len() != before
	})
	return changed
}

// Selected returns the keys of the rows selected that show, in the order
// shown.
func (t *DataGridViewWidget[T, K]) Selected() []K {
	mu.Lock()
	defer mu.Unlock()
	return t.shown(&t.chosen.value)
}

// CountSelected returns how many rows are selected that show, as many as
// Selected returns: a search hides the rows it leaves out, selected or not.
func (t *DataGridViewWidget[T, K]) CountSelected() int {
	mu.Lock()
	defer mu.Unlock()
	t.catchUp()
	return t.shownCount(&t.chosen.value)
}

// shownCount returns how many keys of ks are of rows the search keeps: ks
// holds keys of rows only, so without a search, all of them. Under mu.
func (t *DataGridViewWidget[T, K]) shownCount(ks *keySet[K]) (n int) {
	if t.filter == nil {
		return ks.Len()
	}
	for k := range ks.All() {
		if i, ok := t.src.index[k]; ok && t.filter(&t.src.rows[i]) {
			n++
		}
	}
	return n
}

// Checked returns the keys of the rows checked that show, in the order
// shown.
func (t *DataGridViewWidget[T, K]) Checked() []K {
	mu.Lock()
	defer mu.Unlock()
	return t.shown(&t.checked.value)
}

// IsChecked reports whether the row of key k is checked.
func (t *DataGridViewWidget[T, K]) IsChecked(k K) bool {
	mu.Lock()
	defer mu.Unlock()
	t.catchUp()
	return t.checked.value.Has(k)
}

// SetChecked checks, or unchecks, the rows of keys ks.
func (t *DataGridViewWidget[T, K]) SetChecked(ks []K, on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		for _, k := range ks {
			if _, ok := t.src.index[k]; ok || !on {
				t.checked.set(k, on)
			}
		}
	})
	return t
}

// SetSelected selects the rows of keys ks instead of those selected, firing
// no event (OnSelectionChanged is for the user's changes, as for SetChecked).
// A key that is not a row is ignored. Selected and CountSelected return the
// new set at once, so it can be called, from any goroutine, in a
// ContextMenuFunc's fn and read there. Unlike a click, it does not move the
// cursor: ui owns it, and moves it while it builds. In a ContextMenuFunc's
// fn, keep the right-clicked row in ks: the menu is built after fn, and a
// row it acts on that is not selected is selected then, as for a click.
func (t *DataGridViewWidget[T, K]) SetSelected(ks ...K) *DataGridViewWidget[T, K] {
	t.change(func() { t.setSelected(ks) })
	return t
}

// setSelected is SetSelected's core, which ListView's shares. Under mu.
func (t *DataGridViewWidget[T, K]) setSelected(ks []K) {
	t.catchUp()
	for _, k := range slices.Collect(t.chosen.value.All()) {
		t.chosen.set(k, false)
	}
	for _, k := range ks {
		if _, ok := t.src.index[k]; ok {
			t.chosen.set(k, true)
		}
	}
}

// AutoCheck unchecks the rows selected that show when at least half of
// them are checked, and checks them all otherwise.
func (t *DataGridViewWidget[T, K]) AutoCheck() *DataGridViewWidget[T, K] {
	t.change(func() {
		ks, on := t.shown(&t.chosen.value), 0
		for _, k := range ks {
			if t.checked.value.Has(k) {
				on++
			}
		}
		check := on*2 < len(ks)
		for _, k := range ks {
			t.checked.set(k, check)
		}
	})
	return t
}

// commit takes what the user changed in s: only the keys ui changed,
// unless they were too many, and no key of a row gone: a goroutine may
// delete rows between a frame and ui applying input to it. Changes setters
// made since the last build stay pending, if ui changed only some keys, or
// replace the set; a setter's bulk change (dirty) gives way to a
// replacement. When a setter and the user changed the same key since the
// last build, the setter wins if ui replaced the set (the pending keys are
// replayed over it), and the user wins if ui changed keys one by one.
// On the window's thread, without mu.
func (t *DataGridViewWidget[T, K]) commit(s *keys[K]) {
	locked(func() { t.commitLocked(s, lineKey[K]{}) })
}

// fireCheck posts OnCheck for the keys the user checked and unchecked. Under mu.
func (t *DataGridViewWidget[T, K]) fireCheck(on, off []K) {
	if h := t.onCheck; h != nil {
		for _, k := range on {
			Post(func() { h(k, true) })
		}
		for _, k := range off {
			Post(func() { h(k, false) })
		}
	}
}

// commitLocked is commit under mu, lead being the row the keys move from, the
// one a click added or took out.
func (t *DataGridViewWidget[T, K]) commitLocked(s *keys[K], lead lineKey[K]) {
	if reactive.SetRevision(s.shown.keys()) != s.shown.rev {
		t.take(s, lead)
	}
	if t.gone {
		s.keep(t.src.index)
	}
}

// take makes value what the user made of shown. Under mu.
func (t *DataGridViewWidget[T, K]) take(s *keys[K], lead lineKey[K]) {
	s.gen++
	t.changed()
	watching := s == &t.chosen && (t.onSelChanged != nil || t.watch != nil) || s == &t.checked && t.onCheck != nil
	var on, off []K
	// Choosing every row changes ui's set at once too, as a click on one does:
	// where the click made it all the rows shown, the two differ by the rows a
	// search hides and by what a setter changed meanwhile.
	f := t.frame
	one := lead.head == 0 && s.shown.toggled(lead.k) && s.shown.Has(lead.k) != s.value.Has(lead.k) &&
		(!f.filtered && len(s.changed) == 0 && !s.dirty || s.shown.Len() != len(f.order)-len(f.groups))
	if !one {
		var pending []bool
		if !s.dirty {
			for _, k := range s.changed {
				pending = append(pending, s.value.Has(k))
			}
		}
		if watching {
			for k := range s.shown.All() {
				if !s.value.Has(k) {
					on = append(on, k)
				}
			}
			for k := range s.value.All() {
				if !s.shown.Has(k) {
					off = append(off, k)
				}
			}
		}
		s.value.Clear()
		for k := range s.shown.All() {
			s.value.Add(k)
		}
		for i, k := range s.changed[:len(pending)] {
			if pending[i] {
				s.value.Add(k)
			} else {
				s.value.Remove(k)
			}
		}
		if s.dirty {
			s.changed, s.dirty = s.changed[:0], false
		}
		// What a setter changed meanwhile is the setter's, not the user's.
		on = slices.DeleteFunc(on, func(k K) bool { return !s.value.Has(k) })
		off = slices.DeleteFunc(off, func(k K) bool { return s.value.Has(k) })
	} else if k := lead.k; s.shown.Has(k) {
		if watching && !s.value.Has(k) {
			on = append(on, k)
		}
		s.value.Add(k)
	} else {
		if watching && s.value.Has(k) {
			off = append(off, k)
		}
		s.value.Remove(k)
	}
	s.shown.seen()
	switch {
	case len(on)+len(off) == 0:
	case s == &t.checked:
		t.fireCheck(on, off)
	default:
		t.selectionChanged()
		if t.watch != nil {
			t.watch(on, off)
		}
	}
}

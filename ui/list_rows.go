package ui

// What a list needs to show rows another store holds and changes, as package
// widget's ListBox does: its items are places in the store, and its rows follow
// the store themselves. They are for a List what the methods of the same names
// are for a Table (table_rows.go).

// KeepRows keeps the row made for a key when the item of the key changes,
// where a List makes it again: for rows that follow what they show by
// themselves, of items that only tell where it is. A row keeps the name
// RowLabel gave it until SetRowName. Set it before the list shows.
func (l *ListElement[T, K]) KeepRows() *ListElement[T, K] {
	v := l.v
	v.same = func(a, b T) bool { return true }
	then := v.placed
	v.placed = func(r *vrow[T, K]) {
		if label := l.label; v.e.x(r.node).label != "" {
			l.label = nil
			defer func() { l.label = label }()
		}
		then(r)
	}
	return l
}

// SetRowName gives the row made for key k the name a change of its item would
// (RowLabel), in a list keeping its rows (KeepRows).
func (l *ListElement[T, K]) SetRowName(k K, name string) {
	if r := l.v.rows[k]; l.Valid() && r != nil && l.label != nil {
		l.c.e.x(r.node).label = name
		l.c.e.mark(r.node, dirtyAccess)
	}
}

// FollowsEnd has the rows follow their end as they come (FollowEnd), or not, in
// a list that may show already: one that shows its end follows it from now on,
// and any other stays where it is until it does.
func (l *ListElement[T, K]) FollowsEnd(on bool) {
	l.v.follow, l.v.following = on, on && l.v.atEnd
}

// ListPlace is where a list is scrolled.
type ListPlace struct {
	row       int
	off       float64
	following bool
	// h is the height of a grid's rows (GridElement.Place): a grid of
	// other rows takes the row alone.
	h float32
}

// Place returns where the list is scrolled, which may be gone, for SetPlace of
// the one made in its place.
func (l *ListElement[T, K]) Place() ListPlace {
	return ListPlace{row: l.v.anchor, off: l.v.off, following: l.v.following}
}

// SetPlace scrolls a list not shown yet where p is.
func (l *ListElement[T, K]) SetPlace(p ListPlace) {
	l.v.anchor, l.v.off, l.v.keyed, l.v.following = p.row, p.off, false, l.v.follow && p.following
}

// ExtendWithCmd has Cmd+Shift (Ctrl+Shift on Linux and Windows) with the keys
// that move in a list choosing several (SelectMany) choose the rows from the one
// Shift extends from as Shift does, and keep the others chosen: only those the
// keys chose so go as they turn back.
func (l *ListElement[T, K]) ExtendWithCmd() *ListElement[T, K] {
	extendWithCmd(l.Element, l.ch, KeyUp, KeyDown, KeyHome, KeyEnd, KeyPageUp, KeyPageDown)
	return l
}

// extendWithCmd is ExtendWithCmd for the keys of el, which moves through ch.
func extendWithCmd[K comparable](el Element, ch *choice[K], keys ...Key) {
	for _, key := range keys {
		el.OnShortcut(Cmd|Shift, key, func() {
			cur, in := ch.cursor()
			if !in {
				cur = -1
			}
			n := ch.count()
			to := ch.step(cur, key)
			if to < 0 || to >= n {
				return
			}
			if p := ch.pivotAt(); p >= 0 && p < n && !macKeys { // on macOS extend does
				lo, hi := min(p, to), max(p, to)
				for j := min(p, p+ch.span); j <= max(p, p+ch.span) && j < n; j++ {
					if j >= 0 && (j < lo || j > hi) && ch.set.Set(ch.key(j), false) {
						ch.dirty = true
					}
				}
			}
			ch.extend(to, true)
		})
	}
}

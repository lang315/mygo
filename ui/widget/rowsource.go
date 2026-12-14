//go:build widget_unported

package widget

import (
	"slices"
	"weak"

	"github.com/egoist/mygo"
)

// A RowSource is the rows of tables, each told apart by a key of type K:
// one store for as many tables as show them (DataGridViewOf), each with its
// own sort, search, selection and checks. Its methods are safe from any
// goroutine; a change redraws every window that shows a table over it. The
// rows a source holds are never moved or removed in place: a table's
// frame keeps the rows it shows until it builds again.
type RowSource[T any, K comparable] struct {
	key   func(*T) K
	rows  []T
	index map[K]int // a key's row in rows
	// gens versions the rows by key for the tables' RowVersion: a row
	// changed in place, replaced or added has a generation of its own.
	gens rowGens[K]

	// log holds the changes after seq start, oldest first: a table reads
	// those after its cursor. seq numbers the changes made, removedSeq is
	// the last that removed or replaced rows. Past its bound the log is
	// dropped, and a table that fell behind it starts over.
	log        []srcChange
	start, seq uint64
	removedSeq uint64
	tables     []weak.Pointer[tableLink]
}

// srcChange is one change of a source's rows: row changed in place, or, for
// row -1, rows removed or replaced.
type srcChange struct{ row int }

// tableLink is what a source knows of a table over it: where the table has
// read the log to, and the table's id, to find its windows. The source
// holds it weakly: a table dropped by the app is collected.
type tableLink struct {
	id  int
	seq uint64
	// prune has the table drop what it holds of rows that went: it runs
	// as the rows go, so a key added again later is not the old one.
	prune func()
}

// NewRowSource makes a source of rows told apart by key, which runs under
// the package's lock. It holds no rows.
func NewRowSource[T any, K comparable](key func(*T) K) *RowSource[T, K] {
	return &RowSource[T, K]{key: key, index: map[K]int{}}
}

// attach adds a table's link to the source, up to date. Under mu.
func (s *RowSource[T, K]) attach(l *tableLink) {
	l.seq = s.seq
	s.tables = append(s.tables, weak.Make(l))
}

// bound is how many changes the log holds.
func (s *RowSource[T, K]) bound() int { return max(64, len(s.rows)/8) }

// record logs a change. Under mu.
func (s *RowSource[T, K]) record(row int) {
	s.seq++
	if row < 0 {
		s.removedSeq = s.seq
		for _, w := range s.tables {
			if l := w.Value(); l != nil {
				l.prune()
			}
		}
	}
	s.log = append(s.log, srcChange{row})
	s.trim()
}

// trim drops what every live table has read, forgets the tables dropped,
// and the whole log past its bound. Under mu.
func (s *RowSource[T, K]) trim() {
	low := s.seq
	live := s.tables[:0]
	for _, w := range s.tables {
		if l := w.Value(); l != nil {
			live = append(live, w)
			if l.seq >= s.start { // one behind the log starts over anyway
				low = min(low, l.seq)
			}
		}
	}
	clear(s.tables[len(live):])
	s.tables = live
	if drop := int(low - s.start); drop > 0 {
		s.log, s.start = s.log[drop:], low
	}
	if keep := s.bound() / 2; len(s.log) > s.bound() {
		// Past its bound the log drops its oldest half: tables behind
		// that start over, the others, up to date, are not touched.
		s.log, s.start = s.log[len(s.log)-keep:], s.seq-uint64(keep)
	}
}

// since returns the changes after seq, and false when they are gone from
// the log. Under mu.
func (s *RowSource[T, K]) since(seq uint64) ([]srcChange, bool) {
	if seq < s.start {
		return nil, false
	}
	return s.log[min(int(seq-s.start), len(s.log)):], true
}

// change runs fn under mu, then redraws the windows that show a table over
// the source.
func (s *RowSource[T, K]) change(fn func()) {
	wins := func() []*mygo.Window {
		mu.Lock()
		defer mu.Unlock() // fn runs the program's key func and UpdateRow's fn: it may panic
		fn()
		return s.windows()
	}()
	for _, w := range wins {
		invalidate(w)
	}
}

// windows returns the windows that show a table over the source. Under mu.
func (s *RowSource[T, K]) windows() (wins []*mygo.Window) {
	for w, f := range shown {
		for _, t := range s.tables {
			if l := t.Value(); l != nil {
				if _, ok := f.keep.widgets[l.id]; ok {
					wins = append(wins, w)
					break
				}
			}
		}
	}
	return wins
}

// updateLocked is UpdateRow for a caller that holds the package's lock: it
// runs fn on the row of key k, bumps its generation and logs the change, and
// returns the windows to invalidate once the lock is released (false when the
// source holds no row of k). Under mu.
func (s *RowSource[T, K]) updateLocked(k K, fn func(*T)) ([]*mygo.Window, bool) {
	i, ok := s.index[k]
	if !ok {
		return nil, false
	}
	fn(&s.rows[i])
	s.gens.bump(k)
	s.record(i)
	return s.windows(), true
}

// logLen and attached are for tests.
func (s *RowSource[T, K]) logLen() int {
	mu.Lock()
	defer mu.Unlock()
	return len(s.log)
}

func (s *RowSource[T, K]) attached() (n int) {
	mu.Lock()
	defer mu.Unlock()
	for _, w := range s.tables {
		if w.Value() != nil {
			n++
		}
	}
	return n
}

// SetRows holds a copy of rows instead of its rows. Of rows with the same
// key, the last stays, where the first was.
func (s *RowSource[T, K]) SetRows(rows []T) *RowSource[T, K] {
	s.change(func() {
		s.rows, s.index = make([]T, 0, len(rows)), make(map[K]int, len(rows))
		s.gens.reset()
		s.add(rows)
		s.record(-1)
	})
	return s
}

// AddRows holds rows after the others, each instead of the row of its key
// if one is held.
func (s *RowSource[T, K]) AddRows(rows []T) *RowSource[T, K] {
	s.change(func() { s.add(rows) })
	return s
}

// add appends rows, replacing those of keys held. Under mu.
func (s *RowSource[T, K]) add(rows []T) {
	for i := range rows {
		k := s.key(&rows[i])
		s.gens.bump(k)
		if j, ok := s.index[k]; ok {
			s.rows[j] = rows[i]
			s.record(j)
			continue
		}
		s.index[k] = len(s.rows)
		s.rows = append(s.rows, rows[i])
	}
}

// InsertRows holds rows before the row at i, from 0 (a place past the last
// row adds them after it), each instead of the row of its key if one is
// held, where that row is. The rows after i move down a place: their
// versions stay, so tables keep the rows they built of them. It copies the
// rows and renumbers those after i, as DeleteRows does.
func (s *RowSource[T, K]) InsertRows(i int, rows ...T) *RowSource[T, K] {
	s.change(func() {
		i = min(max(i, 0), len(s.rows))
		var ins []T
		var pos map[K]int // a key's place in ins: of a key twice, the last stays, where the first was
		for j := range rows {
			k := s.key(&rows[j])
			s.gens.bump(k)
			if at, ok := s.index[k]; ok {
				s.rows[at] = rows[j]
				s.record(at)
				continue
			}
			if at, ok := pos[k]; ok {
				ins[at] = rows[j]
				continue
			}
			if pos == nil {
				pos = map[K]int{}
			}
			pos[k] = len(ins)
			ins = append(ins, rows[j])
		}
		if len(ins) == 0 {
			return
		}
		// A new slice: a table's frame holds the old one.
		// It keeps the room a batched load reserved (AddRowsInBatches).
		out := make([]T, 0, max(cap(s.rows), len(s.rows)+len(ins)))
		out = append(append(append(out, s.rows[:i]...), ins...), s.rows[i:]...)
		for j := i; j < len(out); j++ {
			s.index[s.key(&out[j])] = j
		}
		s.rows = out
		s.record(-1)
	})
	return s
}

// Rows returns a copy of the rows held, in their order.
func (s *RowSource[T, K]) Rows() []T {
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(s.rows)
}

// UpdateRow runs fn on the row of key k, if one is held, to change it in
// place. fn runs under the package's lock: it changes the row but not its
// key, and calls no widget method.
func (s *RowSource[T, K]) UpdateRow(k K, fn func(*T)) *RowSource[T, K] {
	var wins []*mygo.Window
	func() {
		mu.Lock()
		defer mu.Unlock() // fn is the program's: it may panic
		wins, _ = s.updateLocked(k, fn)
	}()
	for _, w := range wins {
		invalidate(w)
	}
	return s
}

// DeleteRows removes the rows of keys ks.
func (s *RowSource[T, K]) DeleteRows(ks ...K) *RowSource[T, K] {
	s.change(func() {
		first := len(s.rows) // the first row removed
		for _, k := range ks {
			if i, ok := s.index[k]; ok {
				first = min(first, i)
				delete(s.index, k)
				s.gens.drop(k)
			}
		}
		if first == len(s.rows) {
			return
		}
		rows := append(make([]T, 0, len(s.rows)), s.rows[:first]...)
		for i := first; i < len(s.rows); i++ {
			k := s.key(&s.rows[i])
			if _, ok := s.index[k]; ok {
				s.index[k] = len(rows)
				rows = append(rows, s.rows[i])
			}
		}
		s.rows = rows
		s.record(-1)
	})
	return s
}

// Version returns the generation of the row of key k: it changes whenever the
// row changes (UpdateRow, AddRows of its key, SetRows), and is 0 for a key the
// source holds none of. The tables over the source are told apart by it which
// of their rows to build again.
func (s *RowSource[T, K]) Version(k K) uint64 {
	mu.Lock()
	defer mu.Unlock()
	return s.gens.of(k)
}

// Row returns the row of key k.
func (s *RowSource[T, K]) Row(k K) (T, bool) {
	mu.Lock()
	defer mu.Unlock()
	if i, ok := s.index[k]; ok {
		return s.rows[i], true
	}
	var zero T
	return zero, false
}

// Len returns how many rows the source holds.
func (s *RowSource[T, K]) Len() int { mu.Lock(); defer mu.Unlock(); return len(s.rows) }

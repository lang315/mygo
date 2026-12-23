package ui

import (
	"slices"
	"strconv"
	"testing"
	"time"
)

// fillTable shows n rows of cells "a0", "b0"… chosen as a block, whose fills go
// to got as "from>to". Rows are 0 to n-1, those of header a section's header.
func fillTable(t *testing.T, n int, header func(int) bool) (tt *Tester, rows *Set[int], cells *Signal[ColumnRange], got *[]string) {
	t.Helper()
	rows, cells, got = NewSet[int](), NewSignal(ColumnRange{}), new([]string)
	cols := []TableColumn{{Title: "a", Width: 100}, {Title: "b", Width: 100}}
	tt = NewTester(func() {
		tb := Table(ints(n), self, cols, func(i, c int) {
			if header != nil && header(i) {
				Text("head" + strconv.Itoa(i))
				return
			}
			Text(cols[c].Title + strconv.Itoa(i))
		})
		tb.SelectMany(rows).CellSelect(cells)
		if header != nil {
			tb.Header(header)
		}
		tb.FillHandle(func(from, to []int) { *got = append(*got, joinInts(from)+">"+joinInts(to)) })
	}, 400, 300)
	t.Cleanup(tt.Close)
	return tt, rows, cells, got
}

func joinInts(v []int) (s string) {
	for i, n := range v {
		if i > 0 {
			s += ","
		}
		s += strconv.Itoa(n)
	}
	return s
}

// handleOf returns where the handle is in the cell showing text: its corner.
func handleOf(t *testing.T, tt *Tester, text string) Point {
	t.Helper()
	e := tt.e
	for id := range e.nodes {
		if n := &e.nodes[id]; n.kind == kindText && n.gen != 0 && n.flags&flagRemoved == 0 && e.texts[id] == text {
			b := e.absRect(n.parent)
			return Point{b.X + b.W - 3, b.Y + b.H - 3}
		}
	}
	t.Fatalf("no cell %q", text)
	return Point{}
}

func clickCell(tt *Tester, text string, mods Modifiers) {
	p := textBox(tt, text).Center()
	tt.Press(p, mods)
	tt.Release(p)
}

func TestFillHandleDownAndUp(t *testing.T) {
	tt, rows, cells, got := fillTable(t, 6, nil)
	clickCell(tt, "a2", 0)
	clickCell(tt, "b3", Shift)
	from := handleOf(t, tt, "b3")
	tt.Press(from, 0)
	tt.MoveTo(textBox(tt, "a5").Center())
	if rows.PeekLen() != 4 || cells.Peek() != (ColumnRange{Cursor: "b", Anchor: "a"}) {
		t.Fatalf("dragged down to row 5 it shows %d rows and %+v, want 4 rows of the same columns", rows.PeekLen(), cells.Peek())
	}
	tt.MoveTo(textBox(tt, "a0").Center()) // the other way in the same drag
	if rows.PeekLen() != 4 || !rows.PeekHas(0) || rows.PeekHas(4) {
		t.Fatalf("dragged up to row 0 it shows rows %v", rows.PeekKeys())
	}
	tt.Release(textBox(tt, "a0").Center())
	clickCell(tt, "a4", 0)
	from = handleOf(t, tt, "a4")
	tt.Press(from, 0)
	tt.MoveTo(textBox(tt, "a5").Center())
	tt.Release(textBox(tt, "a5").Center())
	if want := []string{"2,3>1,0", "4>5"}; !slices.Equal(*got, want) {
		t.Fatalf("filled %q, want %q", *got, want)
	}
}

// Let go inside the block, or pressed off the handle, nothing is filled.
func TestFillHandleFillsNothing(t *testing.T) {
	tt, rows, _, got := fillTable(t, 6, nil)
	clickCell(tt, "a1", 0)
	clickCell(tt, "a3", Shift)
	from := handleOf(t, tt, "a3")
	tt.Press(from, 0)
	tt.MoveTo(textBox(tt, "a5").Center())
	tt.MoveTo(textBox(tt, "a2").Center())
	tt.Release(textBox(tt, "a2").Center())
	if len(*got) != 0 || rows.PeekLen() != 3 {
		t.Fatalf("filled %q and shows %d rows, want none and the block's 3", *got, rows.PeekLen())
	}
	p := textBox(tt, "a4").Center()
	tt.Press(p, 0)
	tt.MoveTo(textBox(tt, "a5").Center())
	tt.Release(textBox(tt, "a5").Center())
	if len(*got) != 0 || rows.PeekLen() != 2 {
		t.Fatalf("a drag from a cell filled %q and chose %d rows, want none and 2", *got, rows.PeekLen())
	}
}

// Rows chosen apart are no block to fill from.
func TestFillHandleOfRowsApart(t *testing.T) {
	tt, _, _, got := fillTable(t, 6, nil)
	clickCell(tt, "a1", 0)
	clickCell(tt, "a3", Cmd)
	p := handleOf(t, tt, "a3")
	tt.Press(p, 0)
	tt.MoveTo(textBox(tt, "a5").Center())
	tt.Release(textBox(tt, "a5").Center())
	if len(*got) != 0 {
		t.Fatalf("filled %q", *got)
	}
}

func TestFillHandleStepsOverHeaders(t *testing.T) {
	tt, _, _, got := fillTable(t, 6, func(i int) bool { return i == 3 })
	clickCell(tt, "a1", 0)
	p := handleOf(t, tt, "a1")
	tt.Press(p, 0)
	tt.MoveTo(textBox(tt, "a4").Center())
	tt.Release(textBox(tt, "a4").Center())
	if want := []string{"1>2,4"}; !slices.Equal(*got, want) {
		t.Fatalf("filled %q, want %q", *got, want)
	}
}

// Near the bottom the drag scrolls on.
func TestFillHandleScrolls(t *testing.T) {
	tt, rows, _, got := fillTable(t, 200, nil)
	clickCell(tt, "a1", 0)
	tt.Press(handleOf(t, tt, "a1"), 0)
	tt.MoveTo(Point{50, 298})
	for range 40 {
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(Point{50, 298})
	if len(*got) != 1 || rows.PeekLen() < 20 {
		t.Fatalf("filled %q over %d rows, want one fill past the rows first shown", *got, rows.PeekLen())
	}
}

// Rows that move under the drag, as live updates sort them, end it: the block is
// what it was, and nothing is filled.
func TestFillHandleEndsAsRowsMove(t *testing.T) {
	items := NewSignalFunc([]int{0, 1, 2, 3, 4, 5}, slices.Equal[[]int])
	rows, cells := NewSet[int](), NewSignal(ColumnRange{})
	fills := 0
	tt := NewTester(func() {
		Table(items, self, []TableColumn{{Title: "a", Width: 100}}, func(i, c int) { Text("a" + strconv.Itoa(i)) }).
			SelectMany(rows).CellSelect(cells).FillHandle(func(from, to []int) { fills++ })
	}, 400, 300)
	t.Cleanup(tt.Close)
	clickCell(tt, "a1", 0)
	tt.Press(handleOf(t, tt, "a1"), 0)
	tt.MoveTo(textBox(tt, "a3").Center())
	if rows.PeekLen() != 3 {
		t.Fatalf("the drag shows rows %v, want 1 to 3", rows.PeekKeys())
	}
	items.Set([]int{5, 4, 3, 2, 1, 0})
	tt.Frame()
	tt.MoveTo(textBox(tt, "a0").Center())
	tt.Release(textBox(tt, "a0").Center())
	if fills != 0 || rows.PeekLen() != 1 || !rows.PeekHas(1) {
		t.Fatalf("%d fills and rows %v, want none and row 1", fills, rows.PeekKeys())
	}
}

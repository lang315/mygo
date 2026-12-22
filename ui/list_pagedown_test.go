package ui

import "testing"

// pageTable is a table of 2000 rows in a 400×230 window whose height leaves
// its last row in view cut by the bottom (and, with wide, by the track of
// the horizontal bar too).
func pageTable(wide bool) (*Tester, *ListElement[int, int], *Signal[int]) {
	w := float32(300)
	if wide {
		w = 900
	}
	var l *ListElement[int, int]
	sel := NewSignal(-1)
	tt := NewTester(func() {
		l = Table(ints(2000), self, []TableColumn{{Title: "A", Width: w, Fixed: true}}, func(row, col int) { Textf("r%d", row) }).Select(sel).Rows
	}, 400, 230)
	tt.Frame()
	tt.Frame()
	return tt, l, sel
}

// fullRows returns the first and the last row that show whole: not cut by
// the top of the list, its bottom, or the track of its horizontal bar.
func fullRows(t *testing.T, tt *Tester, l *ListElement[int, int]) (first, last int) {
	t.Helper()
	box := l.c.e.absRect(l.id)
	top, bottom := box.Y, box.Y+box.H
	if bt, ok := hBarTop(tt, l); ok {
		bottom = bt
	}
	first, last = -1, -1
	v0, v1 := l.Visible()
	for i := v0; i < v1; i++ {
		r, ok := rowBox(l, i)
		if !ok || r.Y < top-0.01 || r.Y+r.H > bottom+0.01 {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
	}
	if first < 0 {
		t.Fatalf("no row shows whole between %v and %v", top, bottom)
	}
	return first, last
}

func TestPageKeysFromTheEdgeRowsInViewGoAPageFurther(t *testing.T) {
	for _, wide := range []bool{false, true} {
		name := "no horizontal bar"
		if wide {
			name = "horizontal bar"
		}
		t.Run(name, func(t *testing.T) {
			tt, l, _ := pageTable(wide)
			first, last := fullRows(t, tt, l)
			if _, end := l.Visible(); end-1 == last {
				t.Fatalf("setup: the last row in view, %d, is not cut", end-1)
			}
			if to := l.v.page(last, 1); to-last < last-first {
				t.Errorf("PageDown from the last whole row %d went to %d, less than the %d rows that show", last, to, last-first)
			}
			tt.Scroll(Point{200, 100}, 0, 500+7) // so that a row is cut at the top
			tt.Frame()
			tt.Frame()
			first, last = fullRows(t, tt, l)
			if v0, _ := l.Visible(); v0 == first {
				t.Fatalf("setup: the first row in view, %d, is not cut", v0)
			}
			if to := l.v.page(first, -1); first-to < last-first {
				t.Errorf("PageUp from the first whole row %d went to %d, less than the %d rows that show", first, to, last-first)
			}
		})
	}
}

// On macOS lists leave PageDown and PageUp to scrolling, so the Tester's keys
// move nothing there: the test above calls page, and this one presses the keys
// where they move the choice.
func TestPageDownTwiceMovesAPageEachTime(t *testing.T) {
	if macKeys {
		t.Skip("lists scroll on PageDown and PageUp on macOS; TestPageKeysFromTheEdgeRowsInViewGoAPageFurther covers page")
	}
	tt, _, sel := pageTable(true)
	tt.Click("r0")
	tt.Key(0, KeyPageDown)
	first := sel.Peek()
	tt.Key(0, KeyPageDown)
	if sel.Peek()-first <= 1 {
		t.Errorf("the second PageDown went from row %d to %d", first, sel.Peek())
	}
	second := sel.Peek()
	tt.Key(0, KeyPageUp)
	if second-sel.Peek() <= 1 {
		t.Errorf("PageUp went from row %d to %d", second, sel.Peek())
	}
}

package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// probeNode returns the first node of the last frame with role r (and label
// l when not empty).
func probeNode(t *testing.T, tt *ui.Tester, r ui.AccessRole, l string) TestNode {
	t.Helper()
	for _, n := range nodesOf(tt) {
		if n.Role == r && (l == "" || n.Label == l) {
			return n
		}
	}
	t.Fatalf("no node of role %v labeled %q", r, l)
	return TestNode{}
}

// probeTable is ui's table of three rows, filling the window, as the grid uses it.
func probeTable(cols []ui.TableColumn) *ui.TableElement[int, int] {
	tb := ui.Table([]int{0, 1, 2}, func(i int) int { return i }, cols, func(int, int) { ui.Text("x") })
	tb.Style(style.Grow(1))
	return tb
}

// Step 0 of the filter task: a HeaderCell callback adds a button and a text
// field to a header cell; a click on the button reaches the button and sorts
// nothing, and a click in the field then typing edits the field.
func TestFilterProbeHeaderCellChildTakesPointer(t *testing.T) {
	order := ui.NewSignal(ui.SortOrder{})
	clicks, text := 0, ui.NewSignal("")
	cols := []ui.TableColumn{{Title: "Name", Width: 200, Sortable: true}, {Title: "Kind", Width: 150, Sortable: true}}
	tt := ui.NewTester(func() {
		probeTable(cols).Sort(order).HeaderCell(func(cell ui.Element, col int) {
			if col != 0 {
				return
			}
			ui.Button("F").OnClick(func() { clicks++ })
			ui.TextInput(text).Style(style.Width(80))
		})
	}, 600, 400)
	tt.Frame()
	if err := tt.Click("F"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if clicks != 1 || order.Peek().Column != "" {
		t.Fatalf("a click on the header's button: %d clicks, sort %+v", clicks, order.Peek())
	}
	f := probeNode(t, tt, ui.RoleTextField, "")
	tt.ClickAt(f.Bounds.Center())
	tt.Frame()
	tt.Type("an")
	tt.Frame()
	if text.Peek() != "an" || order.Peek().Column != "" {
		t.Fatalf("typed into the header's field: %q, sort %+v", text.Peek(), order.Peek())
	}
}

// Step 0, the drop-down: a Popover anchored on a header's button holds a
// check box and a field, which take clicks and typing, sort nothing, and
// leave it open; in a Sortable header's own field, keys, Enter and a drag
// neither sort nor move the column.
func TestFilterProbeHeaderPopoverAndKeys(t *testing.T) {
	order := ui.NewSignal(ui.SortOrder{})
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	open, checked, inPop, inHead := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal("")
	changes := 0
	cols := []ui.TableColumn{{Title: "Name", Width: 200, Sortable: true}, {Title: "Kind", Width: 150, Sortable: true}}
	tt := ui.NewTester(func() {
		probeTable(cols).Sort(order).Columns(layout).HeaderCell(func(cell ui.Element, col int) {
			if col != 0 {
				return
			}
			b := ui.Button("F").OnClick(func() { open.Set(!open.Peek()) })
			ui.Popover(b, open, func(ui.Element) {
				ui.Checkbox(checked, "Doc").OnChange(func() { changes++ })
				ui.TextInput(inPop).Style(style.Width(120))
			})
			ui.TextInput(inHead).Style(style.Width(80))
		})
	}, 600, 400)
	tt.Frame()
	if err := tt.Click("F"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !open.Peek() {
		t.Fatal("the popover did not open")
	}
	if err := tt.Click("Doc"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if checked.Peek() || changes != 1 || !open.Peek() || order.Peek().Column != "" {
		t.Fatalf("after a click on the popover's box: checked %v, %d changes, open %v, sort %+v", checked.Peek(), changes, open.Peek(), order.Peek())
	}
	var pf TestNode
	for _, n := range nodesOf(tt) {
		if n.Role == ui.RoleTextField && n.Bounds.Y > 40 {
			pf = n
		}
	}
	if pf.Role != ui.RoleTextField {
		t.Fatal("no field in the popover")
	}
	tt.ClickAt(pf.Bounds.Center())
	tt.Frame()
	tt.Type("do")
	tt.Frame()
	if inPop.Peek() != "do" || !open.Peek() || order.Peek().Column != "" {
		t.Fatalf("typed in the popover: %q, open %v, sort %+v", inPop.Peek(), open.Peek(), order.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Fatal("Escape left the popover open")
	}
	// The header's own field.
	var hf TestNode
	for _, n := range nodesOf(tt) {
		if n.Role == ui.RoleTextField && n.Bounds.Y < 40 {
			hf = n
		}
	}
	x, y := hf.Bounds.X+hf.Bounds.W/2, hf.Bounds.Y+hf.Bounds.H/2
	tt.ClickAt(point(x, y))
	tt.Frame()
	tt.Type("a b")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Press(point(x, y), 0)
	tt.Frame()
	for d := float32(5); d <= 30; d += 5 {
		tt.MoveTo(point(x+d, y))
		tt.Frame()
	}
	tt.Release(point(x+30, y))
	tt.Frame()
	if inHead.Peek() != "a b" || order.Peek().Column != "" || len(layout.Peek().Order) != 0 {
		t.Fatalf("in the header's field: %q, sort %+v, order %v", inHead.Peek(), order.Peek(), layout.Peek().Order)
	}
	name := probeNode(t, tt, ui.RoleColumnHeader, "Name")
	if name.Bounds.X != 0 {
		t.Fatalf("the Name column moved to %v", name.Bounds.X)
	}
}

// Step 0, the auto filter row: a field on a second line under the title, the
// header made taller by a theme's HeaderHeight, as wide as its column after
// a resize, scrolling sideways with it and pinned with a Frozen one.
func TestFilterProbeHeaderSecondLine(t *testing.T) {
	texts := [3]*ui.Signal[string]{ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")}
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	cols := []ui.TableColumn{{Title: "A", Width: 120, Frozen: true}, {Title: "B", Width: 400}, {Title: "C", Width: 400}}
	const fieldH = 28
	tt := ui.NewTester(func() {
		tb := probeTable(cols).Columns(layout)
		tb.HeaderHeight(ui.Current().Theme().Space(8) + fieldH)
		tb.HeaderCell(func(cell ui.Element, col int) {
			cell.Style(style.Padding(0, 10, fieldH, 10))
			ui.TextInput(texts[col]).Style(style.Position(style.Absolute), style.Bottom(2), style.InsetStart(2), style.InsetEnd(2), style.Height(fieldH-4), style.MinWidth(0), style.MinHeight(0))
		})
	}, 500, 300)
	tt.Frame()
	fields := func() (out []TestNode) {
		for _, n := range nodesOf(tt) {
			if n.Role == ui.RoleTextField {
				out = append(out, n)
			}
		}
		return out
	}
	heads := func() (out []TestNode) {
		for _, n := range nodesOf(tt) {
			if n.Role == ui.RoleColumnHeader {
				out = append(out, n)
			}
		}
		return out
	}
	fs, hs := fields(), heads()
	if len(fs) != 3 || len(hs) != 3 {
		t.Fatalf("%d fields, %d headers", len(fs), len(hs))
	}
	for i := range fs {
		h, f := hs[i].Bounds, fs[i].Bounds
		if i == 2 {
			continue // out of view until the scroll
		}
		if f.Y < h.Y+h.H/2-1 || f.Y+f.H > h.Y+h.H+0.5 {
			t.Errorf("field %d at %+v is not on the second line of its header %+v", i, f, h)
		}
		if f.W < h.W-6 || f.W > h.W {
			t.Errorf("field %d is %v wide, its header %v", i, f.W, h.W)
		}
	}
	// Type into B's field.
	tt.ClickAt(fs[1].Bounds.Center())
	tt.Frame()
	tt.Type("zz")
	tt.Frame()
	if texts[1].Peek() != "zz" {
		t.Fatalf("typed into B's field: %q", texts[1].Peek())
	}
	// Resize B by layout.
	layout.Set(ui.TableLayout{Widths: map[string]float32{"B": 300}})
	tt.Frame()
	fs, hs = fields(), heads()
	if f, h := fs[1].Bounds, hs[1].Bounds; f.W < h.W-6 || f.W > h.W || h.W != 300 {
		t.Errorf("after a resize to 300, B's field %+v, header %+v", f, h)
	}
	// Scroll sideways.
	before := fs
	tt.Scroll(point(250, 150), 200, 0)
	tt.Frame()
	fs, hs = fields(), heads()
	if fs[0].Bounds.X != before[0].Bounds.X {
		t.Errorf("the Frozen column's field moved from %v to %v", before[0].Bounds.X, fs[0].Bounds.X)
	}
	if hs[2].Bounds.X == 0 || fs[2].Bounds.X < hs[2].Bounds.X || fs[2].Bounds.X > hs[2].Bounds.X+4 {
		t.Errorf("C's field at %+v, not over its header %+v", fs[2].Bounds, hs[2].Bounds)
	}
}

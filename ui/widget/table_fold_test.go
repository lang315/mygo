package widget

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/uihook"
	"github.com/egoist/mygo/ui"
)

type crop struct {
	ID         int
	Name, Kind string
}

// cropGrid is a grid of five fruits in two groups, "citrus" (lemon, lime)
// and "pome" (apple, pear, quince), folding, alone in a window.
func cropGrid(t *testing.T) (*DataGridViewWidget[crop, int], *ui.Tester) {
	t.Helper()
	g := DataGridView(func(f *crop) int { return f.ID },
		Column[crop]{Title: "Name", Text: func(f *crop) string { return f.Name }, Width: 200, Sortable: true, Filterable: true},
		Column[crop]{Title: "Kind", Text: func(f *crop) string { return f.Kind }, Width: 200},
	).SetRows([]crop{
		{1, "apple", "pome"}, {2, "lemon", "citrus"}, {3, "pear", "pome"}, {4, "lime", "citrus"}, {5, "quince", "pome"},
	}).SetGroupBy(func(f *crop) string { return f.Kind }).SetGroupsCollapsible(true).Expand()
	tt := ui.NewTester(content(g), 600, 500)
	t.Cleanup(tt.Close)
	tt.Frame()
	return g, tt
}

// shownNames returns which of the fruits show, in the order of names.
func shownNames(tt *ui.Tester) []string {
	var got []string
	for _, n := range []string{"apple", "lemon", "lime", "pear", "quince"} {
		if tt.HasText(n) {
			got = append(got, n)
		}
	}
	return got
}

func wantShown(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	if got := shownNames(tt); !slices.Equal(got, want) {
		t.Errorf("rows shown %q, want %q", got, want)
	}
}

// A click on a group's header folds its group, keeping its count, and
// another unfolds it; assistive technology is told which.
func TestGroupFoldClick(t *testing.T) {
	g, tt := cropGrid(t)
	head := func(open bool) {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleDisclosure, "pome (3)")
		if !ok || a.Expanded != open {
			t.Errorf("header of pome: found %v, expanded %v, want %v", ok, a.Expanded, open)
		}
	}
	wantShown(t, tt, "apple", "lemon", "lime", "pear", "quince")
	head(true)
	if err := tt.Click("pome (3)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantShown(t, tt, "lemon", "lime")
	head(false)
	if got := g.CollapsedGroups(); !slices.Equal(got, []string{"pome"}) {
		t.Errorf("collapsed %q", got)
	}
	tt.Click("pome (3)")
	tt.Frame()
	wantShown(t, tt, "apple", "lemon", "lime", "pear", "quince")
	head(true)
	if got := g.CollapsedGroups(); len(got) != 0 {
		t.Errorf("collapsed %q", got)
	}
}

// The program folds and unfolds by name, and assistive technology by its
// own actions.
func TestGroupFoldSetAndAccess(t *testing.T) {
	g, tt := cropGrid(t)
	g.SetCollapsedGroups("pome", "citrus")
	tt.Frame()
	wantShown(t, tt)
	for _, n := range uihook.AccessTree(tt).Nodes {
		if n.Label == "citrus (2)" {
			tt.AccessAction(n.ID, platform.AccessExpand)
		}
	}
	wantShown(t, tt, "lemon", "lime")
	g.SetGroupsCollapsible(false)
	tt.Frame()
	wantShown(t, tt, "apple", "lemon", "lime", "pear", "quince")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "citrus (2)"); ok {
		t.Error("a header of a grid that does not fold is a disclosure")
	}
}

// Rows chosen before a fold stay selected; what the user copies or chooses
// after it leaves the folded rows out, in a sorted grid too.
func TestGroupFoldSelection(t *testing.T) {
	g, tt := cropGrid(t)
	g.AddRow(crop{6, "plum", "stone"}).SortBy(ui.SortOrder{Column: "Name", Descending: true})
	changes := 0
	g.OnSelectionChanged(func() { changes++ })
	tt.Frame()
	// The lines: citrus, lime, lemon, pome, quince, pear, apple, stone, plum.
	tt.Click("lemon")
	tt.HoldModifiers(ui.Cmd)
	tt.Click("pear")
	tt.HoldModifiers(0)
	delivered := func() int {
		done := make(chan struct{})
		Post(func() { close(done) }) // after any handler posted before it
		<-done
		return changes
	}
	before := delivered()
	tt.Click("pome (3)")
	tt.Frame()
	if got := g.Selected(); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("selected after the fold %v", got)
	}
	if n := delivered(); n != before {
		t.Errorf("the fold ran OnSelectionChanged %d times", n-before)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "lemon\tcitrus" {
		t.Errorf("copied %q", got)
	}
	// Shift from lime to plum, across the folded group.
	tt.Click("lime")
	tt.HoldModifiers(ui.Shift)
	tt.Click("plum")
	tt.HoldModifiers(0)
	if got := g.Selected(); !slices.Equal(got, []int{4, 2, 6}) {
		t.Errorf("selected by Shift %v", got)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	if got := g.Selected(); !slices.Equal(got, []int{4, 2, 6}) {
		t.Errorf("selected by select all %v", got)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "lime\tcitrus\nlemon\tcitrus\nplum\tstone" {
		t.Errorf("copied %q", got)
	}
}

// The header's check box and Space check the rows that show.
func TestGroupFoldChecks(t *testing.T) {
	g, tt := cropGrid(t)
	g.CheckboxColumn()
	tt.Frame()
	tt.Click("apple")
	tt.HoldModifiers(ui.Cmd)
	tt.Click("lemon")
	tt.HoldModifiers(0)
	tt.Click("pome (3)")
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if got := g.Checked(); !slices.Equal(got, []int{2}) {
		t.Errorf("Space checked %v, want the row shown", got)
	}
	tt.Click("Check all")
	tt.Frame()
	if got := g.Checked(); !slices.Equal(got, []int{2, 4}) {
		t.Errorf("Check all checked %v", got)
	}
	if a, _ := tt.AccessNamed("Check all"); !a.Checked {
		t.Error("the header's box is not checked with every row shown checked")
	}
	tt.Click("Check all")
	tt.Frame()
	if got := g.Checked(); len(got) != 0 {
		t.Errorf("Check all again left %v", got)
	}
}

// A fold is kept by the group's title through searches and rows that come
// and go; counts, totals and ShownCells give every row.
func TestGroupFoldSearchedAndChanged(t *testing.T) {
	g, tt := cropGrid(t)
	g.SetCollapsedGroups("citrus")
	g.Search("Name", "l") // apple, lemon, lime
	tt.Frame()
	wantShown(t, tt, "apple")
	if !tt.HasText("citrus (2)") {
		t.Errorf("no header counting the folded rows: %q", tt.Texts())
	}
	_, rows := g.ShownCells()
	var names []string
	for _, r := range rows {
		names = append(names, r[0])
	}
	if !slices.Equal(names, []string{"lemon", "lime", "apple"}) {
		t.Errorf("exported %q", names)
	}
	g.Search("Name", "apple") // citrus goes
	tt.Frame()
	if tt.HasText("citrus (2)") {
		t.Fatal("citrus stayed")
	}
	g.Search("Name", "")
	tt.Frame()
	wantShown(t, tt, "apple", "pear", "quince")
	g.DeleteRows(2, 4)
	tt.Frame()
	g.AddRow(crop{7, "lime", "citrus"})
	tt.Frame()
	wantShown(t, tt, "apple", "pear", "quince")
}

// In a grid of many rows, where the rows chosen are few beside them: the
// copy, the index column, the totals and the current cell with a group
// above them folded.
func TestGroupFoldMany(t *testing.T) {
	count := func(rows iter.Seq[*prof]) string {
		n := 0
		for range rows {
			n++
		}
		return fmt.Sprintf("n=%d", n)
	}
	g := profGrid(
		Column[prof]{Title: "Name", Text: func(p *prof) string { return p.Name }, Width: 200, Summary: count, GroupSummary: count},
		Column[prof]{Title: "Status", Text: func(p *prof) string { return p.Status }, Width: 200},
	).IndexColumn()
	g.SetGroupBy(func(p *prof) string { return p.Status }).SetGroupsCollapsible(true)
	tt := profTester(g)
	t.Cleanup(tt.Close)
	// failed's 7 rows come first, then idle's from p00000.
	tt.Click("p00007")
	g.SetCollapsedGroups("failed")
	tt.Frame()
	if tt.HasText("p00007") {
		t.Fatal("the folded row shows")
	}
	for _, s := range []string{"failed (7)", "n=7", "n=10000", "8"} {
		if !tt.HasText(s) {
			t.Errorf("no %q among %q", s, tt.Texts())
		}
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "" {
		t.Errorf("copied the folded row: %q", got)
	}
	tt.Click("p00002")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "p00002\tidle" {
		t.Errorf("copied %q", got)
	}
}

// The keys go on among the rows shown once the group they were in folds, and
// the current cell of a row below a folded group is that row's.
func TestGroupFoldKeys(t *testing.T) {
	g, tt := cropGrid(t)
	g.SetGroupOrder("citrus", "pome").EditColumn("Name", CellEditor[crop]{
		Set: func(c *crop, s string) { c.Name = s },
	})
	tt.Frame()
	tt.Click("lime")
	tt.Click("citrus (2)")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := g.Selected(); len(got) != 1 || g.kindOf(got[0]) != "pome" {
		t.Errorf("Down chose %v", got)
	}
	if !g.SetCurrentCell(3, "Name") {
		t.Fatal("no current cell")
	}
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if got := g.Selected(); !slices.Equal(got, []int{5}) {
		t.Errorf("Down from pear chose %v", got)
	}
}

// A click that folds the group of the cell being edited writes it first; a
// refusal keeps the group open.
func TestGroupFoldWhileEditing(t *testing.T) {
	var wrote []string
	var g *DataGridViewWidget[crop, int]
	var tt *ui.Tester
	open := func() {
		g, tt = cropGrid(t)
		g.EditColumn("Name", CellEditor[crop]{
			Validate: func(_ *crop, s string) error {
				if s == "no" {
					return errors.New("refused")
				}
				return nil
			},
			Set: func(c *crop, s string) {
				wrote = append(wrote, s)
				c.Name = s
			},
		})
		tt.Frame()
	}
	open()
	edit := func(s string) {
		t.Helper()
		if !g.BeginEdit(1, "Name") {
			t.Fatal("no edit")
		}
		tt.Frame()
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(s)
	}
	edit("no")
	tt.Click("pome (3)")
	tt.Frame()
	if len(g.CollapsedGroups()) != 0 {
		t.Error("the group folded over a refused cell")
	}
	open()
	edit("apricot")
	tt.Click("pome (3)")
	tt.Frame()
	if !slices.Equal(wrote, []string{"apricot"}) || len(g.CollapsedGroups()) != 1 {
		t.Errorf("wrote %q, folded %q", wrote, g.CollapsedGroups())
	}
	// Folded by the program, the edit is given up.
	g.SetCollapsedGroups()
	tt.Frame()
	edit("x")
	g.SetCollapsedGroups("pome")
	tt.Frame()
	g.SetCollapsedGroups()
	tt.Frame()
	if !slices.Equal(wrote, []string{"apricot"}) || !tt.HasText("apricot") {
		t.Errorf("wrote %q", wrote)
	}
}

// The whole line of a header folds: its totals too, and the room beside them.
func TestGroupFoldHeaderLine(t *testing.T) {
	g2 := DataGridView(func(c *crop) int { return c.ID },
		Column[crop]{Title: "Name", Text: func(c *crop) string { return c.Name }, Width: 100},
		Column[crop]{Title: "Kind", Text: func(c *crop) string { return c.Kind }, Width: 100,
			GroupSummary: func(iter.Seq[*crop]) string { return "total" }},
		Column[crop]{Title: "More", Text: func(*crop) string { return "" }, Width: 100},
	).SetRows([]crop{{1, "apple", "pome"}}).SetGroupBy(func(c *crop) string { return c.Kind }).SetGroupsCollapsible(true).Expand()
	tt2 := ui.NewTester(content(g2), 600, 400)
	t.Cleanup(tt2.Close)
	tt2.Frame()
	click := func(where string, do func()) {
		t.Helper()
		before := len(g2.CollapsedGroups())
		do()
		tt2.Frame()
		if len(g2.CollapsedGroups()) == before {
			t.Errorf("a click on %s did not fold or unfold", where)
		}
	}
	click("the total", func() { tt2.Click("total") })
	head, _ := tt2.AccessByRole(ui.RoleDisclosure, "pome (1)")
	y := head.Bounds.Y + head.Bounds.H/2
	for _, x := range []float32{50, 250, 500} {
		click(fmt.Sprintf("x=%v", x), func() { tt2.ClickAt(ui.Point{X: x, Y: y}) })
	}
}

// kindOf returns the group of the crop of key id.
func (t *DataGridViewWidget[T, K]) kindOf(id K) string {
	mu.Lock()
	defer mu.Unlock()
	return t.groupBy(&t.src.rows[t.src.index[id]])
}

// A ListView's icon views fold nothing: folding is the table's.
func TestGroupFoldIconViews(t *testing.T) {
	lv := ListView(func(c *crop) int { return c.ID },
		Column[crop]{Title: "Name", Text: func(c *crop) string { return c.Name }, Width: 100},
	).SetRows([]crop{{1, "apple", "pome"}, {2, "lemon", "citrus"}}).SetGroupBy(func(c *crop) string { return c.Kind })
	lv.Details().SetGroupsCollapsible(true).SetCollapsedGroups("citrus")
	tt := ui.NewTester(content(lv.Expand()), 600, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	wantShown(t, tt, "apple")
	lv.SetView(ViewLargeIcon)
	tt.Frame()
	wantShown(t, tt, "apple", "lemon")
}

// cellCropGrid is cropGrid with a third group, whose names edit, in the order
// citrus (lemon, lime), pome (apple, pear, quince), stone (plum).
func cellCropGrid(t *testing.T) (*DataGridViewWidget[crop, int], *ui.Tester) {
	t.Helper()
	g, tt := cropGrid(t)
	g.AddRow(crop{6, "plum", "stone"}).SetGroupOrder("citrus", "pome", "stone").
		EditColumn("Name", CellEditor[crop]{Set: func(c *crop, s string) { c.Name = s }})
	tt.Frame()
	return g, tt
}

// clickName clicks the Name cell of the row named name, with mods held.
func clickName(t *testing.T, tt *ui.Tester, name string, mods ui.Modifiers) {
	t.Helper()
	clickAtWith(tt, mods, 50, find(t, tt, name).Center().Y)
	tt.Frame()
}

func wantNames(t *testing.T, g *DataGridViewWidget[crop, int], want ...string) {
	t.Helper()
	_, rows := g.ShownCells()
	var got []string
	for _, r := range rows {
		got = append(got, r[0])
	}
	if !slices.Equal(got, want) {
		t.Errorf("names %q, want %q", got, want)
	}
}

// A paste from a cell goes on over the rows shown, past a folded group.
func TestGroupFoldPasteRows(t *testing.T) {
	g, tt := cellCropGrid(t)
	g.PasteCells().SetCollapsedGroups("pome")
	settleTable(tt)
	clickName(t, tt, "lime", 0)
	paste(tt, "A\nB\n")
	wantNames(t, g, "lemon", "A", "apple", "pear", "quince", "B")
	if got := g.Selected(); !slices.Equal(got, []int{4, 6}) {
		t.Errorf("selected %v", got)
	}
}

// A block chosen before its group folded: a value pasted, a copy and
// SelectedCells leave the folded rows out, and Selected keeps them.
func TestGroupFoldBlock(t *testing.T) {
	g, tt := cellCropGrid(t)
	g.PasteCells()
	settleTable(tt)
	clickName(t, tt, "lime", 0)
	clickName(t, tt, "plum", ui.Shift)
	g.SetCollapsedGroups("pome")
	settleTable(tt)
	if got := g.Selected(); !slices.Equal(got, []int{4, 1, 3, 5, 6}) {
		t.Errorf("selected %v", got)
	}
	if ks, cols := g.SelectedCells(); !slices.Equal(ks, []int{4, 6}) || !slices.Equal(cols, []string{"Name"}) {
		t.Errorf("block %v %q", ks, cols)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "lime\nplum" {
		t.Errorf("copied %q", got)
	}
	paste(tt, "Z")
	wantNames(t, g, "lemon", "Z", "apple", "pear", "quince", "Z")
}

// A block whose first rows are folded pastes from the first row shown.
func TestGroupFoldPasteFromAHiddenFirstRow(t *testing.T) {
	g, tt := cellCropGrid(t)
	g.PasteCells()
	settleTable(tt)
	clickName(t, tt, "apple", 0)
	clickName(t, tt, "plum", ui.Shift)
	g.SetCollapsedGroups("pome")
	settleTable(tt)
	paste(tt, "A\nB")
	wantNames(t, g, "lemon", "lime", "apple", "pear", "quince", "A")
}

// A drag of the fill handle across a folded group fills the rows shown.
func TestGroupFoldFill(t *testing.T) {
	g, tt := cellCropGrid(t)
	g.SetFillHandle(true).SetCollapsedGroups("pome")
	settleTable(tt)
	clickName(t, tt, "lemon", 0)
	tt.Press(point(197, find(t, tt, "lemon").Y+29), 0) // the handle, in the cell's corner
	to := point(50, find(t, tt, "plum").Center().Y)
	tt.MoveTo(to)
	tt.Release(to)
	settleTable(tt)
	wantNames(t, g, "lemon", "lemon", "apple", "pear", "quince", "lemon")
	// A block across the folded group, chosen since, fills from its rows.
	g.SetRows([]crop{{1, "apple", "pome"}, {2, "lemon", "citrus"}, {4, "A8", "citrus"}, {6, "A9", "stone"}})
	settleTable(tt)
	clickName(t, tt, "A8", 0)
	clickName(t, tt, "A9", ui.Shift)
	to = point(50, find(t, tt, "lemon").Center().Y)
	tt.Press(point(197, find(t, tt, "A9").Y+29), 0)
	tt.MoveTo(to)
	tt.Release(to)
	settleTable(tt)
	wantNames(t, g, "A7", "A8", "apple", "A9")
}

// Undo takes back an edit of a row folded since, and leaves the current cell.
func TestGroupFoldUndo(t *testing.T) {
	g, tt := cellCropGrid(t)
	g.PasteCells().SetUndoLimit(5)
	settleTable(tt)
	clickName(t, tt, "apple", 0)
	paste(tt, "apricot")
	g.SetCollapsedGroups("pome")
	settleTable(tt)
	clickName(t, tt, "plum", 0)
	if !g.Undo() {
		t.Fatal("nothing undone")
	}
	settleTable(tt)
	wantNames(t, g, "lemon", "lime", "apple", "pear", "quince", "plum")
	if k, col, ok := g.CurrentCell(); !ok || k != 6 || col != "Name" {
		t.Errorf("current cell %v %q %v", k, col, ok)
	}
	if !g.Redo() {
		t.Fatal("nothing redone")
	}
	settleTable(tt)
	wantNames(t, g, "lemon", "lime", "apricot", "pear", "quince", "plum")
}

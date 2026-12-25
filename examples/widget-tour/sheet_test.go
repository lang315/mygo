package main

import (
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The columns of the sheet, as ShownCells lists them.
const (
	sID = iota
	sItem
	sCategory
	sQty
	sPrice
	sTotal
)

const (
	qtyRefused   = "Nothing was pasted: Qty must be a whole number, 0 or more"
	priceRefused = "Nothing was pasted: Price must be a number, 0 or more"
)

func sheetTester(t *testing.T) (*widget.Tester, *widget.DataGridViewWidget[order, int]) {
	t.Helper()
	page, grid := sheetPage()
	tt := widget.NewTester(t, page, 1000, 700)
	settle(tt)
	return tt, grid
}

// sheetRows returns the cells of the rows the sheet shows.
func sheetRows(grid *widget.DataGridViewWidget[order, int]) [][]string {
	_, rows := grid.ShownCells()
	return rows
}

// sheetCell is the cell of the row whose Item reads item, in the column
// titled col.
func sheetCell(t *testing.T, tt *widget.Tester, item, col string) ui.Rect {
	t.Helper()
	text := tourNode(t, tt, ui.RoleText, item).Bounds.Center()
	head := tourNode(t, tt, ui.RoleColumnHeader, col).Bounds.Center()
	for _, n := range tt.Nodes() {
		if b := n.Bounds; n.Role == ui.RoleCell && head.X >= b.X && head.X < b.X+b.W && text.Y >= b.Y && text.Y < b.Y+b.H {
			return b
		}
	}
	t.Fatalf("no cell of %q in %q", item, col)
	return ui.Rect{}
}

// sheetPaste clicks the cell and pastes text, as Ctrl+V does.
func sheetPaste(t *testing.T, tt *widget.Tester, item, col, text string) {
	t.Helper()
	tt.ClickAt(sheetCell(t, tt, item, col).Center())
	settle(tt)
	tt.SetClipboard(text)
	tt.Key(ui.Cmd, ui.KeyV)
	settle(tt)
}

// sheetClick clicks the button or toggle labeled s.
func sheetClick(t *testing.T, tt *widget.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatal(err)
	}
	settle(tt)
}

// sheetWant fails unless row i of rows reads want from column from on.
func sheetWant(t *testing.T, rows [][]string, i, from int, want ...string) {
	t.Helper()
	if got := rows[i][from : from+len(want)]; !slices.Equal(got, want) {
		t.Fatalf("row %d from column %d reads %q, want %q", i, from, got, want)
	}
}

// Case 1: the tour opens on the page, which shows the rows, and a line of
// Qty 2 and Price 15000 totals 30000.
func TestSheetPageShowsTheRows(t *testing.T) {
	tt := widget.NewTester(t, tour(nil), 1000, 700)
	tt.Frame()
	sheetClick(t, tt, "Spreadsheet")
	for _, s := range []string{"Cà phê sữa đá", "Bánh mì thịt", "30000"} {
		if !tt.HasText(s) {
			t.Fatalf("%q is not shown; texts %q", s, tt.Texts())
		}
	}
}

func TestSheetRowsAndTotals(t *testing.T) {
	_, grid := sheetPage()
	rows := sheetRows(grid)
	if len(rows) != 14 {
		t.Fatalf("%d rows, want 14", len(rows))
	}
	sheetWant(t, rows, 0, 0, "1", "Cà phê sữa đá", "Cà phê", "2", "15000", "30000")
	categories := map[string]bool{}
	for i, r := range rows {
		categories[r[sCategory]] = true
		qty, _ := strconv.Atoi(r[sQty])
		price, _ := strconv.ParseFloat(r[sPrice], 64)
		if want := strconv.FormatFloat(float64(qty)*price, 'f', -1, 64); r[sTotal] != want {
			t.Errorf("row %d: Total %q, want Qty x Price = %q", i, r[sTotal], want)
		}
	}
	if len(categories) != 4 {
		t.Fatalf("%d categories %v, want 4", len(categories), categories)
	}
}

// Case 2: two lines pasted at the first Qty go in whole, and the Totals
// follow.
func TestSheetPasteABlock(t *testing.T) {
	tt, grid := sheetTester(t)
	sheetPaste(t, tt, "Cà phê sữa đá", "Qty", "3\t10\n4\t20")
	rows := sheetRows(grid)
	sheetWant(t, rows, 0, sQty, "3", "10", "30")
	sheetWant(t, rows, 1, sQty, "4", "20", "80")
	sheetWant(t, rows, 2, sQty, "2", "18000", "36000") // the third line is as it was
}

// Case 3: one cell that is no whole number refuses the paste, and no row
// changes; the refusal shows.
func TestSheetPasteIsRefusedWhole(t *testing.T) {
	tt, grid := sheetTester(t)
	before := sheetRows(grid)
	sheetPaste(t, tt, "Cà phê sữa đá", "Qty", "5\nabc")
	if after := sheetRows(grid); !slices.EqualFunc(before, after, slices.Equal) {
		t.Fatalf("rows changed: %q, was %q", after, before)
	}
	if !tt.HasText(qtyRefused) {
		t.Fatalf("no refusal shown; texts %q", tt.Texts())
	}
}

// Case 4.
func TestSheetPasteVietnameseText(t *testing.T) {
	tt, grid := sheetTester(t)
	sheetPaste(t, tt, "Cà phê đen", "Item", "Trà đá")
	if got := sheetRows(grid)[1][sItem]; got != "Trà đá" {
		t.Fatalf("Item reads %q, want %q", got, "Trà đá")
	}
}

// Case 5: Undo takes back a paste in one click, Redo does it again.
func TestSheetUndoAndRedoButtons(t *testing.T) {
	tt, grid := sheetTester(t)
	before := sheetRows(grid)
	sheetPaste(t, tt, "Cà phê sữa đá", "Qty", "3\t10\n4\t20")
	pasted := sheetRows(grid)
	sheetWant(t, pasted, 0, sQty, "3", "10", "30")
	sheetWant(t, pasted, 1, sQty, "4", "20", "80")
	sheetClick(t, tt, "Undo")
	if got := sheetRows(grid); !slices.EqualFunc(before, got, slices.Equal) {
		t.Fatalf("after Undo %q, want %q", got, before)
	}
	sheetClick(t, tt, "Redo")
	if got := sheetRows(grid); !slices.EqualFunc(pasted, got, slices.Equal) {
		t.Fatalf("after Redo %q, want %q", got, pasted)
	}
}

// Nothing was written: Undo and Redo change nothing.
func TestSheetUndoWithNothingToUndo(t *testing.T) {
	tt, grid := sheetTester(t)
	before := sheetRows(grid)
	sheetClick(t, tt, "Undo")
	sheetClick(t, tt, "Redo")
	if got := sheetRows(grid); !slices.EqualFunc(before, got, slices.Equal) {
		t.Fatalf("rows changed: %q, was %q", got, before)
	}
}

// Case 6: the Qty of the lines of 1 and 2 chosen and the corner dragged two
// lines down, the next two lines go on to 3 and 4.
func TestSheetFillHandle(t *testing.T) {
	tt, grid := sheetTester(t)
	first, last := sheetCell(t, tt, "Cà phê đen", "Qty"), sheetCell(t, tt, "Bạc xỉu", "Qty")
	tt.ClickAt(first.Center())
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(last.Center())
	tt.HoldModifiers(0)
	settle(tt)
	corner := ui.Point{X: last.X + last.W - 3, Y: last.Y + last.H - 3}
	end := sheetCell(t, tt, "Trà vải", "Qty").Center()
	tt.Press(corner, 0)
	tt.MoveTo(end)
	tt.Release(end)
	settle(tt)
	rows := sheetRows(grid)
	sheetWant(t, rows, 1, sQty, "1")
	sheetWant(t, rows, 2, sQty, "2")
	sheetWant(t, rows, 3, sQty, "3", "25000", "75000")
	sheetWant(t, rows, 4, sQty, "4", "28000", "112000")
	sheetWant(t, rows, 5, sQty, "3") // below the drag: as it was
}

// itemsShown returns the Items of the rows the sheet shows.
func itemsShown(grid *widget.DataGridViewWidget[order, int]) []string {
	var out []string
	for _, r := range sheetRows(grid) {
		out = append(out, r[sItem])
	}
	return out
}

// Case 7 and the bounds around it.
func TestSheetRangeFilter(t *testing.T) {
	tt, grid := sheetTester(t)
	qty := func(from, to string) []string {
		grid.SetColumnFilter("Qty", widget.ColumnFilter{From: from, To: to})
		settle(tt)
		var out []string
		for _, r := range sheetRows(grid) {
			out = append(out, r[sQty])
		}
		return out
	}
	if got, want := qty("2", "3"), []string{"2", "2", "3", "2", "3", "2"}; !slices.Equal(got, want) {
		t.Fatalf("Qty from 2 to 3 shows %q, want %q", got, want)
	}
	for _, c := range []struct {
		from, to string
		want     []string
	}{
		{"7", "", []string{"7", "8"}},
		{"", "0", []string{"0"}},
		{"0", "0", []string{"0"}},
		{"3", "2", nil},
		{"abc", "", []string{"2", "1", "2", "5", "6", "3", "4", "2", "0", "7", "3", "1", "2", "8"}}, // no value: filters nothing
		{"", "abc", []string{"2", "1", "2", "5", "6", "3", "4", "2", "0", "7", "3", "1", "2", "8"}}, // as an upper bound too: 0 would hide most
		{"", "", []string{"2", "1", "2", "5", "6", "3", "4", "2", "0", "7", "3", "1", "2", "8"}},
	} {
		if got := qty(c.from, c.to); !slices.Equal(got, c.want) {
			t.Errorf("Qty from %q to %q shows %q, want %q", c.from, c.to, got, c.want)
		}
	}
	grid.SetColumnFilter("Qty", widget.ColumnFilter{})
	grid.SetColumnFilter("Price", widget.ColumnFilter{From: "30000", To: "32000"})
	settle(tt)
	if got, want := itemsShown(grid), []string{"Trà sữa trân châu", "Sinh tố xoài"}; !slices.Equal(got, want) {
		t.Fatalf("Price from 30000 to 32000 shows %q, want %q", got, want)
	}
	grid.SetColumnFilter("Price", widget.ColumnFilter{To: "abc"}) // no value: filters nothing
	settle(tt)
	if got := len(itemsShown(grid)); got != 14 {
		t.Fatalf("Price to abc shows %d rows, want 14", got)
	}
}

// Case 8: a group's header folds its rows away and keeps its total, and
// another click brings them back.
func TestSheetGroupFolds(t *testing.T) {
	tt, grid := sheetTester(t)
	if tt.HasText("Cà phê (3)") {
		t.Fatalf("a group header shows before the toggle; texts %q", tt.Texts())
	}
	sheetClick(t, tt, "Group by category")
	for _, s := range []string{"Cà phê (3)", "Trà (4)", "Bánh (3)", "Sinh tố (4)", "78000", "Cà phê đen"} {
		if !tt.HasText(s) {
			t.Fatalf("grouped, %q is not shown; texts %q", s, tt.Texts())
		}
	}
	sheetClick(t, tt, "Cà phê (3)")
	if tt.HasText("Cà phê đen") || tt.HasText("Bạc xỉu") || tt.HasText("36000") {
		t.Fatalf("the folded rows still show; texts %q", tt.Texts())
	}
	if !tt.HasText("Cà phê (3)") || !tt.HasText("78000") || !tt.HasText("Trà vải") {
		t.Fatalf("the header, its total or another group is gone; texts %q", tt.Texts())
	}
	if got := grid.CollapsedGroups(); !slices.Equal(got, []string{"Cà phê"}) {
		t.Fatalf("folded %q, want only Cà phê", got)
	}
	sheetClick(t, tt, "Cà phê (3)")
	if !tt.HasText("Cà phê đen") || !tt.HasText("Bạc xỉu") || !tt.HasText("36000") {
		t.Fatalf("the rows are not back; texts %q", tt.Texts())
	}
	sheetClick(t, tt, "Group by category")
	if tt.HasText("Cà phê (3)") || !tt.HasText("Cà phê đen") {
		t.Fatalf("ungrouped, a header shows or a row is gone; texts %q", tt.Texts())
	}
}

// Case 9: a paste writes only the columns that edit.
func TestSheetPasteLeavesReadOnlyColumns(t *testing.T) {
	tt, grid := sheetTester(t)
	before := sheetRows(grid)
	sheetPaste(t, tt, "Cà phê sữa đá", "Total", "7")
	sheetPaste(t, tt, "Cà phê sữa đá", "ID", "99")
	if after := sheetRows(grid); !slices.EqualFunc(before, after, slices.Equal) {
		t.Fatalf("rows changed: %q, was %q", after, before)
	}
	sheetPaste(t, tt, "Cà phê sữa đá", "Price", "10\t999") // Total is not the sheet's to write
	sheetWant(t, sheetRows(grid), 0, sQty, "2", "10", "20")
}

// What the Qty and Price columns take: 0 and more.
func TestSheetValidation(t *testing.T) {
	for _, c := range []struct {
		name, col, text string
		refused         string
		want            []string // Qty, Price, Total of the first row
	}{
		{"zero Qty", "Qty", "0", "", []string{"0", "15000", "0"}},
		{"a negative Qty", "Qty", "-1", qtyRefused, nil},
		{"a fraction of Qty", "Qty", "1.5", qtyRefused, nil},
		{"an empty Qty", "Qty", "\t5", qtyRefused, nil},
		{"zero Price", "Price", "0", "", []string{"2", "0", "0"}},
		{"a decimal comma", "Price", "12,5", "", []string{"2", "12.5", "25"}},
		{"a negative Price", "Price", "-1", priceRefused, nil},
		{"a word for Price", "Price", "abc", priceRefused, nil},
		{"NaN is no Price", "Price", "NaN", priceRefused, nil},
		{"Inf is no Price", "Price", "Inf", priceRefused, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt, grid := sheetTester(t)
			before := sheetRows(grid)
			sheetPaste(t, tt, "Cà phê sữa đá", c.col, c.text)
			if c.refused != "" {
				if !tt.HasText(c.refused) {
					t.Fatalf("no %q; texts %q", c.refused, tt.Texts())
				}
				if after := sheetRows(grid); !slices.EqualFunc(before, after, slices.Equal) {
					t.Fatalf("rows changed: %q", after)
				}
				return
			}
			sheetWant(t, sheetRows(grid), 0, sQty, c.want...)
		})
	}
}

// An Item or a Category cannot be empty or blank, and a paste with one writes
// nothing.
func TestSheetRefusesAnEmptyItemOrCategory(t *testing.T) {
	for _, c := range []struct{ col, text, refused string }{
		{"Item", "\tX", "Nothing was pasted: Item cannot be empty"},
		{"Item", "   ", "Nothing was pasted: Item cannot be empty"},
		{"Category", "  ", "Nothing was pasted: Category cannot be empty"},
	} {
		t.Run(c.col, func(t *testing.T) {
			tt, grid := sheetTester(t)
			before := sheetRows(grid)
			sheetPaste(t, tt, "Cà phê sữa đá", c.col, c.text)
			if !tt.HasText(c.refused) {
				t.Fatalf("no %q; texts %q", c.refused, tt.Texts())
			}
			if after := sheetRows(grid); !slices.EqualFunc(before, after, slices.Equal) {
				t.Fatalf("rows changed: %q", after)
			}
		})
	}
}

// A paste adds no rows: what is past the last is left out.
func TestSheetPasteAddsNoRows(t *testing.T) {
	tt, grid := sheetTester(t)
	sheetPaste(t, tt, "Nước mía", "Qty", "9\n9\n9")
	rows := sheetRows(grid)
	if len(rows) != 14 {
		t.Fatalf("%d rows, want 14", len(rows))
	}
	sheetWant(t, rows, 13, sQty, "9", "10000", "90000")
}

// The Item edits in place with the keyboard, Vietnamese as typed, and an
// empty one is refused.
func TestSheetEditsAnItem(t *testing.T) {
	tt, grid := sheetTester(t)
	tt.ClickAt(sheetCell(t, tt, "Bạc xỉu", "Item").Center())
	tt.Key(0, ui.KeyF2)
	settle(tt)
	tt.Type("Cà phê muối")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if got := sheetRows(grid)[2][sItem]; got != "Cà phê muối" {
		t.Fatalf("Item reads %q", got)
	}
	tt.ClickAt(sheetCell(t, tt, "Cà phê muối", "Item").Center())
	tt.Key(0, ui.KeyF2)
	settle(tt)
	tt.Key(0, ui.KeyBackspace) // the text starts selected
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if !tt.HasText("Item cannot be empty") {
		t.Fatalf("no refusal shown; texts %q", tt.Texts())
	}
	if got := sheetRows(grid)[2][sItem]; got != "Cà phê muối" {
		t.Fatalf("Item reads %q after the refusal", got)
	}
}

// The one line that says what to try.
func TestSheetHint(t *testing.T) {
	tt, _ := sheetTester(t)
	if !tt.HasText("Try: type with Telex, paste from Excel, drag the corner to fill, Ctrl/Cmd+Z, click a group to fold") {
		t.Fatalf("no hint; texts %q", tt.Texts())
	}
}

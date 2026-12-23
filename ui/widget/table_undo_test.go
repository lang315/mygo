package widget

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// undoGrid is pasteGrid that keeps n steps of what the user wrote.
func undoGrid(t *testing.T, n int) (*ui.Tester, *DataGridViewWidget[acct, int], chan string) {
	t.Helper()
	tt, grid, ends := pasteGrid(t)
	grid.SetUndoLimit(n)
	settleTable(tt)
	return tt, grid, ends
}

// retype edits the cell showing old to text.
func retype(t *testing.T, tt *ui.Tester, old, text string) {
	t.Helper()
	click(t, tt, old)
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	tt.Type(text)
	tt.Key(0, ui.KeyEnter)
	drained(t) // the editor's end is posted
	settleTable(tt)
}

func TestUndoAndRedoAnEdit(t *testing.T) {
	tt, grid, ends := undoGrid(t, 10)
	retype(t, tt, "ann", "Ánh")
	retype(t, tt, "Ánh", "Ân")
	rowsAre(t, grid, "Ân 30", "bob 10", "cat 20")
	for range 2 {
		<-ends
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	settleTable(tt)
	rowsAre(t, grid, "Ánh 30", "bob 10", "cat 20")
	if got := <-ends; got != "1:Name" {
		t.Fatalf("OnCellEndEdit ran for %q, want the cell written back, 1:Name", got)
	}
	tt.Command("undo")
	settleTable(tt)
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
	if grid.Undo() {
		t.Fatal("Undo past the first step reports it did something")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Command("redo")
	settleTable(tt)
	rowsAre(t, grid, "Ân 30", "bob 10", "cat 20")
	if grid.Redo() {
		t.Fatal("Redo past the last step reports it did something")
	}
}

func TestUndoAPasteIsOneStep(t *testing.T) {
	tt, grid, _ := undoGrid(t, 10)
	grid.OnCellEndEdit(nil) // more ends than the channel holds
	click(t, tt, "ann")
	paste(tt, "a\t1\nb\t2\nc\t3")
	rowsAre(t, grid, "a 1", "b 2", "c 3")
	if !grid.Undo() {
		t.Fatal("Undo reports it did nothing")
	}
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
	if !grid.Redo() {
		t.Fatal("Redo reports it did nothing")
	}
	rowsAre(t, grid, "a 1", "b 2", "c 3")
}

// A cell another writer changed since, or whose row went, stays as it is.
func TestUndoLeavesWhatOthersWrote(t *testing.T) {
	tt, grid, _ := undoGrid(t, 10)
	click(t, tt, "ann")
	paste(tt, "a\nb\nc")
	grid.UpdateRow(2, func(a *acct) { a.name = "theirs" })
	grid.DeleteRows(3)
	settleTable(tt)
	if !grid.Undo() {
		t.Fatal("Undo reports it did nothing")
	}
	rowsAre(t, grid, "ann 30", "theirs 10")
}

// A step with nothing left to take back is passed over for the one before.
func TestUndoPassesAStaleStep(t *testing.T) {
	tt, grid, _ := undoGrid(t, 10)
	retype(t, tt, "ann", "A")
	retype(t, tt, "bob", "B")
	grid.UpdateRow(2, func(a *acct) { a.name = "theirs" })
	settleTable(tt)
	if !grid.Undo() {
		t.Fatal("Undo reports it did nothing")
	}
	rowsAre(t, grid, "ann 30", "theirs 10", "cat 20")
}

func TestUndoLimitAndANewStepDropsRedo(t *testing.T) {
	tt, grid, _ := undoGrid(t, 2)
	retype(t, tt, "ann", "A")
	retype(t, tt, "bob", "B")
	retype(t, tt, "cat", "C")
	for i, want := range []bool{true, true, false} {
		if got := grid.Undo(); got != want {
			t.Fatalf("Undo %d = %v, want %v with a limit of 2", i+1, got, want)
		}
	}
	rowsAre(t, grid, "A 30", "bob 10", "cat 20")
	settleTable(tt)
	retype(t, tt, "cat", "D")
	if grid.Redo() {
		t.Fatal("Redo after a new edit did something")
	}
	rowsAre(t, grid, "A 30", "bob 10", "D 20")
}

// The editor keeps its own undo, and a grid without a limit has none.
func TestUndoIsTheEditorsWhileItEdits(t *testing.T) {
	tt, grid, _ := undoGrid(t, 10)
	retype(t, tt, "ann", "A")
	click(t, tt, "bob")
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	tt.Type("x")
	tt.Key(ui.Cmd, ui.KeyZ)
	settleTable(tt)
	rowsAre(t, grid, "A 30", "bob 10", "cat 20")
	if got := grid.editDraft(); got != "bob" {
		t.Fatalf("the editor holds %q after its undo, want bob", got)
	}
	grid.CancelEdit()
	grid.SetUndoLimit(0)
	settleTable(tt)
	if grid.Undo() {
		t.Fatal("Undo did something with no limit")
	}
}

// A row locked since keeps what it holds.
func TestUndoLeavesACellThatNoLongerEdits(t *testing.T) {
	tt, grid, _ := undoGrid(t, 10)
	locked := false
	grid.EditColumn("Name", CellEditor[acct]{CanEdit: func(*acct) bool { return !locked }, Set: func(a *acct, s string) { a.name = s }})
	settleTable(tt)
	retype(t, tt, "ann", "Lan")
	mu.Lock()
	locked = true
	mu.Unlock()
	if grid.Undo() {
		t.Fatal("Undo wrote a cell that does not edit")
	}
	rowsAre(t, grid, "Lan 30", "bob 10", "cat 20")
}

// A Set that makes of the text what the cell held is no step.
func TestUndoSkipsAnEditThatChangedNothing(t *testing.T) {
	tt, grid, _ := undoGrid(t, 10)
	grid.EditColumn("Name", CellEditor[acct]{Set: func(a *acct, s string) { a.name = strings.TrimSpace(s) }})
	settleTable(tt)
	retype(t, tt, "ann", "Lan")
	retype(t, tt, "bob", "bob ")
	paste(tt, "bob  ")
	if !grid.Undo() {
		t.Fatal("Undo did nothing")
	}
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
}

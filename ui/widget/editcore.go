package widget

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// What follows is the part of in-cell editing that does not depend on the
// table's row type or key type: it is compiled once, not once for each
// DataGridViewWidget[T, K] a program uses.

// editCore is the state of an edit in progress that does not name T or K. The
// draft lives here, in the table, and never in the row or the source until the
// edit is written. Under mu.
type editCore struct {
	col              int    // the column's index in cols
	title            string // the column's title
	orig, draft      string // the text the editor started with, and the user's
	err, errDraft    string // the last refusal, shown by the editor, and the draft it refused
	fresh, selectAll bool   // the editor is to take the focus; all selected
	at               struct {
		has  bool
		x, y float32
	}
	sel     [2]int // what was selected in the editor the table last showed, which is gone
	focused bool   // the editor holds the focus
	// end and cancel commit and cancel this edit, and only this one: the table
	// makes them when the edit begins.
	end, cancel func()
	// tab moves the edit to the next editable cell (dir 1) or the previous (-1);
	// canTab says whether the table may have one, so that a Tab with nowhere to
	// go keeps moving the focus on.
	tab    func(dir int)
	canTab func(dir int) bool

	in *ui.TextInputElement // the editor, on the window's thread
}

// editorStyle puts the text of the editor where the cell's was, within its
// padding and border, over those of the cell. Its margins take back its padding
// and border, and it has no least height of a field's, so it is as high as the
// text's line under any text metrics and scale, and the row keeps its height.
// Its text is the window's, not that of the row chosen it is in, as its ground
// is.
var editorStyle = style.Of(style.Grow(1), style.MinWidth(40), style.MinHeight(0), style.Padding(3, 8), style.BorderWidth(1), style.Margin(-4, -9),
	style.Radius(4), style.TextColor(style.Palette.Text))

// build makes the editor of the cell being edited, in place of its text.
func (e *editCore) build(c *ui.Context, b *core) {
	mu.Lock()
	draft := ui.NewSignal(e.draft)
	fresh, all, at, sel, focused := e.fresh, e.selectAll, e.at, e.sel, e.focused
	e.fresh = false
	mu.Unlock()
	in := ui.TextInput(draft)
	in.Label(e.title).Style(editorStyle)
	e.in = in
	switch {
	case !fresh:
		in.SetTextSelection(sel[0], sel[1])
	case all:
		in.SetTextSelection(0, math.MaxInt)
	default:
		in.SetTextSelection(math.MaxInt, math.MaxInt)
	}
	if fresh || focused {
		in.AutoFocus()
	}
	if fresh {
		c.Announce("Editing " + e.title)
		if at.has {
			in.CaretAt(ui.Point{X: at.x, Y: at.y})
		}
	}
	gone := false
	ui.OnCleanup(func() {
		gone = true
		s, t := in.TextSelection()
		mu.Lock()
		e.sel = [2]int{s, t}
		mu.Unlock()
	})
	in.OnFocus(func(on bool) {
		if gone { // the table shows the editor anew, or not: the edit goes on
			return
		}
		mu.Lock()
		e.focused = on
		mu.Unlock()
		if !on {
			// The focus went elsewhere: what was typed is written, or, when
			// Validate refuses it, the edit stays open with its error and the
			// focus stays where the user put it.
			Post(e.end)
		}
	})
	in.OnChange(func() {
		mu.Lock()
		e.draft = draft.Peek()
		refused := e.err != "" && e.draft != e.errDraft // typing again takes the refusal away
		if refused {
			e.err = ""
		}
		mu.Unlock()
		if refused {
			b.change(func() {})
		}
	})
	in.OnSubmit(func() { Post(e.end) })
	in.OnTextKey(func(k ui.TextKey) bool {
		dir := 1
		switch {
		case k.Key == ui.KeyEscape && k.Mods == 0:
			Post(e.cancel)
			return true
		case k.Key != ui.KeyTab || k.Mods&^ui.Shift != 0:
			return false
		case k.Mods == ui.Shift:
			dir = -1
		}
		if !e.canTab(dir) {
			return false
		}
		Post(func() { e.tab(dir) })
		return true
	})
	// The message shows under the cell, text only: the editor keeps the focus.
	// The input says it to assistive technology.
	err := ui.NewMemo(read(b, func() string { return e.err }))
	in.Error(err)
	ui.Show(func() bool { return err.Get() != "" }, func() {
		ui.AttachTo(in.Element, ui.Placement{Offset: 4}, func(panel ui.Element) {
			panel.KeepFocus().Style(style.Padding(4, 8), style.Radius(4), style.Background(style.Palette.Background),
				style.BorderWidth(1), style.BorderColor(style.Palette.Danger))
			ui.Text(err).Style(style.TextColor(style.Palette.Danger))
		})
	})
}

// commitKind says what a commit did.
type commitKind int

const (
	committedNothing  commitKind = iota // nothing to write: the edit closes
	committedRefused                    // Validate refused: the edit stays open
	committedWrote                      // Set wrote the draft
	committedPanicked                   // Validate or Set panicked: the edit closes
)

// commitOutcome is the result of commitCore.
type commitOutcome struct {
	kind  commitKind
	err   error    // the refusal
	panic reported // what Validate or Set panicked with
}

// reported is a panic of a column function, for OnPanic.
type reported struct {
	v     any
	stack []byte
}

// postReports hands recovered panics to OnPanic, on the event goroutine.
func postReports(ps []reported) {
	for _, p := range ps {
		Post(func() { report(p.v, p.stack) })
	}
}

// commitCore decides a commit of the draft of e. rowThere says the row still
// is; validate (nil for none) and write run the column's functions, under the
// lock. A draft equal to the text the editor started with writes nothing, so
// that Enter without typing does not overwrite a change another goroutine made
// meanwhile.
func commitCore(e *editCore, rowThere bool, validate func(draft string) error, write func(draft string)) commitOutcome {
	if e.draft == e.orig || !rowThere {
		return commitOutcome{}
	}
	if validate != nil {
		var refusal error
		if v, stack, panicked := runColumnFn(func() { refusal = validate(e.draft) }); panicked {
			return commitOutcome{kind: committedPanicked, panic: reported{v, stack}}
		}
		if refusal != nil {
			e.err, e.errDraft = refusal.Error(), e.draft
			return commitOutcome{kind: committedRefused, err: refusal}
		}
	}
	if v, stack, panicked := runColumnFn(func() { write(e.draft) }); panicked {
		return commitOutcome{kind: committedPanicked, panic: reported{v, stack}}
	}
	return commitOutcome{kind: committedWrote}
}

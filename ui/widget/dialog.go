package widget

// Dialog is a window over another, its parent, which it blocks while it
// is open: a sheet on the parent on macOS, a modal window on Linux (which
// blocks every window of the app) and Windows. Make it with NewDialog and
// show it with Run; embed *Dialog in a type of your own for a dialog that
// returns a value, as gota's dialogs do. Escape closes it as its close
// button does.
type Dialog struct {
	*Form
	title, subtitle *LabelWidget
	onBeforeRun     func()
	ran             bool // a Run returned: the next one is a new show
}

// NewDialog makes a dialog over parent (nil for none) titled title, with
// subtitle under it ("" for none), showing content in a window width by
// height DIPs, title bar included. A macOS sheet has none: it shows that
// much shorter, and the title is drawn in the dialog.
//
// A height of 0 fits the dialog to its content, as WinForms' AutoSize
// (GrowAndShrink) does at show: Run measures the content laid out at width,
// and the page area has that height (the title bar is more), no higher than
// the screen's work area less a margin, where the content scrolls. A width
// of 0 is the window's default, 800. The size is taken when the dialog
// shows: changes of the content later do not resize it, and SetSize wins.
// A list in the content counts eight rows. To open a dialog
// from a dialog, pass the outer one's Form as parent.
// fitRows is how many rows of a list count in the height of a dialog fitted
// to its content (NewDialog's height 0), as the fork's ui counted in its
// measure: ui 1.0's counts them all.
const fitRows = 8

func NewDialog(parent *Form, title, subtitle string, width, height int, content Control) *Dialog {
	d := &Dialog{
		Form:     NewForm(title, width, height),
		title:    Label(title),
		subtitle: Label(subtitle).Muted().SetVisible(subtitle != ""),
	}
	d.title.role = &titleText
	d.parent, d.dialog, d.fit = parent, true, height == 0
	d.SetContent(VBox(8).Add(d.title, d.subtitle).Pack(content, true, true).Padding(4))
	return d
}

// Parent returns the form the dialog was made over (NewDialog's parent),
// nil for none. It stays the same after the dialog closes, so a handler
// can show a toast on that form once Run returns.
func (d *Dialog) Parent() *Form { return d.parent } // set by NewDialog alone: no lock

// SetTitle changes the title, in the window's title bar and in the dialog.
func (d *Dialog) SetTitle(s string) *Dialog {
	d.title.SetText(s)
	d.Form.SetTitle(s)
	return d
}

// SetSubtitle changes the line under the title; "" hides it.
func (d *Dialog) SetSubtitle(s string) *Dialog {
	d.subtitle.SetText(s).SetVisible(s != "")
	return d
}

// OnBeforeRun runs fn in Run, before the dialog shows.
func (d *Dialog) OnBeforeRun(fn func()) *Dialog { d.change(func() { d.onBeforeRun = fn }); return d }

// SetDeletable lets the user close the dialog with the window's close
// button or keys, or not. Close and the parent closing close it anyway.
func (d *Dialog) SetDeletable(on bool) *Dialog { d.change(func() { d.deletable = on }); return d }

// SetResizable lets the user resize the dialog, or not.
func (d *Dialog) SetResizable(on bool) *Dialog { d.Form.SetResizable(on); return d }

// SetMinimumSize limits how small the user can resize the dialog (see
// Form.SetMinimumSize).
func (d *Dialog) SetMinimumSize(width, height int) *Dialog {
	d.Form.SetMinimumSize(width, height)
	return d
}

// Run shows the dialog and returns when it closes: by Close, by the user,
// or with its parent. In a handler it runs the other handlers meanwhile,
// as gtk_dialog_run runs the main loop, so the dialog's buttons work; on
// another goroutine it waits; on the main thread it panics. A Close before
// the dialog first shows, or in OnBeforeRun, makes that Run return at once
// without showing the dialog, with a window as with a DialogTester. The
// OnFocusOut of the control with the keyboard focus runs as it closes, and
// Run returns once it ran: in a handler, Run runs what was queued before
// it; on another goroutine, Run waits for the event goroutine to run it.
func (d *Dialog) Run() {
	notMain("Dialog.Run")
	var before func()
	locked(func() {
		if (d.ran || d.done != nil) && !d.showing { // a Run after a Run, or a Show, is a new show
			d.closing, d.ran = false, false
			if d.headless != nil { // a DialogTester's, whose view is made anew
				d.headless = make(chan struct{})
				d.shows++
				d.changed()
			}
		}
		before = d.onBeforeRun
	})
	if before != nil {
		before()
	}
	mu.Lock()
	done := d.headless
	mu.Unlock()
	if done == nil { // a DialogTester has none, and shows no window
		if d.show(true) {
			mu.Lock()
			done = d.done
			mu.Unlock()
		}
	}
	if done != nil {
		block("Dialog.Run", done)
	}
	mu.Lock()
	d.ran = true
	out := d.focusOut
	d.focusOut = nil
	mu.Unlock()
	if out != nil { // the last focus-out a frame or the close posted runs first (not SetVisible's)
		block("Dialog.Run", out)
	}
}

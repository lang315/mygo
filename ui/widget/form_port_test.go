package widget

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// field is a text field with no family of its own: what a TextBox does in a
// form's tests, until it is ported.
func field(value string) *CustomWidget {
	text := ui.NewSignal(value)
	return Custom(func(*ui.Context) ui.Element { return ui.TextInput(text).Element })
}

func TestFormKeysFromATextField(t *testing.T) {
	ok, cancel, saved := 0, 0, 0
	okBtn := Button("OK").OnClick(func() { ok++ })
	cancelBtn := Button("Cancel").OnClick(func() { cancel++ })
	panel := VBox(4).Add(okBtn)
	f := keysForm(VBox(4).Add(field(""), panel, cancelBtn)).SetAcceptButton(okBtn).SetCancelButton(cancelBtn).
		Shortcut(ui.Ctrl, ui.KeyS, func() { saved++ })
	tt := TestForm(t, f)
	in := tt.Find(ByRole(ui.RoleTextField))
	in.Type("x").Key(0, ui.KeyEnter).Key(0, ui.KeyEscape).Key(ui.Ctrl, ui.KeyS)
	if ok != 1 || cancel != 1 || saved != 1 {
		t.Fatalf("OK %d, Cancel %d, Ctrl+S %d: want 1 each", ok, cancel, saved)
	}
	tt.Find(ByLabel("OK")).Key(0, ui.KeyEnter)
	if ok != 2 {
		t.Fatalf("Enter on OK itself clicked it %d times", ok-1)
	}
	none := func(when string, change func()) {
		t.Helper()
		change()
		tt.Settle()
		in.Focus().Key(0, ui.KeyEnter)
		if ok != 2 {
			t.Fatalf("%s: Enter clicked OK", when)
		}
	}
	none("disabled", func() { okBtn.SetDisabled(true) })
	none("hidden", func() { okBtn.SetDisabled(false).SetVisible(false) })
	none("in a hidden panel", func() { okBtn.SetVisible(true); panel.SetVisible(false) })
	none("in a disabled panel", func() { panel.SetVisible(true).SetDisabled(true) })
	none("another form's", func() {
		panel.SetDisabled(false)
		other := Button("Elsewhere").OnClick(func() { ok++ })
		TestForm(t, keysForm(other))
		f.SetAcceptButton(other)
	})
	none("cleared", func() { f.SetAcceptButton(nil) })
	none("with a Shortcut of its own", func() { f.SetAcceptButton(okBtn).Shortcut(0, ui.KeyEnter, func() { saved++ }) })
	if saved != 2 {
		t.Fatalf("the form's Enter ran %d times, want once", saved-1)
	}
}

func TestCancelButtonAndTheDialogsEscape(t *testing.T) {
	for _, c := range []struct {
		name    string
		cancel  *ButtonWidget
		want    bool // Escape closes the dialog
		asked   int
		clicked int
	}{
		{"a handler that does nothing", Button("Cancel"), false, 0, 0},
		{"disabled", Button("Cancel").SetDisabled(true), true, 1, 0},
		{"none", nil, true, 1, 0},
	} {
		asked := 0
		box := VBox(4).Add(field(""))
		if c.cancel != nil {
			box.Add(c.cancel)
		}
		d := NewDialog(nil, "D", "", 300, 200, box)
		d.OnClose(func() bool { asked++; return true })
		d.SetCancelButton(c.cancel)
		dt := TestDialog(t, d)
		dt.Find(ByRole(ui.RoleTextField)).Focus()
		dt.Escape()
		flushEvents(t)
		if dt.Closed() != c.want || asked != c.asked {
			t.Errorf("%s: closed %v after asking %d times, want %v and %d", c.name, dt.Closed(), asked, c.want, c.asked)
		}
	}
}

// The OnFocusOut of the control with the focus runs as the dialog closes,
// before Run returns, once; a show without the focus in it tells nothing.
func TestClosingADialogTellsTheControlWithTheFocus(t *testing.T) {
	for _, headless := range []bool{false, true} {
		for _, byUser := range []bool{false, true} {
			t.Run(fmt.Sprintf("headless %v, by the user %v", headless, byUser), func(t *testing.T) {
				title := fmt.Sprintf("Leaves %v %v", headless, byUser)
				var outs []string // on the event goroutine, read once Run returned
				in, other := field(""), field("")
				in.OnFocusOut(func() { outs = append(outs, "in") })
				other.OnFocusOut(func() { outs = append(outs, "other") })
				d := NewDialog(nil, title, "", 300, 200, VBox(4).Add(in, other))
				var dt *DialogTester
				if headless {
					dt = TestDialog(t, d)
				}
				run := func(focus bool) []string {
					t.Helper()
					if focus {
						in.Focus()
					}
					ran := runAsync(func() []string { d.Run(); return slices.Clone(outs) })
					if headless {
						wait.Until(t, "the Run to show", func() bool { return !dt.Closed() })
						dt.Settle()
					} else {
						fw := waitFake(t, title)
						frame(fw)
						frame(fw)
					}
					switch {
					case !byUser:
						d.Close()
					case headless:
						dt.Escape()
					default:
						fw := waitFake(t, title)
						mygo.RunOnMain(func() { fw.UserClose() })
					}
					return received(t, ran)
				}
				if got := run(true); !slices.Equal(got, []string{"in"}) {
					t.Fatalf("focus-outs when Run returned: %q, want [in]", got)
				}
				if headless {
					return // the view is the same, with the focus where it was
				}
				if got := run(false); len(got) != 1 {
					t.Fatalf("focus-outs after a show without the focus: %q, want only the first", got)
				}
			})
		}
	}
}

// The focus going from one control to another tells the first, and the close
// the one that has it, which may have nothing to be told.
func TestClosingADialogTellsTheControlFocusedLast(t *testing.T) {
	for _, last := range []bool{true, false} {
		var outs []string
		a, b, other := field(""), field(""), field("")
		a.OnFocusOut(func() { outs = append(outs, "a") })
		b.OnFocusOut(func() { outs = append(outs, "b") })
		d := NewDialog(nil, "Last", "", 300, 200, VBox(4).Add(a, b, other))
		dt := TestDialog(t, d)
		ran := runAsync(func() []string { d.Run(); return slices.Clone(outs) })
		for _, w := range []*CustomWidget{a, b, a, b} {
			w.Focus()
			dt.Settle()
		}
		if !last {
			other.Focus()
			dt.Settle()
		}
		d.Close()
		if got := received(t, ran); !slices.Equal(got, []string{"a", "b", "a", "b"}) {
			t.Fatalf("closed on b %v: focus-outs %q, want a, b, a, b", last, got)
		}
	}
}

// Measuring a dialog's content tells nothing, posts nothing, and leaves the
// requests made before to the window.
func TestAMeasureTakesNothingFromTheWindow(t *testing.T) {
	var outs atomic.Int32
	in := field("").Focus()
	in.OnFocusOut(func() { outs.Add(1) })
	d := NewDialog(nil, "Measured", "", 400, 0, VBox(4).Add(Label("x"), in))
	before := postCount()
	opts := mygo.WindowOptions{Width: 400}
	d.fitWindow(&opts)
	if n := postCount() - before; n != 0 || opts.Height == 0 {
		t.Errorf("the measure posted %d times, height %d", n, opts.Height)
	}
	d.Show()
	t.Cleanup(d.Close)
	fw := waitFake(t, "Measured")
	frame(fw)
	frame(fw)
	<-posted()
	if st := fw.FakeSurface().TextInputState(); !st.Active || outs.Load() != 0 {
		t.Errorf("the field has the focus: %v, after %d focus-outs; want it, after none", st.Active, outs.Load())
	}
}

// What a control kept for its window outlives a measure of the form, which
// keeps nothing of its own.
func TestAMeasureLeavesWhatAControlKept(t *testing.T) {
	got, built := []any{}, 0
	var w *CustomWidget
	w = Custom(func(*ui.Context) ui.Element {
		built++
		n := built
		keep(w, "state", func() any { return n }, func(v any) { got = append(got, v) })
		return ui.Text("x")
	})
	f := NewForm("Kept", 400, 300).SetContent(w)
	tt := TestForm(t, f)
	f.SetContent(Label("other"))
	tt.Settle()
	f.SetContent(w)
	f.measureFit(400, nil) // builds it a second time
	tt.Settle()
	if built != 3 || !slices.Equal(got, []any{1}) {
		t.Errorf("after %d builds it got %v, want what the first kept", built, got)
	}
}

func TestMnemonicsOfLabelsAndButtons(t *testing.T) {
	withMac(t, false)
	clicks := 0
	off := Button("off").SetDisabled(true)
	first, second := Button("first"), Button("second")
	label := Label("&Name").SetUseMnemonic(true)
	box := VBox(4).Add(label, Label("plain"), off, first, Label("&Number").SetUseMnemonic(true), HBox(0).Add(second),
		Button("&Go").OnClick(func() { clicks++ }))
	tt := TestForm(t, NewForm("m", 400, 300).SetContent(box))
	focused := func(want string) {
		t.Helper()
		if !tt.Find(ByLabel(want)).Focused() {
			t.Errorf("%q does not have the focus", want)
		}
	}
	altN(tt)
	focused("first") // past the label and the disabled button
	altN(tt)
	focused("second")
	altN(tt)
	focused("first") // round
	label.SetText("&Other")
	tt.Settle()
	altN(tt)
	focused("second") // the one label left with the key
	tt.Key(ui.Alt, ui.KeyG)
	tt.Settle()
	if clicks != 1 {
		t.Errorf("Alt+G clicked %d times", clicks)
	}
	gone := func(what string, change func()) {
		t.Helper()
		change()
		second.Focus()
		tt.Settle()
		tt.Key(ui.Alt, ui.KeyO)
		tt.Settle()
		if !tt.Find(ByLabel("second")).Focused() {
			t.Errorf("a label that is %s answered its key", what)
		}
	}
	gone("hidden", func() { label.SetVisible(false) })
	gone("disabled", func() { label.SetVisible(true).SetDisabled(true) })
	gone("removed", func() { label.SetDisabled(false); box.Remove(label) })
}

// The letter is underlined while Alt is held, in a form's window alone.
func TestMnemonicsAreUnderlinedWhileAltIsHeld(t *testing.T) {
	withMac(t, false)
	for _, inForm := range []bool{false, true} {
		content := VBox(4).Add(Button("&Save"), Label("&Name").SetUseMnemonic(true))
		tt := NewTester(t, content, 300, 200)
		if inForm {
			tt = TestForm(t, NewForm("m", 300, 200).SetContent(content))
		}
		plain := tt.Image()
		tt.CodeDown(ui.Alt, ui.CodeAltLeft)
		tt.Frame()
		if !tt.Has(ByLabel("Save")) || !tt.Has(ByLabel("Name")) {
			t.Fatalf("texts %q", tt.Texts())
		}
		if changed := !slices.Equal(plain.Pix, tt.Image().Pix); changed != inForm {
			t.Errorf("in a form %v: Alt changed the picture: %v", inForm, changed)
		}
		tt.CodeUp(0, ui.CodeAltLeft)
		tt.Frame()
		if !slices.Equal(plain.Pix, tt.Image().Pix) {
			t.Errorf("in a form %v: the line stays once Alt is up", inForm)
		}
	}
}

// Each message is announced, the same one again too.
func TestAFormAnnounces(t *testing.T) {
	f := NewForm("Says", 300, 200).SetContent(Label("x"))
	tt := TestForm(t, f)
	for i := range 2 {
		f.change(func() { f.announce = "Name is required" })
		tt.Frame()
		if got := tt.Announcements(); len(got) != 1 {
			t.Fatalf("message %d: announced %q, want it once", i+1, got)
		}
		f.SetTitle(fmt.Sprint("title ", i))
		tt.Frame()
		if got := tt.Announcements(); len(got) != 0 {
			t.Fatalf("a change of the form announced %q again", got)
		}
	}
}

// The form's parts come and go around content that stays as it is.
func TestFormPartsChangeAroundTheContent(t *testing.T) {
	builds := 0
	body := Custom(func(*ui.Context) ui.Element { builds++; return ui.Text("body") })
	f := NewForm("Parts", 400, 300).SetContent(body)
	tt := TestForm(t, f)
	y := find(t, tt.Tester, "body").Y
	h := f.UseHeaderBar("")
	tt.Settle()
	if got := find(t, tt.Tester, "body").Y; got <= y {
		t.Fatalf("the content at %v with a header bar, %v without", got, y)
	}
	find(t, tt.Tester, "Parts")
	f.SetTitle("Renamed")
	h.SetSubtitle("sub")
	tt.Settle()
	find(t, tt.Tester, "Renamed")
	find(t, tt.Tester, "sub")
	if builds != 1 {
		t.Errorf("the content was built %d times, want once", builds)
	}
	f.SetContent(nil)
	tt.Settle()
	if tt.HasText("body") {
		t.Error("SetContent(nil) left the content")
	}
}

func TestAPanicInAFormsChangeLeavesTheLockFree(t *testing.T) {
	func() {
		defer func() { recover() }()
		NewForm("t", 10, 10).change(func() { panic("in change") })
	}()
	unlocked(t)
}

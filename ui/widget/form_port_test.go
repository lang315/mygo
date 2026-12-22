package widget

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// field is a text field with no family of its own: what a TextBox does in a
// form's tests, until it is ported.
func field(value string) *CustomWidget {
	text := ui.NewSignal(value)
	return Custom(func(*ui.Context) ui.Element { return ui.TextInput(text).Element })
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

package widget

// The findings of review 3j, each as decided.

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Enter in a NumericUpDown or an editable ComboBox on a wizard's page is
// Next, before the form's accept button, as in a TextBox.
func TestWizardEnterInSpinAndEditableCombo(t *testing.T) {
	for _, e := range []struct {
		name string
		mk   func() Control
	}{
		{"NumericUpDown", func() Control { return NumericUpDown(0, 10, 1) }},
		{"ComboEditable", func() Control { return ComboBox(Option{"a", "Alpha"}).Editable() }},
	} {
		for _, accept := range []bool{true, false} {
			var oks yCount
			ok := Button("OK").OnClick(oks.fn())
			w := Wizard().AddStep("One", VBox(4).Add(Button("before"), e.mk())).AddStep("Two", Label("two"))
			f := NewForm("wz", 600, 400)
			f.SetContent(VBox(8).Pack(w, true, true).Add(ok))
			if accept {
				f.SetAcceptButton(ok)
			}
			tt := TestForm(t, f)
			tt.Settle()
			tt.Find(ByLabel("before")).Focus()
			tt.Settle()
			zKey(tt, 0, ui.KeyTab)
			zKey(tt, 0, ui.KeyEnter)
			if n := oks.take(); w.Step() != 1 || n != 0 {
				t.Errorf("%s, accept button %v: Enter gives step %d and %d OK clicks, want step 1 and none", e.name, accept, w.Step(), n)
			}
		}
	}
}

// The SuperTip describes the field of a composite control, which assistive
// technology reads, as SetTooltip's text does.
func TestSuperTipDescribesTheField(t *testing.T) {
	for _, e := range []struct {
		name string
		mk   func() Control
	}{
		{"ComboEditable", func() Control { return ComboBox(Option{"a", "Alpha"}).Editable() }},
		{"ButtonEdit", func() Control { return ButtonEdit() }},
		{"CalcEdit", func() Control { return CalcEdit() }},
		{"TimeSpanEdit", func() Control { return TimeSpanEdit() }},
	} {
		for _, super := range []bool{true, false} {
			c := e.mk()
			want := "Rich. Body"
			if super {
				c.base().change(func() { c.base().setSuperTip(SuperTip{Title: "Rich", Body: "Body"}) })
			} else {
				want = "Plain"
				c.base().change(func() { c.base().tooltip = want })
			}
			tt := zTester(t, VBox(4).Add(c), 500, 200)
			found := false
			for _, a := range tt.AccessAll() {
				if a.Focusable && a.Description == want {
					found = true
				}
			}
			if !found {
				t.Errorf("%s, SuperTip %v: no focusable node is described %q", e.name, super, want)
			}
		}
	}
}

// jSlide lets a panel finish sliding in.
func jSlide(tt *Tester) { tt.Settle(); tt.Advance(time.Second); tt.Settle() }

// jClick clicks the middle of a node with the pointer.
func jClick(tt *Tester, n *Node) {
	x, y := zCenter(n.Bounds())
	tt.ClickAt(ui.Point{X: x, Y: y})
	tt.Frame()
	tt.Settle()
}

// A button its own click disables gives the focus to the next tab stop, as
// WinForms does: Previous clicked back to the first step, and a plain button
// that disables itself.
func TestDisabledByItsClickFocusesTheNextTabStop(t *testing.T) {
	w := Wizard().AddStep("One", Label("a")).AddStep("Two", Label("b"))
	tt := zTester(t, w, 600, 400)
	wizButton(tt, "Next").Click()
	tt.Settle()
	jClick(tt, wizButton(tt, "Previous"))
	if got := zFocused(tt); w.Step() != 0 || got != `button "Next"` {
		t.Errorf("Previous clicked to the first step: step %d, focus %s; want 0 and Next", w.Step(), got)
	}
	var b *ButtonWidget
	b = Button("Self").OnClick(func() { b.SetDisabled(true) })
	tt2 := zTester(t, VBox(4).Add(Button("Before"), b, Button("Other")), 300, 200)
	jClick(tt2, tt2.Find(ByLabel("Self")))
	if got := zFocused(tt2); got != `button "Other"` {
		t.Errorf("a button that disables itself as it is clicked: focus %s, want Other", got)
	}
	// A box disabled from another goroutine with the focus inside: the focus
	// goes past it.
	box := VBox(4).Add(TextBox().SetAccessibleName("in"))
	tt3 := zTester(t, VBox(4).Add(Button("Before"), box, Button("Past")), 300, 200)
	tt3.Find(ByLabel("in")).Focus()
	tt3.Settle()
	zGo(func() { box.SetDisabled(true) })
	tt3.Settle()
	if got := zFocused(tt3); got != `button "Past"` {
		t.Errorf("a box disabled with the focus inside: focus %s, want Past", got)
	}
}

// The panel takes the focus as it shows: opened while the flyout was
// hidden, then shown; ShowPopup again while open.
func TestFlyoutTakesTheFocusAsItShows(t *testing.T) {
	owner := VBox(8).Add(TextBox().SetAccessibleName("ownerField")).SetSize(400, 250)
	f := FlyoutPanel(owner, VBox(4).Add(Button("Inside"), Button("Inside2")))
	tt := zTester(t, VBox(8).Add(f), 600, 450)
	tt.Find(ByLabel("ownerField")).Focus()
	tt.Settle()
	f.SetVisible(false)
	tt.Settle()
	f.ShowPopup()
	tt.Settle()
	f.SetVisible(true)
	jSlide(tt)
	if got := zFocused(tt); got != `group ""` {
		t.Errorf("opened while hidden, then shown: focus %s, want the panel (group)", got)
	}
	tt.Find(ByLabel("Inside2")).Focus()
	tt.Settle()
	f.ShowPopup()
	tt.Settle()
	if got := zFocused(tt); got != `group ""` {
		t.Errorf("ShowPopup while open: focus %s, want the panel (group)", got)
	}
}

// Tab from the panel's last control goes to the owner under it before what
// follows the flyout: the panel comes first in the order.
func TestFlyoutTabOrder(t *testing.T) {
	owner := VBox(8).Add(TextBox().SetAccessibleName("ownerField")).SetSize(400, 250)
	f := FlyoutPanel(owner, VBox(4).Add(Button("Inside")))
	tt := zTester(t, VBox(8).Add(f, Button("After")), 600, 450)
	f.ShowPopup()
	jSlide(tt)
	zKey(tt, 0, ui.KeyTab) // the panel to Inside
	zKey(tt, 0, ui.KeyTab)
	if got := zFocused(tt); got != `text field "ownerField"` {
		t.Errorf("Tab after the panel's last control: focus %s, want the owner's field", got)
	}
	zKey(tt, 0, ui.KeyTab)
	if got := zFocused(tt); got != `button "After"` {
		t.Errorf("Tab after the owner's field: focus %s, want After", got)
	}
	zKey(tt, ui.Shift, ui.KeyTab)
	zKey(tt, ui.Shift, ui.KeyTab)
	if got := zFocused(tt); got != `button "Inside"` {
		t.Errorf("Shift+Tab from After, twice: focus %s, want Inside", got)
	}
	// The panel paints over the owner and takes its clicks.
	var clicks yCount
	g := FlyoutPanel(VBox(8).Add(Button("Under")).SetSize(400, 250), VBox(4).Add(Button("Over").OnClick(clicks.fn())))
	tt2 := zTester(t, g, 600, 450)
	g.ShowPopup()
	jSlide(tt2)
	jClick(tt2, tt2.Find(ByLabel("Over")))
	if n := clicks.take(); n != 1 || zFocused(tt2) != `button "Over"` {
		t.Errorf("a click on the panel's button: %d clicks, focus %s", n, zFocused(tt2))
	}
}

// A disabled control neither drags nor takes drops: a disabled target sees
// no hover and no drop, and a disabled source does not drag.
func TestDisabledControlsNeitherDragNorTakeDrops(t *testing.T) {
	l := &evlog{}
	src := Label("src").DragSource("p")
	dst := Button("dst").SetDisabled(true)
	OnDrop(dst, func(v string) { l.add("drop %s", v) })
	OnDragOver(dst, func(over bool, v string) { l.add("over %v", over) })
	tt := NewTester(t, VBox(40).Add(src, dst), 300, 300)
	dragTo(tt, tt.Find(ByLabel("src")), tt.Find(ByLabel("dst")))
	if got := l.get(); len(got) != 0 {
		t.Errorf("a disabled target: events %q, want none", got)
	}
	l2 := &evlog{}
	s2 := Button("src2").DragSource("p").SetDisabled(true)
	d2 := Label("dst2").Padding(8)
	OnDrop(d2, func(v string) { l2.add("drop %s", v) })
	tt2 := NewTester(t, VBox(40).Add(s2, d2), 300, 300)
	dragTo(tt2, tt2.Find(ByLabel("src2")), tt2.Find(ByLabel("dst2")))
	if got := l2.get(); len(got) != 0 {
		t.Errorf("a disabled source: events %q, want none", got)
	}
}

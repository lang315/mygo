package widget

// The findings of review 3i, each as the fork has it.

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// yCount counts the calls of a handler.
type yCount struct{ n atomic.Int32 }

func (c *yCount) fn() func()  { return func() { c.n.Add(1) } }
func (c *yCount) take() int32 { return c.n.Swap(0) }

// yJan is the day of the cases: January 14, 2026, 14:30.
var yJan = time.Date(2026, 1, 14, 14, 30, 0, 0, time.UTC)

// A setter that leaves the open state as it is (ClosePopup while closed,
// ShowPopup while open) does not make the user's next open or close lost.
func TestNoopPopupSetterKeepsUserChanges(t *testing.T) {
	t.Run("PopupEdit ClosePopup while closed", func(t *testing.T) {
		var closed yCount
		p := PopupEdit(CheckBox("Inside")).SetText("P").OnClosed(closed.fn())
		tt := zTester(t, VBox(4).Add(p, Button("after")), 500, 400)
		tt.Find(ByLabel("P")).Focus()
		tt.Settle()
		p.ClosePopup()
		tt.Settle()
		zKey(tt, 0, ui.KeyEnter)
		if !p.IsOpen() {
			t.Errorf("Enter opened it, IsOpen %v", p.IsOpen())
		}
		zKey(tt, 0, ui.KeyEscape)
		if p.IsOpen() || closed.take() != 1 {
			t.Errorf("Escape: IsOpen %v, OnClosed not run once", p.IsOpen())
		}
	})
	t.Run("PopupEdit ShowPopup while open", func(t *testing.T) {
		var closed yCount
		p := PopupEdit(CheckBox("Inside")).SetText("P").OnClosed(closed.fn())
		tt := zTester(t, VBox(4).Add(p, Button("after")), 500, 400)
		tt.Find(ByLabel("P")).Focus()
		tt.Settle()
		zKey(tt, 0, ui.KeyEnter)
		p.ShowPopup()
		tt.Settle()
		zKey(tt, 0, ui.KeyEscape)
		if p.IsOpen() || closed.take() != 1 {
			t.Errorf("Escape: IsOpen %v, OnClosed not run once", p.IsOpen())
		}
	})
	t.Run("CalcEdit ClosePopup while closed", func(t *testing.T) {
		var n yCount
		e := CalcEdit().SetValue(5).OnChange(n.fn())
		tt := zTester(t, VBox(4).Add(e, Button("after")), 500, 400)
		tt.Find(ByRole(ui.RoleTextField)).Focus()
		tt.Settle()
		e.ClosePopup()
		tt.Settle()
		zKey(tt, ui.Alt, ui.KeyDown)
		tt.Tester.Type("+1=")
		tt.Settle()
		if e.Value() != 6 || n.take() != 1 || tt.Has(ByLabel("÷")) {
			t.Errorf("Alt+Down +1= gave %v, open %v; want 6, closed", e.Value(), tt.Has(ByLabel("÷")))
		}
	})
	// searchDrop (LookUpEdit's search panel, FontEdit) keeps its open state
	// in the same mirror: what the user opened stays open across a move.
	t.Run("LookUpEdit search", func(t *testing.T) {
		l := searchLookUp()
		from, to := VBox(0).Add(Label("first"), l), HBox(0).Add(Button("other"))
		tt := NewTester(t, VBox(0).Add(from, to), 400, 400)
		tt.Settle()
		l.SetSearchPanel(false) // closed already: the open state stays
		l.SetSearchPanel(true)
		tt.Settle()
		lookField(tt).Click()
		from.Remove(l)
		to.Add(l)
		tt.Settle()
		if !lookOpen(tt) {
			t.Error("the drop-down the user opened closed with a move")
		}
	})
	t.Run("FontEdit", func(t *testing.T) {
		f := newFontEdit(fontFamilies)
		from, to := VBox(0).Add(Label("first"), f), HBox(0).Add(Button("other"))
		tt := NewTester(t, VBox(0).Add(from, to), 400, 500)
		tt.Settle()
		f.SetVisible(false) // closed already: the open state stays
		f.SetVisible(true)
		tt.Settle()
		fontField(tt).Click()
		from.Remove(f)
		to.Add(f)
		tt.Settle()
		if !tt.Has(ByRole(ui.RoleList)) {
			t.Error("the drop-down the user opened closed with a move")
		}
	})
}

// After a button showed the next month, the keys move in the month shown,
// from the chosen day's number: Right goes to February 15, Home February 1,
// PageDown March 14; Shift+PageDown does nothing. Enter is the focused
// button's, which it presses again (ui's clicksInside), choosing no day.
func TestMonthCalendarKeysAfterPagingStayInTheMonthShown(t *testing.T) {
	for _, c := range []struct {
		name string
		mods ui.Modifiers
		k    ui.Key
		want string
	}{
		{"Right", 0, ui.KeyRight, "2026-02-15"},
		{"Enter", 0, ui.KeyEnter, "2026-01-14"},
		{"Home", 0, ui.KeyHome, "2026-02-01"},
		{"PageDown", 0, ui.KeyPageDown, "2026-03-14"},
		{"Shift+PageDown", ui.Shift, ui.KeyPageDown, "2026-01-14"},
	} {
		m := MonthCalendar().SetValue(yJan)
		tt := zTester(t, VBox(4).Add(m), 500, 400)
		tt.Find(ByLabel("January 14, 2026")).Click()
		tt.Settle()
		tt.Find(ByLabel("Next month")).Click()
		tt.Settle()
		zKey(tt, c.mods, c.k)
		if got := m.Value().Format("2006-01-02"); got != c.want {
			t.Errorf("Next month, then %s: %s, want %s", c.name, got, c.want)
		}
		if c.k == ui.KeyEnter && !tt.HasText("March 2026") {
			t.Errorf("Next month, then Enter: the calendar shows %q, want March 2026", tt.Texts())
		}
	}
}

// yNode returns the first access node of role r.
func yNode(t *testing.T, tt *Tester, r ui.AccessRole) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == r {
			return a
		}
	}
	t.Fatalf("no node of role %v", r)
	return ui.AccessInfo{}
}

// With Wrap, Home goes to the first item and End to the last.
func TestDomainUpDownWrapHomeEnd(t *testing.T) {
	d := DomainUpDown("a", "b", "c", "d").SetWrap(true).SetSelectedIndex(1)
	tt := zTester(t, VBox(4).Add(d), 400, 200)
	s := tt.Find(ByRole(ui.RoleStepper))
	s.Focus()
	tt.Settle()
	s.Key(0, ui.KeyHome)
	tt.Settle()
	if got := d.SelectedItem(); got != "a" {
		t.Errorf("Wrap, Home: %q, want the first item, a", got)
	}
	s.Key(0, ui.KeyEnd)
	tt.Settle()
	if got := d.SelectedItem(); got != "d" {
		t.Errorf("Wrap, End: %q, want the last item, d", got)
	}
}

// The stepper tells assistive technology its range and position.
func TestDomainUpDownStepperRange(t *testing.T) {
	tt := zTester(t, VBox(4).Add(DomainUpDown("North", "South", "East").SetSelectedIndex(1)), 400, 200)
	a := yNode(t, tt, ui.RoleStepper)
	if a.Min != 0 || a.Max != 2 || a.Now != 1 || a.Step != 1 {
		t.Errorf("stepper range %g..%g now %g step %g, want 0..2 now 1 step 1", a.Min, a.Max, a.Now, a.Step)
	}
}

// The color well's description is its color in hex, read where buttons have
// no value (Linux).
func TestColorEditWellDescription(t *testing.T) {
	tt := zTester(t, VBox(4).Add(ColorEdit().SetColor(style.Hex("#3b82f6"))), 500, 200)
	if a := yNode(t, tt, ui.RoleColorWell); a.Description != "#3b82f6" {
		t.Errorf("color well description %q, want #3b82f6", a.Description)
	}
}

// In a VBox the ColorEdit stretches across, as the other controls do.
func TestColorEditStretches(t *testing.T) {
	tt := zTester(t, VBox(4).Add(ColorEdit().SetColor(style.Hex("#3b82f6")), TextBox()), 500, 200)
	well, box := yNode(t, tt, ui.RoleColorWell), yNode(t, tt, ui.RoleTextField)
	if well.Bounds.W != box.Bounds.W {
		t.Errorf("color well %v wide, a TextBox beside it %v", well.Bounds.W, box.Bounds.W)
	}
}

// Under a skin (Calm) a MaskedTextBox is as high as a TextBox, its
// ControlHeight.
func TestMaskedTextBoxSkinHeight(t *testing.T) {
	useCalm(t, true)
	tt := zTester(t, VBox(0).Add(TextBox(), MaskedTextBox("000-0000")), 500, 200)
	f := tt.FindAll(ByRole(ui.RoleTextField))
	if box, masked := f[0].Bounds().H, f[1].Bounds().H; box != masked {
		t.Errorf("under Calm a TextBox is %v high, a MaskedTextBox %v", box, masked)
	}
}

// Under a skin (Calm, light and dark) the frame of ButtonEdit, TimeSpanEdit
// and CalcEdit draws its edge: the pixel left of the text, on the frame's
// border, is not the page's.
func TestEditFrameUnderCalm(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, c := range []struct {
			name string
			make func() Control
		}{
			{"ButtonEdit", func() Control { return ButtonEdit(EditButton{Kind: EditEllipsis}).SetText("abc") }},
			{"TimeSpanEdit", func() Control { return TimeSpanEdit().SetValue(90 * time.Minute) }},
			{"CalcEdit", func() Control { return CalcEdit().SetValue(12.5) }},
		} {
			t.Run(fmt.Sprintf("%s-dark%v", c.name, dark), func(t *testing.T) {
				useCalm(t, true)
				tt := zTester(t, VBox(0).Add(c.make()), 400, 200)
				tt.SetDark(dark)
				tt.Settle()
				r := yNode(t, tt, ui.RoleTextField).Bounds
				im := tt.Image()
				edge := im.At(int(r.X)-1, int(r.Y+r.H/2))
				page := im.At(395, 195)
				if fmt.Sprint(edge) == fmt.Sprint(page) {
					t.Errorf("the frame's edge at x=%v is the page's color %v: no frame", r.X-1, page)
				}
			})
		}
	}
}

// Under a skin (Calm) a FontEdit is as high as a TextBox, and its frame draws
// its edge, as ButtonEdit's.
func TestFontEditUnderCalm(t *testing.T) {
	for _, dark := range []bool{false, true} {
		useCalm(t, true)
		tt := zTester(t, VBox(0).Add(TextBox(), FontEdit()), 400, 200)
		tt.SetDark(dark)
		tt.Settle()
		box, font := tt.Find(ByRole(ui.RoleTextField)).Bounds(), tt.Find(ByRole(ui.RoleComboBox)).Bounds()
		im := tt.Image()
		edge, page := im.At(int(font.X)-1, int(font.Y+font.H/2)), im.At(395, 195)
		if fmt.Sprint(edge) == fmt.Sprint(page) {
			t.Errorf("dark %v: the frame's edge at x=%v is the page's color %v: no frame", dark, font.X-1, page)
		}
		if font.H+2 != box.H { // the field inside the frame's border
			t.Errorf("dark %v: the FontEdit's field is %v high in its frame, a TextBox %v", dark, font.H, box.H)
		}
	}
}

// In a row, a ButtonEdit, a TimeSpanEdit and a CalcEdit are about as wide as
// a TextBox there, as their text input's natural width.
func TestEditFrameWidthInARow(t *testing.T) {
	useCalm(t, false)
	row := HBox(6).Add(TextBox(), ButtonEdit(EditButton{Kind: EditEllipsis}), TimeSpanEdit(), CalcEdit())
	tt := zTester(t, VBox(0).Add(row), 1400, 200)
	f := tt.FindAll(ByRole(ui.RoleTextField))
	box := f[0].Bounds().W
	for i, name := range []string{"ButtonEdit", "TimeSpanEdit", "CalcEdit"} {
		if w := f[i+1].Bounds().W; w < box-8 { // the fork: 220 beside 222
			t.Errorf("%s's text is %v wide in a row, a TextBox %v", name, w, box)
		}
	}
}

// The date field and the time field of a DateTimePicker are as high.
func TestDateTimePickerFieldsAsHigh(t *testing.T) {
	tt := zTester(t, VBox(4).Add(DateTimePicker().SetValue(yJan)), 500, 200)
	date, time := yNode(t, tt, ui.RolePopUpButton), yNode(t, tt, ui.RoleGroup)
	if date.Bounds.H != time.Bounds.H {
		t.Errorf("date field %v high, time field %v", date.Bounds.H, time.Bounds.H)
	}
}

// The date-only picker is as high as a TextBox (plain).
func TestDateOnlyAsHighAsATextBox(t *testing.T) {
	useCalm(t, false)
	tt := zTester(t, VBox(0).Add(TextBox(), DateTimePicker().SetFormat(DateOnly).SetValue(yJan)), 500, 200)
	box, date := yNode(t, tt, ui.RoleTextField), yNode(t, tt, ui.RolePopUpButton)
	if box.Bounds.H != date.Bounds.H {
		t.Errorf("TextBox %v high, the date field %v", box.Bounds.H, date.Bounds.H)
	}
}

// SetAccessibleName names the control's own node (the date field, the
// stepper, the text of an editFrame), not a row around it, as the fork's;
// a group of controls is named as a group.
func TestSetAccessibleNameNamesTheEditor(t *testing.T) {
	for _, c := range []struct {
		name string
		role ui.AccessRole
		w    Control
	}{
		{"DateTimePicker", ui.RolePopUpButton, DateTimePicker().SetAccessibleName("ZZ")},
		{"DomainUpDown", ui.RoleStepper, DomainUpDown("a", "b").SetAccessibleName("ZZ")},
		{"ButtonEdit", ui.RoleTextField, ButtonEdit(EditButton{Kind: EditEllipsis}).SetAccessibleName("ZZ")},
		{"CalcEdit", ui.RoleTextField, CalcEdit().SetAccessibleName("ZZ")},
		{"TimeSpanEdit", ui.RoleTextField, TimeSpanEdit().SetAccessibleName("ZZ")},
		{"LookUpEdit", ui.RoleComboBox, custLookUp().SetAccessibleName("ZZ")},
		{"LookUpEdit search", ui.RoleComboBox, custLookUp().SetSearchPanel(true).SetAccessibleName("ZZ")},
		{"FontEdit", ui.RoleComboBox, FontEdit().SetAccessibleName("ZZ")},
		// A group of controls is named as a group.
		{"SplitButton", ui.RoleGroup, SplitButton("S").SetAccessibleName("ZZ")},
		{"Sidebar", ui.RoleGroup, Sidebar().SetAccessibleName("ZZ")},
	} {
		tt := NewTester(t, VBox(0).Add(c.w), 0, 0)
		if named := tt.FindAll(ByLabel("ZZ")); len(named) != 1 || named[0].Role() != c.role {
			t.Errorf("%s: named %v, want one %v", c.name, named, c.role)
		}
	}
}

// A PopupEdit closed by a click outside keeps the focus on its field.
func TestPopupEditOutsideClickKeepsFocus(t *testing.T) {
	p := PopupEdit(CheckBox("Inside")).SetText("Columns")
	tt := zTester(t, VBox(4).Add(p, Button("after")), 500, 400)
	tt.Find(ByLabel("Columns")).Focus()
	tt.Settle()
	zKey(tt, 0, ui.KeyEnter)
	if !p.IsOpen() {
		t.Fatal("Enter did not open it")
	}
	tt.Tester.ClickAt(ui.Point{X: 490, Y: 390})
	tt.Tester.Frame()
	tt.Settle()
	if p.IsOpen() || !tt.Find(ByLabel("Columns")).Focused() {
		t.Errorf("after a click outside: open %v, focus %s; want closed, the field focused", p.IsOpen(), zFocused(tt))
	}
}

// A click on a button outside an open PopupEdit closes it, clicks the button
// and focuses it.
func TestPopupEditClickOnAButtonOutside(t *testing.T) {
	var clicks yCount
	p := PopupEdit(CheckBox("Inside")).SetText("Columns")
	tt := zTester(t, VBox(4).Add(p, Button("after").OnClick(clicks.fn())), 500, 400)
	tt.Find(ByLabel("Columns")).Focus()
	tt.Settle()
	zKey(tt, 0, ui.KeyEnter)
	tt.Find(ByLabel("after")).Click()
	tt.Settle()
	if p.IsOpen() || clicks.take() != 1 || !tt.Find(ByLabel("after")).Focused() {
		t.Errorf("open %v, focus %s; want closed, the button clicked and focused", p.IsOpen(), zFocused(tt))
	}
}

// A CalcEdit hidden and shown with its calculator open has the focus back in
// its field.
func TestCalcEditHideShowKeepsFocus(t *testing.T) {
	e := CalcEdit().SetValue(5)
	tt := zTester(t, VBox(4).Add(e, Button("after")), 500, 400)
	tt.Find(ByRole(ui.RoleTextField)).Focus()
	tt.Settle()
	zKey(tt, ui.Alt, ui.KeyDown)
	e.SetVisible(false)
	tt.Settle()
	e.SetVisible(true)
	tt.Settle()
	if !tt.Find(ByRole(ui.RoleTextField)).Focused() {
		t.Errorf("after hide and show the focus is %s, want the field", zFocused(tt))
	}
}

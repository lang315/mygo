//go:build widget_unported

package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTesterTypesAndReadsValuesAndStates(t *testing.T) {
	name, agree := TextBox(), CheckBox("I agree")
	tt := NewTester(t, VBox(4).Add(name, agree), 0, 0)
	field := tt.Find(ByRole(ui.RoleTextField))
	field.Type("Ada")
	if field.Value() != "Ada" || name.Text() != "Ada" {
		t.Fatalf("value %q, text %q", field.Value(), name.Text())
	}
	box := tt.Find(ByLabel("I agree"))
	if box.Checked() || !box.Click().Checked() || !agree.Checked() {
		t.Fatal("the check box did not check")
	}
	if tt.Find(ByLabel("I agree")).Disabled() {
		t.Fatal("disabled")
	}
}

func TestTesterReadsProgress(t *testing.T) {
	p := ProgressBar().SetFraction(0.25)
	tt := NewTester(t, p, 0, 0)
	n := tt.Find(ByRole(ui.RoleProgress))
	if n.Min() != 0 || n.Max() != 1 && n.Max() != 100 || n.Now() == 0 {
		t.Fatalf("progress %v..%v at %v", n.Min(), n.Max(), n.Now())
	}
}

func TestTesterFormDrawsTheStatusStrip(t *testing.T) {
	f := NewForm("F", 300, 200).SetContent(Label("body")).StatusStrip(StatusStrip(Label("ready")))
	tt := TestForm(t, f)
	if !tt.Has(ByLabel("ready")) || !tt.Has(ByLabel("body")) {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestTesterClicksANodeScrolledOutOfViewAfterScrollingToIt(t *testing.T) {
	var clicked []int
	rows := make([]Control, 20)
	for i := range rows {
		rows[i] = Button(fmt.Sprint("row ", i)).OnClick(func() { clicked = append(clicked, i) })
	}
	tt := NewTester(t, ScrollPanel(VBox(0).Add(rows...)), 300, 100)
	tt.Find(ByLabel("row 15")).Click()
	if len(clicked) != 1 || clicked[0] != 15 {
		t.Fatalf("clicked %v, want only row 15", clicked)
	}
}

func TestTesterFocusDoesNotActivateAndFocusedTellsIt(t *testing.T) {
	box, other := CheckBox("Agree"), TextBox()
	tt := NewTester(t, VBox(4).Add(box, other), 0, 0)
	n := tt.Find(ByLabel("Agree"))
	if n.Focused() {
		t.Fatal("focused before Focus")
	}
	n.Focus()
	if box.Checked() || !n.Focused() {
		t.Fatalf("checked %v, focused %v after Focus", box.Checked(), n.Focused())
	}
	tt.Find(ByRole(ui.RoleTextField)).Focus()
	if n.Focused() {
		t.Fatal("the check box kept the focus")
	}
}

func TestTesterTypeAppendsToTheEndOfExistingText(t *testing.T) {
	box := TextBox().SetText("0123456789012345678901234567890123456789")
	tt := NewTester(t, box, 0, 0)
	tt.Find(ByRole(ui.RoleTextField)).Type("X")
	if got := box.Text(); got != "0123456789012345678901234567890123456789X" {
		t.Fatalf("text %q", got)
	}
}

func TestTesterFocusFailsOnAnElementThatCannotTakeIt(t *testing.T) {
	name := TextBox()
	tt := NewTester(t, VBox(4).Add(Label("Name"), name), 0, 0)
	tt.Find(ByRole(ui.RoleTextField)).Focus()
	msg := failure(func(tb *fakeTB) { tt.tb = tb; tt.Find(ByLabel("Name")).Type("Ada") })
	if !strings.Contains(msg, "cannot take the keyboard focus") || name.Text() != "" {
		t.Fatalf("message %q, field %q: typing into a label went to the field that had the focus", msg, name.Text())
	}
}

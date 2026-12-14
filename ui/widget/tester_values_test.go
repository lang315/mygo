package widget

import (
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

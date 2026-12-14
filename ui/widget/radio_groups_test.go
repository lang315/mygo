package widget

import "testing"

func TestRadioButtonsDirectlyInAGroupBoxOrFieldsGroup(t *testing.T) {
	a, b := RadioButton("A"), RadioButton("B")
	f := Fields().Row("a", a).Row("b", b)
	tt := tester(t, f)
	a.SetChecked(true)
	b.SetChecked(true)
	tt.Frame()
	wantChecks(t, checks(a, b), false, true)
}

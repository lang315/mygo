//go:build widget_unported

package widget

import "testing"

func TestRadioButtonsInSeparateGroupBoxesAreSeparateGroups(t *testing.T) {
	a, b := RadioButton("A"), RadioButton("B")
	c, d := RadioButton("C"), RadioButton("D")
	left, right := GroupBox("Left"), GroupBox("Right")
	left.Add(VBox(2).Add(a, b))
	right.Add(VBox(2).Add(c, d))
	tt := tester(t, HBox(8).Add(left, right))
	click(t, tt, "A")
	click(t, tt, "C")
	wantChecks(t, checks(a, b, c, d), true, false, true, false)
	click(t, tt, "D")
	wantChecks(t, checks(a, b, c, d), true, false, false, true)
	b.SetChecked(true)
	wantChecks(t, checks(a, b, c, d), false, true, false, true)
}

func TestRadioButtonsDirectlyInAGroupBoxOrFieldsGroup(t *testing.T) {
	a, b := RadioButton("A"), RadioButton("B")
	f := Fields().Row("a", a).Row("b", b)
	tt := tester(t, f)
	a.SetChecked(true)
	b.SetChecked(true)
	tt.Frame()
	wantChecks(t, checks(a, b), false, true)
}

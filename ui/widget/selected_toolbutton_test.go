package widget

import (
	"testing"
)

// CheckBox, RadioButton, Toggle and a toggle ToolButton show Selected while
// checked or on, and not before or after.
func TestSelectedVariantControls(t *testing.T) {
	type ctl struct {
		name string
		w    Control
		set  func(bool)
	}
	cb := CheckBox("check").Apply(selectedStyle())
	rb := RadioButton("radio").Apply(selectedStyle())
	tg := Toggle("toggle").Apply(selectedStyle())
	tb := ToolButton("tool").SetToggle(true).Apply(selectedStyle())
	for _, c := range []ctl{
		{"CheckBox", cb, func(v bool) { cb.SetChecked(v) }},
		{"RadioButton", rb, func(v bool) { rb.SetChecked(v) }},
		{"Toggle", tg, func(v bool) { tg.SetActive(v) }},
		{"ToolButton", tb, func(v bool) { tb.SetChecked(v) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt := tester(t, c.w)
			if paints(tt, selGreen) {
				t.Errorf("unchecked paints the Selected green")
			}
			c.set(true)
			tt.Frame()
			if !paints(tt, selGreen) {
				t.Errorf("checked paints %d green pixels, want the Selected background", pixelsOf(tt, selGreen))
			}
			c.set(false)
			tt.Frame()
			if paints(tt, selGreen) {
				t.Errorf("unchecked again paints the Selected green")
			}
		})
	}
}

// A checked tool button made a plain one again is no longer selected.
func TestSelectedLeavesAToolButtonNoLongerAToggle(t *testing.T) {
	tb := ToolButton("tool").SetToggle(true).SetChecked(true).Apply(selectedStyle())
	tt := tester(t, tb)
	if !paints(tt, selGreen) {
		t.Fatalf("a checked toggle paints %d green pixels, want the Selected background", pixelsOf(tt, selGreen))
	}
	tb.SetToggle(false)
	tt.Frame()
	if n := pixelsOf(tt, selGreen); n > 0 {
		t.Errorf("no longer a toggle, it paints %d pixels of the Selected green", n)
	}
}

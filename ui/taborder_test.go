package ui

import "testing"

func TestTabOrderAndWhereElementsAre(t *testing.T) {
	var box, text, off, hidden, a, b, inner Element
	tt := NewTester(func() {
		box = Column().Children(func() {
			text = Text("Name")
			off = Button("off").Disabled(true)
			hidden = Column().Hidden(true).Children(func() { inner = Button("inner") })
			a = Button("a")
		})
		b = Button("b")
	}, 300, 200)
	tt.Frame()
	order := box.c.TabOrder()
	if len(order) != 2 || order[0] != a || order[1] != b {
		t.Errorf("order %v, want a and b", order)
	}
	for _, c := range []struct {
		what      string
		got, want bool
	}{
		{"the box contains a", box.Contains(a), true},
		{"the box contains itself", box.Contains(box), true},
		{"the box contains b", box.Contains(b), false},
		{"the text precedes a", text.Precedes(a), true},
		{"the text precedes b, outside its box", text.Precedes(b), true},
		{"b precedes the text", b.Precedes(text), false},
		{"a precedes itself", a.Precedes(a), false},
		{"the box precedes a, in it", box.Precedes(a), false},
		{"a is available", a.Available(), true},
		{"a disabled button is available", off.Available(), false},
		{"a hidden box is available", hidden.Available(), false},
		{"a button in a hidden box is available", inner.Available(), false},
	} {
		if c.got != c.want {
			t.Errorf("%s: %v", c.what, c.got)
		}
	}
}

func TestShortcutWhenLeavesTheKey(t *testing.T) {
	on, ran := false, 0
	tt := NewTester(func() {
		Button("b")
		ShortcutWhen(0, KeyEscape, func() bool { return on }, func() { ran++ })
	}, 300, 200)
	before := tt.Escapes()
	tt.Key(0, KeyEscape)
	if ran != 0 || tt.Escapes() != before+1 {
		t.Errorf("not taken: ran %d times, %d escapes", ran, tt.Escapes()-before)
	}
	on = true
	tt.Key(0, KeyEscape)
	if ran != 1 || tt.Escapes() != before+1 {
		t.Errorf("taken: ran %d times, %d escapes", ran, tt.Escapes()-before)
	}
}

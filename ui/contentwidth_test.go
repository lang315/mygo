package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// ContentWidth is what an input asks for where nothing gives it a width, and
// gives way where there is less; without it an input is as wide as its MinWidth.
func TestInputContentWidth(t *testing.T) {
	text := NewSignal("")
	for _, c := range []struct {
		name string
		made func() Element
		room float32
		want float32
	}{
		{"an input by itself", func() Element { return TextInput(text).Element }, 600, 80},
		{"an input", func() Element { return TextInput(text).ContentWidth(200).Element }, 600, 222},
		{"an input in a narrow row", func() Element { return TextInput(text).ContentWidth(200).Element }, 150, 150},
		{"down to its MinWidth", func() Element { return TextInput(text).ContentWidth(200).Element }, 40, 80},
		{"an input with a width", func() Element { return TextInput(text).ContentWidth(200).Style(style.Width(300)) }, 600, 300},
		{"an area by itself", func() Element { return TextArea(text).Element }, 600, 160},
		{"an area", func() Element { return TextArea(text).ContentWidth(200).Element }, 600, 222},
		{"an area of a few lines", func() Element { return TextArea(text).ContentWidth(200).Lines(1, 4).Element }, 600, 222},
		{"an input at the start of a narrow column", func() Element {
			in := TextInput(text).ContentWidth(200)
			return in.Style(style.AlignSelf(style.Start))
		}, 150, 150},
	} {
		var el Element
		tt := NewTester(func() {
			box := Row()
			if strings.Contains(c.name, "column") {
				box = Column()
			}
			box.Children(func() { el = c.made() })
		}, c.room, 200)
		tt.Frame()
		if w := el.Bounds().W; w != c.want {
			t.Errorf("%s: %v wide in %v, want %v", c.name, w, c.room, c.want)
		}
	}
}

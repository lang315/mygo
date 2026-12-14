package widget

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// redPixels counts the pixels of a clearly red hue inside r of the frame.
func redPixels(tt *Tester, r ui.Rect) int {
	img := tt.Image()
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			if c.R > 180 && c.G < 90 && c.B < 90 {
				n++
			}
		}
	}
	return n
}

// valued is a field that Rule takes, as a TextBox is until that is ported.
type valued struct {
	*CustomWidget
	value string
}

func newValued(value string) *valued {
	v := &valued{value: value}
	v.CustomWidget = field(value)
	return v
}

func (v *valued) bindValue() string  { mu.Lock(); defer mu.Unlock(); return v.value }
func (v *valued) bindApply(s string) { v.change(func() { v.value = s }) }

// pages is a container that shows one of its children at a time.
type pages struct {
	*CustomWidget
	all []Control
	at  int
}

func newPages(all ...Control) *pages {
	p := &pages{all: all}
	p.CustomWidget = Custom(func(*ui.Context) ui.Element {
		return ui.Column().Children(func() { View(p.all[p.at])() })
	})
	return p
}

func (p *pages) children() []Control { return p.all }
func (p *pages) showPage(i int)      { p.Change(func() { p.at = i }) }

// FocusFirst goes to the first control in Tab's order that can take the focus,
// and shows the pages it is on, one in another.
func TestFocusFirstOfAForm(t *testing.T) {
	ep := ErrorProvider()
	hidden, disabled, in, paged, last := field(""), field(""), field(""), field("paged"), field("last")
	inner := newPages(Label("1"), paged)
	outer := newPages(Label("a"), VBox(0).Add(inner))
	f := NewForm("focus", 400, 300).SetContent(VBox(4).Add(hidden.SetVisible(false), disabled.SetDisabled(true),
		VBox(0).Add(in).SetDisabled(true), outer, last))
	tt := TestForm(t, f)
	if ep.FocusFirst(f) {
		t.Error("FocusFirst said yes with no error")
	}
	for _, w := range []*CustomWidget{last, hidden, disabled, in} {
		ep.SetError(w, "bad")
	}
	focused := func(value string) bool {
		tt.Settle()
		for _, n := range tt.FindAll(ByRole(ui.RoleTextField)) {
			if n.Focused() {
				return n.Value() == value
			}
		}
		return false
	}
	if !ep.FocusFirst(f) || !focused("last") {
		t.Error("the focus did not go past the controls that cannot take it")
	}
	ep.SetError(paged, "bad")
	if !ep.FocusFirst(f) || !focused("paged") || outer.at != 1 || inner.at != 1 {
		t.Errorf("the focus did not go to the page: pages %d and %d", outer.at, inner.at)
	}
}

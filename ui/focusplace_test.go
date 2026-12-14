package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// moving is a window with a block of two inputs that shows in one of two
// boxes, or in none, and that hands its FocusPlace over as it goes.
type moving struct {
	tt          *Tester
	in          *Signal[int] // the box it is in, 0 for none
	first, text *Signal[string]
	place       *FocusPlace
	had         bool
	block       Element // the one that shows
}

func newMoving(t *testing.T) *moving {
	m := &moving{in: NewSignal(1), first: NewSignal(""), text: NewSignal("hello")}
	m.tt = NewTester(func() {
		Column().Children(func() {
			Button("other")
			for box := 1; box <= 2; box++ {
				Column().Children(func() {
					Text("box")
					// A For removes the row before its cleanups run, a Show's
					// branch may do either.
					For(func() []int {
						if m.in.Get() == box {
							return []int{box}
						}
						return nil
					}, func(i int) int { return i }, func(int) {
						el := Column()
						el.Children(func() {
							TextInput(m.first).Label("first")
							Row().Children(func() {
								Text("label")
								TextInput(m.text).Label("text")
							})
						})
						m.block = el
						place := el.FocusPlace()
						OnCleanup(func() {
							if m.had = place.Take(); m.had {
								m.place = place
							}
						})
					})
				})
			}
		})
	}, 400, 300)
	t.Cleanup(m.tt.Close)
	m.tt.Frame()
	return m
}

func (m *moving) move(box int) { m.in.Set(box); m.tt.Frame() }

func (m *moving) focus(t *testing.T, label string) {
	t.Helper()
	if err := m.tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	m.tt.Frame()
}

func TestFocusPlaceGivesTheInnerStateBack(t *testing.T) {
	for _, between := range []bool{false, true} { // a frame without the block
		m := newMoving(t)
		m.focus(t, "text")
		m.tt.Key(0, KeyHome)
		m.tt.Type("X")
		if between {
			m.move(0)
		}
		m.move(2)
		if !m.had {
			t.Fatal("Take found no focus in the block that went")
		}
		m.place.In(m.block).Focus()
		m.tt.Frame()
		m.tt.Type("Y")
		if got := m.text.Peek(); got != "XYhello" {
			t.Fatalf("typing went on as %q, want XYhello", got)
		}
		m.tt.Key(Cmd, KeyZ)
		m.tt.Key(Cmd, KeyZ)
		if got := m.text.Peek(); got != "hello" {
			t.Errorf("undone to %q, want the hello of before the move", got)
		}
	}
}

// The selection goes along too: typing replaces it.
func TestFocusPlaceGivesTheSelectionBack(t *testing.T) {
	m := newMoving(t)
	m.focus(t, "text")
	m.tt.Key(0, KeyHome)
	m.tt.Key(Shift, KeyRight)
	m.tt.Key(Shift, KeyRight)
	m.move(2)
	m.place.In(m.block).Focus()
	m.tt.Type("J")
	if got := m.text.Peek(); got != "Jllo" {
		t.Errorf("text %q, want Jllo", got)
	}
}

func TestFocusPlaceOfNoFocus(t *testing.T) {
	m := newMoving(t)
	if m.move(2); m.had {
		t.Error("no focus anywhere, and Take found one")
	}
	m.focus(t, "other")
	if m.move(1); m.had {
		t.Error("the focus outside the block, and Take found one in it")
	}
	m.focus(t, "text")
	m.focus(t, "other")
	if m.move(2); m.had {
		t.Error("the focus left the block, and Take found one in it")
	}
	if in := new(FocusPlace).In(m.block); in != (Element{}) {
		t.Errorf("In of a place not taken is %v", in)
	}
	if (Element{}).FocusPlace().Take() {
		t.Error("Take of no element found a focus")
	}
}

// A place found again in other elements: what is in it must take the focus,
// and a text that changed keeps its own caret.
func TestFocusPlaceInOtherElements(t *testing.T) {
	m := newMoving(t)
	m.focus(t, "text")
	m.tt.Key(0, KeyHome)
	m.move(0)
	m.text.Set("another")
	m.move(2)
	m.place.In(m.block).Focus()
	m.tt.Type("!")
	if got := m.text.Peek(); got == "!another" {
		t.Error("the caret of hello went to another text")
	}
	var plain, empty, self Element
	tt := NewTester(func() {
		plain = Column().Children(func() { Text("a"); Row().Children(func() { Text("b"); Text("c") }) })
		empty = Column()
		self = Button("self").Style(style.Width(20))
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	for _, el := range []Element{plain, empty, self} {
		if in := m.place.In(el); in != (Element{}) {
			t.Errorf("In found %v where nothing takes the focus", in)
		}
	}
	// The focus on the element itself.
	self.Focus()
	place := self.FocusPlace()
	if !place.Take() || place.In(self) != self {
		t.Error("the focus on the element itself is not its place")
	}
}

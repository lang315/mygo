package widget

import (
	"image/color"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// The behavior of the core the port to ui 1.0 has to keep: what builds read,
// the focus and the state of widgets that move, and what a change costs.

// mounted makes a Tester of w on a goroutine of its own, so that a deadlock
// fails the test that has it and not those after it.
func mounted(t *testing.T, w Control) *ui.Tester {
	t.Helper()
	done := make(chan *ui.Tester, 1)
	go func() { done <- ui.NewTester(View(w), 800, 600) }()
	return received(t, done)
}

func TestCustomBindingCallsAGetter(t *testing.T) {
	l := Label("first")
	tt := mounted(t, VBox(0).Add(l, Custom(func(*ui.Context) ui.Element {
		return ui.Text(func() string { return "copy of " + l.Text() })
	})))
	if !tt.HasText("copy of first") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestCustomBuildCallsGettersAndSetters(t *testing.T) {
	l := Label("first")
	tt := mounted(t, VBox(0).Add(l, Custom(func(*ui.Context) ui.Element {
		l.SetTooltip("read")
		return ui.Text("copy of " + l.Text())
	})))
	if !tt.HasText("copy of first") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestChangeCallsSetters(t *testing.T) {
	l := Label("first")
	done := make(chan struct{})
	go func() {
		defer close(done)
		Change(func() { l.SetText(l.Text() + " and second") })
	}()
	received(t, done)
	if got := l.Text(); got != "first and second" {
		t.Fatalf("text %q", got)
	}
}

func TestCustomInACustom(t *testing.T) {
	inner := newGauge().SetValue(1)
	tt := mounted(t, Custom(func(*ui.Context) ui.Element {
		return ui.Column().Children(func() {
			ui.Text("outer " + strconv.Itoa(inner.value))
			View(inner)()
		})
	}))
	inner.SetValue(2)
	tt.Frame()
	for _, want := range []string{"outer 2", "value 2"} {
		if !tt.HasText(want) {
			t.Errorf("texts %q, want %q", tt.Texts(), want)
		}
	}
}

// pair is a control whose two fields change together.
type pair struct {
	*CustomWidget
	a, b int
}

// A build sees what a Change on another goroutine writes whole or not at all,
// in a Custom inside another too, and go test -race sees no race.
func TestCustomBuildSeesAWholeChange(t *testing.T) {
	p, torn := &pair{}, 0
	p.CustomWidget = Custom(func(*ui.Context) ui.Element {
		if p.a != p.b {
			torn++
		}
		return ui.Text(strconv.Itoa(p.a))
	})
	tt := mounted(t, Custom(func(*ui.Context) ui.Element {
		if p.a != p.b {
			torn++
		}
		return ui.Column().Children(View(p))
	}))
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 300 {
			Change(func() { p.a++; p.b++ })
		}
	}()
	for running := true; running; {
		tt.Frame()
		select {
		case <-done:
			running = false
		default:
		}
	}
	tt.Frame()
	if torn != 0 || !tt.HasText("300") {
		t.Fatalf("%d builds saw half a change; texts %q, want 300", torn, tt.Texts())
	}
}

func TestAThousandChangesBuildACustomOnce(t *testing.T) {
	n, builds := 0, 0
	tt := tester(t, Custom(func(*ui.Context) ui.Element {
		builds++
		return ui.Text(strconv.Itoa(n))
	}))
	builds = 0
	for range 1000 {
		Change(func() { n++ })
	}
	tt.Frame()
	if builds != 1 || !tt.HasText("1000") {
		t.Fatalf("%d builds, texts %q; want one build of 1000", builds, tt.Texts())
	}
}

// counting shows w and a Custom that reads it: runs counts the times the
// binding ran, once for each time the window took changes of w.
func counting(w Control, runs *int) Control {
	return VBox(0).Add(w, Custom(func(*ui.Context) ui.Element {
		return ui.Text(read(w.base(), func() string { *runs++; return "" }))
	}))
}

// Each window runs the bindings of its own once, whatever the number of
// windows and of changes before its frame.
func TestAChangeRunsABindingOncePerWindow(t *testing.T) {
	l, runs := Label("0"), 0
	view := counting(l, &runs)
	var tts []*ui.Tester
	for range 5 {
		tts = append(tts, tester(t, view))
	}
	for _, sets := range []int{1, 1000} {
		runs = 0
		for i := range sets {
			l.SetText(strconv.Itoa(i + 1))
		}
		for _, tt := range tts {
			tt.Frame()
		}
		if runs != len(tts) {
			t.Errorf("%d changes ran the bindings of %d windows %d times", sets, len(tts), runs)
		}
		for _, tt := range tts {
			if !tt.HasText(strconv.Itoa(sets)) {
				t.Errorf("texts %q, want %d", tt.Texts(), sets)
			}
		}
	}
}

// A setter that comes while the window takes the changes before it, after the
// binding it concerns ran, is not taken for one of them.
func TestASetterWhileChangesAreTakenIsNotLost(t *testing.T) {
	l, again := Label("a"), false
	tt := tester(t, VBox(0).Add(l, Custom(func(*ui.Context) ui.Element {
		if again {
			l.SetText("c")
		}
		return ui.Text("custom")
	})))
	l.SetText("b")
	Change(func() { again = true })
	tt.Frame()
	tt.Frame()
	if !tt.HasText("c") {
		t.Fatalf("texts %q, want c", tt.Texts())
	}
}

// A box walks all it holds each time a window takes its changes: once for all
// those made between two frames, so that adding is linear.
func TestAddingToAMountedBoxOneByOneIsLinear(t *testing.T) {
	box, runs := VBox(0), 0
	tt := tester(t, counting(box, &runs))
	runs = 0
	for i := range 4000 {
		box.Add(Label(strconv.Itoa(i)))
	}
	tt.Frame()
	if n := len(tt.Texts()); runs != 1 || n != 4001 {
		t.Fatalf("the box was walked %d times for %d texts, want once for 4001", runs, n)
	}
}

// A change of one Custom control leaves the others as they are: their
// elements keep the press and the scroll offset they have.
func TestCustomChangeRemakesThatOneOnly(t *testing.T) {
	other, builds, clicks := newGauge(), 0, 0
	w := Custom(func(*ui.Context) ui.Element {
		builds++
		return ui.Button("Go").OnClick(func() { clicks++ })
	})
	scroller := Custom(func(*ui.Context) ui.Element {
		return ui.ScrollView().Style(style.Height(50), style.Width(100)).Children(func() {
			for i := range 50 {
				ui.Text("row" + strconv.Itoa(i))
			}
		})
	})
	tt := tester(t, VBox(0).Add(other, w, scroller))
	r := find(t, tt, "row0")
	tt.Scroll(ui.Point{X: r.X + 3, Y: r.Y + 3}, 0, 200)
	tt.Advance(time.Second)
	scrolled := find(t, tt, "row0").Y
	if scrolled >= r.Y {
		t.Fatalf("row0 at %v did not scroll from %v", scrolled, r.Y)
	}
	x, y := centerOf(t, tt, "Go")
	tt.Press(point(x, y), 0)
	other.Change(func() { other.value = 7 })
	tt.Frame()
	tt.Release(point(x, y))
	tt.Frame()
	if !tt.HasText("value 7") || builds != 1 || clicks != 1 {
		t.Errorf("texts %q, %d builds and %d clicks of the other; want value 7, 1 and 1", tt.Texts(), builds, clicks)
	}
	if y := find(t, tt, "row0").Y; y != scrolled {
		t.Errorf("row0 at %v, want %v as before the change", y, scrolled)
	}
}

// The methods every control has, and one Custom in two windows.
func TestCustomChangeReachesEachWindowOnce(t *testing.T) {
	n, builds := 0, 0
	w := Custom(func(*ui.Context) ui.Element { builds++; return ui.Text(strconv.Itoa(n)) })
	a, b := tester(t, w), tester(t, VBox(0).Add(w))
	builds = 0
	w.SetTooltip("no remake").SetVisible(false).SetVisible(true)
	a.Frame()
	b.Frame()
	if builds != 0 {
		t.Errorf("%d builds for setters that are no Change", builds)
	}
	for range 1000 {
		w.Change(func() { n++ })
	}
	a.Frame()
	b.Frame()
	if builds != 2 || !a.HasText("1000") || !b.HasText("1000") {
		t.Errorf("%d builds, texts %q and %q; want 2 of 1000", builds, a.Texts(), b.Texts())
	}
}

// What a change of a box costs does not grow with the number of boxes beside
// it: those around it do not walk what they hold again.
func TestAChangeCostsTheDepthNotTheSize(t *testing.T) {
	cost := func(n int) float64 {
		leaf, root := HBox(0), VBox(0)
		for i := range n {
			root.Add(HBox(0).Add(Label(strconv.Itoa(i))))
		}
		root.Add(leaf)
		for range 5 {
			root = VBox(0).Add(root)
		}
		tt := tester(t, root)
		mu.Lock()
		var w *window
		for _, p := range leaf.views {
			w = p.win
		}
		mu.Unlock()
		allocs := allocrun.Least(20, func() {
			leaf.SetTooltip("") // posted and not run: take runs it here
			w.take()
		})
		tt.Close()
		return allocs
	}
	if small, large := cost(10), cost(1000); large > small+10 {
		t.Fatalf("a change beside 10 boxes takes %v allocations, beside 1000 %v", small, large)
	}
}

// A control that scrolls stretches the boxes around it across the row they are
// in, as deep as it is, and no more once it leaves; a box that another
// container holds too tells both.
func TestBoxesStretchAsWhatTheyHoldDoes(t *testing.T) {
	list := Custom(func(*ui.Context) ui.Element { return ui.Text("list") })
	list.change(func() { list.setFills(true) })
	inner := VBox(0)
	col, other := VBox(0).Add(VBox(0).Add(inner)), VBox(0).Add(inner)
	tt := tester(t, HBox(0).Add(col).VExpand())
	fills := func() [2]bool {
		mu.Lock()
		defer mu.Unlock()
		return [2]bool{col.fills, other.fills}
	}
	top := func() float32 { tt.Frame(); return find(t, tt, "top").Y }
	col.Add(Label("top").VExpand())
	centred := top()
	inner.Add(list)
	if got, y := fills(), top(); got != [2]bool{true, true} || y >= centred {
		t.Errorf("with a list: fills %v, top at %v; want both and above %v", got, y, centred)
	}
	list2 := Custom(nil)
	list2.change(func() { list2.setFills(true) })
	inner.Add(list2).Remove(list)
	if got := fills(); got != [2]bool{true, true} {
		t.Errorf("with the second list alone: fills %v", got)
	}
	inner.Clear()
	if got, y := fills(), top(); got != [2]bool{} || y != centred {
		t.Errorf("without a list: fills %v, top at %v; want neither and %v", got, y, centred)
	}
}

// The skin is the window's, whichever of its views goes first.
func TestSkinReachesAWindowWhoseFirstViewWent(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(true)
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Show(first, View(Label("one")))
		ui.Show(second, View(Label("two")))
	}, 400, 400)
	tt.Frame()
	plain := c.Theme().Background
	skin := ui.LightTheme()
	skin.Background = style.Hex("#123456")
	use := func(th *ui.Theme) {
		skinhook.SetThemes(th, th)
		skinhook.Changed()
		tt.Frame()
	}
	defer use(nil)
	set := func(s *ui.Signal[bool], on bool) { s.Set(on); tt.Frame() }

	set(first, false)
	use(skin)
	if got := c.Theme().Background; got != skin.Background {
		t.Errorf("with the first view gone, the skin's background is %v", got)
	}
	use(nil)
	if got := c.Theme().Background; got != plain {
		t.Errorf("after the skin, the background is %v, want %v", got, plain)
	}
	set(second, false) // no view is left: a new one follows the skin anew
	use(skin)
	set(first, true)
	if got := c.Theme().Background; got != skin.Background {
		t.Errorf("a view made under the skin: background %v", got)
	}
}

// focused returns the label of what has the keyboard focus, "" for nothing.
func focused(tt *ui.Tester) string {
	for _, n := range nodesOf(tt) {
		if n.Focused {
			return n.Label
		}
	}
	return ""
}

// Focus asked while the control cannot take it waits until it can.
func TestFocusWaitsUntilTheControlCanTakeIt(t *testing.T) {
	for _, tc := range []struct {
		name string
		off  func(b *ButtonWidget, p *BoxWidget, off bool)
	}{
		{"hidden", func(b *ButtonWidget, _ *BoxWidget, off bool) { b.SetVisible(!off) }},
		{"in a hidden box", func(_ *ButtonWidget, p *BoxWidget, off bool) { p.SetVisible(!off) }},
		{"disabled", func(b *ButtonWidget, _ *BoxWidget, off bool) { b.SetDisabled(off) }},
		{"in a disabled box", func(_ *ButtonWidget, p *BoxWidget, off bool) { p.SetDisabled(off) }},
		{"in no box", func(b *ButtonWidget, p *BoxWidget, off bool) {
			if off {
				p.Remove(b)
			} else {
				p.Add(b)
			}
		}},
	} {
		for _, when := range []string{"mounted so", "frames between", "no frame between"} {
			t.Run(tc.name+", "+when, func(t *testing.T) {
				a, b := Button("A"), Button("B")
				p := VBox(0).Add(b)
				if when == "mounted so" {
					tc.off(b, p, true)
					b.Focus()
				}
				tt := tester(t, VBox(0).Add(a, p))
				if when != "mounted so" {
					a.Focus()
					tc.off(b, p, true)
					tt.Frame()
					b.Focus()
				}
				if when != "no frame between" {
					tt.Frame()
					tt.Frame()
					if got := focused(tt); got == "B" {
						t.Fatal("B has the focus already")
					}
				}
				tc.off(b, p, false)
				tt.Frame()
				tt.Frame()
				if got := focused(tt); got != "B" {
					t.Errorf("focus on %q, want B", got)
				}
			})
		}
	}
}

// What moves the focus after Focus was asked for cancels it, so that the
// control does not take it from the user as it shows.
func TestALaterFocusCancelsOneThatWaits(t *testing.T) {
	for name, move := range map[string]func(tt *ui.Tester, a *ButtonWidget){
		"Focus elsewhere": func(_ *ui.Tester, a *ButtonWidget) { a.Focus() },
		"the Tab key":     func(tt *ui.Tester, _ *ButtonWidget) { tt.Key(0, ui.KeyTab) },
		"into a field a Custom holds": func(tt *ui.Tester, _ *ButtonWidget) {
			if err := tt.Focus("field"); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, b := Button("A"), Button("B").SetVisible(false)
			tt := tester(t, VBox(0).Add(a, b, Custom(func(*ui.Context) ui.Element {
				return ui.Column().Children(func() { ui.TextInput(ui.NewSignal("")).Label("field") })
			})))
			b.Focus()
			tt.Frame()
			move(tt, a)
			tt.Frame()
			want := focused(tt)
			if want == "" || want == "B" {
				t.Fatalf("the focus is on %q", want)
			}
			b.SetVisible(true)
			tt.Frame()
			tt.Frame()
			if got := focused(tt); got != want {
				t.Errorf("focus on %q, want it to stay on %q", got, want)
			}
		})
	}
}

// Packing a widget anew, or moving it in its box, does not make its row again,
// but where it comes to sit in a room of its own (expand without fill).
func TestPackingAnewKeepsTheRow(t *testing.T) {
	builds := 0
	w := Custom(func(*ui.Context) ui.Element { builds++; return ui.Text("w") })
	for _, box := range []*BoxWidget{VBox(10), HBox(10), ButtonBox()} {
		box.Add(Label("first"), w, Label("last"))
		tt := tester(t, box)
		builds = 0
		for _, pack := range []func(){
			func() { box.Pack(w, true, true) },
			func() { box.PackEnd(w, false, false) },
			func() { box.PackEnd(w, true, true) },
			func() { box.Add(w) },
		} {
			box.Remove(w)
			pack()
			tt.Frame()
			if !tt.HasText("w") {
				t.Fatalf("texts %q", tt.Texts())
			}
		}
		if builds != 0 {
			t.Errorf("packing four times built the widget %d times", builds)
		}
	}
}

// A control that moves keeps the keyboard focus, and what its family keeps:
// typing goes on where the caret was.
func TestFocusSurvivesMoves(t *testing.T) {
	for _, tc := range []struct {
		name string
		move func(w Control, from, to *BoxWidget, frame func())
	}{
		{"to another box", func(w Control, from, to *BoxWidget, _ func()) { from.Remove(w); to.Add(w) }},
		{"added before it is removed", func(w Control, from, to *BoxWidget, _ func()) { to.Add(w); from.Remove(w) }},
		{"to another box, a frame later", func(w Control, from, to *BoxWidget, frame func()) {
			from.Remove(w)
			frame()
			to.Add(w)
		}},
		{"out and in again, a frame later", func(w Control, from, _ *BoxWidget, frame func()) {
			from.Remove(w)
			frame()
			from.Add(w)
		}},
		{"cleared and added", func(w Control, from, _ *BoxWidget, _ func()) { from.Clear().Add(Label("new"), w) }},
		{"cleared and added a frame later", func(w Control, from, _ *BoxWidget, frame func()) {
			from.Clear()
			frame()
			from.Add(Label("new"), w)
		}},
		{"packed with other flags", func(w Control, from, _ *BoxWidget, _ func()) { from.Remove(w).Pack(w, true, true) }},
		{"packed to expand and not fill", func(w Control, from, _ *BoxWidget, _ func()) { from.Remove(w).Pack(w, true, false) }},
		{"packed at the end", func(w Control, from, _ *BoxWidget, _ func()) { from.Remove(w).PackEnd(w, false, false) }},
	} {
		for _, background := range []bool{false, true} {
			name := tc.name
			if background {
				name += ", from a handler"
			}
			t.Run(name, func(t *testing.T) {
				text := ui.NewSignal("hello")
				b := Button("B")
				var field *CustomWidget
				field = Custom(func(*ui.Context) ui.Element { // as a family keeps its caret
					in := ui.TextInput(text)
					keep(field, "caret", func() any {
						start, end := in.TextSelection()
						return [2]int{start, end}
					}, func(v any) { in.SetTextSelection(v.([2]int)[0], v.([2]int)[1]) })
					return in.Label("field")
				})
				for _, w := range []Control{b, field} {
					from, to := VBox(0).Add(Label("first"), w, Button("last")), HBox(0).Add(Button("other"))
					tt := tester(t, VBox(0).Add(from, to))
					w.base().change(w.base().askFocus)
					tt.Frame()
					want := focused(tt)
					if want != "B" && want != "field" {
						t.Fatalf("the focus is on %q before", want)
					}
					if w == Control(field) {
						tt.Key(0, ui.KeyHome)
						tt.Type("X")
					}
					frame := func() { tt.Frame(); tt.Frame() }
					if background {
						frames, done := make(chan chan struct{}), make(chan struct{})
						Post(func() {
							tc.move(w, from, to, func() { c := make(chan struct{}); frames <- c; <-c })
							close(done)
						})
						for running := true; running; {
							select {
							case c := <-frames:
								frame()
								close(c)
							case <-done:
								running = false
							}
						}
					} else {
						tc.move(w, from, to, frame)
					}
					frame()
					if got := focused(tt); got != want {
						t.Errorf("focus on %q, want %q", got, want)
					}
					if tt.Type("Y"); w == Control(field) && text.Peek() != "XYhello" {
						t.Errorf("typing went on as %q, want XYhello", text.Peek())
					}
				}
			})
		}
	}
}

// The widget takes the focus back only where nothing took it meanwhile.
func TestFocusComesBackOnlyWhereNothingTookIt(t *testing.T) {
	a, b := Button("A"), Button("B")
	box := VBox(0).Add(a, b)
	tt := tester(t, box)
	step := func(fn func()) { fn(); tt.Frame(); tt.Frame() }
	step(func() { b.Focus() })
	step(func() { box.Remove(b) })
	step(func() { a.Focus() })
	step(func() { box.Add(b) })
	if got := focused(tt); got != "A" {
		t.Errorf("focus on %q, want A, which took it meanwhile", got)
	}
	// Once hidden, it is gone with no claim to it, as on the desktops.
	step(func() { b.Focus() })
	step(func() { b.SetVisible(false) })
	step(func() { box.Remove(b) })
	step(func() { box.Add(b); b.SetVisible(true) })
	if got := focused(tt); got == "B" {
		t.Error("B, hidden with the focus, took it back")
	}
	// It has it in another window too, where none has it.
	step(func() { b.Focus() })
	step(func() { box.Remove(b) })
	other := tester(t, VBox(0).Add(b))
	other.Frame()
	if got := focused(other); got != "B" {
		t.Errorf("focus on %q in another window, want B", got)
	}
	third := VBox(0).Add(a, TextBox())
	tt = tester(t, third)
	step(func() { a.Focus() })
	step(func() { third.Add(b) })
	if got := focused(tt); got != "A" {
		t.Errorf("focus on %q in a window that shows B too, want A", got)
	}
}

// A state's variant goes over what the control's own styles show at rest, and
// ui's base only under both, side by side and corner by corner.
func TestVariantsGoOverTheControlsOwnRest(t *testing.T) {
	left := func(tt *ui.Tester, s string, dx float32) color.RGBA {
		b := find(t, tt, s)
		return tt.Image().RGBAAt(int(b.X+dx), int(b.Y+b.H/2))
	}
	// dimmed reports whether c is a disabled control's want over the page.
	dimmed := func(c color.RGBA, want color.RGBA) bool { return near(c, style.RGB(want.R, want.G, want.B)) }
	redDim, greenDim := color.RGBA{238, 128, 128, 255}, color.RGBA{64, 184, 64, 255}

	l := Label("one side").Apply(NewStyle().Padding(5).BorderWidth(6).BorderColor(Fixed(red)).Disabled(NewStyle().BorderBottom(8)))
	tt := tester(t, VBox(0).Add(l))
	l.SetDisabled(true)
	tt.Frame()
	if c := left(tt, "one side", 4); !dimmed(c, redDim) {
		t.Errorf("a disabled label setting its bottom border alone has a left border %v, want its own red, dimmed", c)
	}

	l = Label("width").Apply(NewStyle().Padding(5).BorderWidth(4).BorderColor(Fixed(red)).Disabled(NewStyle().BorderWidth(5)))
	tt = tester(t, VBox(0).Add(l))
	l.SetDisabled(true)
	tt.Frame()
	if c := left(tt, "width", 2); !dimmed(c, redDim) {
		t.Errorf("a disabled label setting its border's width alone has a border %v, want its own red, dimmed", c)
	}

	b := Button("fill").Suggested().Apply(NewStyle().Disabled(NewStyle().Background(Fixed(green))))
	tt = tester(t, VBox(0).Add(b))
	b.SetDisabled(true)
	tt.Frame()
	if c := left(tt, "fill", 0); !dimmed(c, greenDim) {
		t.Errorf("a disabled suggested button filled green has a border %v, want %v", c, greenDim)
	}

	f := Button("focus").Apply(NewStyle().Padding(3).BorderWidth(4).BorderColor(Fixed(red)).Focused(NewStyle().BorderLeft(6)))
	tt = tester(t, VBox(0).Add(f))
	f.Focus()
	tt.Frame()
	if c := left(tt, "focus", 5); !near(c, red) {
		t.Errorf("a focused button with a wider left border has it %v, want its own red", c)
	}
}

// Of the states, the later in Hover, Selected, Focused, Pressed, Disabled wins.
func TestVariantsInOrder(t *testing.T) {
	yellow, gray := style.RGB(200, 200, 0), style.RGB(90, 90, 90)
	fill := func(c style.Color) Style { return NewStyle().Background(Fixed(c)) }
	selected := false
	b := Button("b").Apply(NewStyle().Padding(3).Background(Fixed(red)).
		Focused(fill(blue)).Pressed(fill(green)).Selected(fill(yellow)).Disabled(fill(gray)))
	b.change(func() { b.selected = func() bool { return selected } })
	tt := tester(t, VBox(0).Add(b, Button("other")))
	check := func(what string, want style.Color) {
		t.Helper()
		if c := pixelLeft(t, tt, "b"); !near(c, want) {
			t.Errorf("%s: fill %v, want %v", what, c, want)
		}
	}
	check("at rest", red)
	b.change(func() { selected = true })
	tt.Frame()
	check("selected", yellow)
	b.Focus()
	tt.Frame()
	check("selected and focused", blue)
	x, y := centerOf(t, tt, "b")
	tt.Press(point(x, y), 0)
	check("selected, focused and pressed", green)
	tt.Release(point(x, y))
	b.SetDisabled(true)
	tt.Frame()
	if c := pixelLeft(t, tt, "b"); !near(c, mix(gray, page(tt), 0.5)) {
		t.Errorf("selected and disabled: fill %v, want gray, dimmed", c)
	}
}

// A window whose theme sets BorderStrong outlines its buttons with it, in place
// of the package's own outline; a border the button sets wins over both.
func TestButtonBorderOfTheAppsTheme(t *testing.T) {
	var c *ui.Context
	plain, own := Button("plain"), Button("own").Border(1, green)
	tt := tester(t, VBox(0).Add(plain, own, Custom(func(cc *ui.Context) ui.Element { c = cc; return ui.Text("") })))
	check := func(what, label string, want style.Color) {
		t.Helper()
		tt.Frame()
		b := find(t, tt, label)
		if got := tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2)); !near(got, want) {
			t.Errorf("%s: the border of %q is %v, want %v", what, label, got, want)
		}
	}
	check("ui's theme", "plain", plainOutline)
	check("ui's theme", "own", green)
	th := ui.LightTheme()
	th.BorderStrong = red
	c.SetTheme(th)
	check("the app's theme", "plain", red)
	check("the app's theme", "own", green)
}

// The name given last is the one the element has, each time.
func TestAccessibleNameChangesEachTime(t *testing.T) {
	for _, first := range []string{"", "zero"} {
		l := Label("text").SetAccessibleName(first)
		tt := tester(t, l)
		for _, s := range []string{"one", "two", "three", "", "four"} {
			l.SetAccessibleName(s)
			tt.Frame()
			want := s
			if s == "" {
				want = "text"
			}
			if got := nodesOf(tt)[0].Label; got != want {
				t.Errorf("first named %q, then %q: the name is %q, want %q", first, s, got, want)
			}
		}
	}
}

// A field that does not let the focus go asks for it back in its OnFocusOut,
// which may have run whole before the window is done with what moved it: the
// control that gets the focus waits for it here.
func TestFocusFromOnFocusOutIsTheLater(t *testing.T) {
	a := Button("A")
	a.OnFocusOut(func() { a.Focus() })
	wait := false
	c := Custom(func(*ui.Context) ui.Element {
		return ui.Button("C").OnFocus(func(on bool) {
			if on && wait {
				idle()
			}
		})
	})
	for name, w := range map[string]Control{"a widget": c, "a widget in another": Custom(func(*ui.Context) ui.Element {
		return ui.Column().Children(View(c))
	})} {
		t.Run(name, func(t *testing.T) {
			wait = false
			tt := tester(t, VBox(0).Add(a, w))
			a.Focus()
			tt.Frame()
			wait = true
			tt.Key(0, ui.KeyTab)
			idle()
			tt.Frame()
			tt.Frame()
			if got := focused(tt); got != "A" {
				t.Errorf("focus on %q, want A, which asked for it last", got)
			}
		})
	}
}

// The turn a move of the focus takes as it leaves a control is that move's
// alone: the next one cancels a Focus asked between them.
func TestAMoveAfterOnFocusOutCancelsAFocusThatWaits(t *testing.T) {
	a, b, c := Button("A").OnFocusOut(func() {}), Button("B").SetVisible(false), Button("C")
	tt := ui.NewTester(func() {
		View(VBox(0).Add(a, b, c))()
		ui.Button("the program's own")
	}, 400, 400)
	tt.Frame()
	a.Focus()
	tt.Frame()
	if err := tt.Focus("the program's own"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	b.Focus()
	tt.Frame()
	if err := tt.Focus("C"); err != nil {
		t.Fatal(err)
	}
	b.SetVisible(true)
	tt.Frame()
	tt.Frame()
	if got := focused(tt); got != "C" {
		t.Errorf("focus on %q, want C, where the user moved it last", got)
	}
}

// A control that hides with the focus moves it nowhere: a Focus asked just
// before stands.
func TestFocusThenHidingTheOneThatHasIt(t *testing.T) {
	a, b := Button("A").OnFocusOut(func() {}), Button("B")
	tt := tester(t, VBox(0).Add(a, b))
	a.Focus()
	tt.Frame()
	b.Focus()
	a.SetVisible(false)
	tt.Frame()
	tt.Frame()
	if got := focused(tt); got != "B" {
		t.Errorf("focus on %q, want B", got)
	}
}

// A control that cannot take the focus yet does not keep one that moves from
// having its own back, and goes on waiting.
func TestAWaitingFocusDoesNotBlockAMove(t *testing.T) {
	a, b := Button("A"), Button("B").SetVisible(false)
	from, to := VBox(0).Add(a), VBox(0).Add(Button("other"))
	tt := tester(t, VBox(0).Add(from, to, b))
	a.Focus()
	tt.Frame()
	b.Focus()
	tt.Frame()
	from.Remove(a)
	to.Add(a)
	tt.Frame()
	tt.Frame()
	if got := focused(tt); got != "A" {
		t.Errorf("after the move: focus on %q, want A", got)
	}
	b.SetVisible(true)
	tt.Frame()
	tt.Frame()
	if got := focused(tt); got != "B" {
		t.Errorf("once it shows: focus on %q, want B, which waited", got)
	}
}

// Of the places a window shows a control at, Focus takes one that can.
func TestFocusTriesEveryPlace(t *testing.T) {
	for hidden := range 2 {
		b := Button("B")
		p := []*BoxWidget{VBox(0).Add(b), VBox(0).Add(b)}
		tt := tester(t, VBox(0).Add(Button("A"), p[0], p[1]))
		p[hidden].SetVisible(false)
		tt.Frame()
		b.Focus()
		tt.Frame()
		tt.Frame()
		if got := focused(tt); got != "B" {
			t.Errorf("place %d hidden: focus on %q, want B", hidden, got)
		}
	}
}

// A control that holds fields of ui's own keeps, as it moves, which one has the
// focus, its caret and its history of edits: with no word of it from the
// control, whether the field is all of it or inside.
func TestAFieldInACustomSurvivesMoves(t *testing.T) {
	for _, inside := range []bool{false, true} {
		t.Run(map[bool]string{false: "the field alone", true: "a field inside"}[inside], func(t *testing.T) {
			one, two := ui.NewSignal("one"), ui.NewSignal("hello")
			w := Custom(func(*ui.Context) ui.Element {
				if !inside {
					return ui.TextInput(two).Label("two")
				}
				return ui.Column().Children(func() {
					ui.TextInput(one).Label("one")
					ui.TextInput(two).Label("two")
				})
			})
			from, to := VBox(0).Add(Label("first"), w), HBox(0).Add(Button("other"))
			tt := tester(t, VBox(0).Add(from, to))
			if err := tt.Focus("two"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyHome)
			tt.Type("X")
			for _, move := range []func(){
				func() { from.Remove(w); to.Add(w) },
				func() { to.Remove(w); tt.Frame(); from.Add(w) },
				func() { from.Remove(w).Pack(w, true, false) },
				func() { w.Change(func() {}); tt.Frame(); from.Remove(w); to.Add(w) },
			} {
				move()
				tt.Frame()
				tt.Frame()
				if got := focused(tt); got != "two" {
					t.Fatalf("focus on %q, want two", got)
				}
			}
			tt.Type("Y")
			if got := two.Peek(); got != "XYhello" {
				t.Errorf("typing went on as %q, want XYhello", got)
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			tt.Key(ui.Cmd, ui.KeyZ)
			if got := two.Peek(); got != "hello" {
				t.Errorf("undone to %q, want hello", got)
			}
		})
	}
}

// tagged is a control whose type has no ==.
type tagged struct {
	*CustomWidget
	tags []string
}

func TestABoxHoldsAControlOfATypeWithoutEquality(t *testing.T) {
	w := tagged{Custom(func(*ui.Context) ui.Element { return ui.Text("tagged") }), []string{"x"}}
	box := VBox(0).Add(Label("first"), w, w)
	tt := tester(t, box)
	if got := len(tt.Texts()); got != 2 {
		t.Fatalf("texts %q, want it once", tt.Texts())
	}
	box.Add(Label("last")) // its own row is as it was
	tt.Frame()
	box.Remove(w).PackEnd(w, true, false)
	tt.Frame()
	if !tt.HasText("tagged") {
		t.Errorf("packed anew: texts %q", tt.Texts())
	}
	box.Remove(w)
	tt.Frame()
	if tt.HasText("tagged") {
		t.Errorf("removed: texts %q", tt.Texts())
	}
}

// A control put in one box after another keeps nothing of those the program
// dropped, and still tells those it did not.
func TestAControlForgetsTheBoxesThatWent(t *testing.T) {
	w, kept := Custom(nil), VBox(0)
	kept.Add(w)
	for i := range 20_000 {
		VBox(0).Add(w)
		if i%1000 == 0 {
			runtime.GC()
		}
	}
	if n := len(w.holders); n > 8000 {
		t.Errorf("%d holders after 20,000 boxes that went", n)
	}
	w.change(func() { w.setFills(true) })
	if !kept.fills {
		t.Error("the box that stays does not hear of it")
	}
}

// What a control keeps of its focus for the next place it shows in goes with
// the window: a closed window's memory is freed, and with it the text of the
// field, though the control lives on.
func TestAClosedWindowIsFreedWhateverItsControlsKept(t *testing.T) {
	for _, removed := range []bool{false, true} {
		w := Custom(func(*ui.Context) ui.Element { return ui.TextInput(ui.NewSignal("secret")).Label("f") })
		var win weak.Pointer[ui.Context]
		func() {
			box := VBox(0).Add(w, Button("other"))
			tt := ui.NewTester(content(box), 800, 600) // not tester's: its Cleanup would keep it to the test's end
			tt.Frame()
			for c := range w.views {
				win = weak.Make(c)
			}
			if err := tt.Focus("f"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if removed {
				box.Remove(w)
				tt.Frame()
				tt.Frame()
			}
			tt.Close()
		}()
		tester(t, Label("another")).Close() // ui's last Tester is no longer the one above
		for range 5 {
			runtime.GC()
		}
		if win.Value() != nil {
			t.Errorf("removed before the window closed %v: the window is still in memory", removed)
		}
		runtime.KeepAlive(w)
	}
}

// handled is a control whose type has no ==, nor two equal values.
type handled struct {
	*CustomWidget
	fn func()
}

func TestABoxKeepsTheRowOfAControlHoldingAFunction(t *testing.T) {
	builds := 0
	w := handled{Custom(func(*ui.Context) ui.Element { builds++; return ui.Text("handled") }), func() {}}
	box := VBox(0).Add(w)
	tt := tester(t, box)
	for range 3 {
		box.Add(Label("more"))
		tt.Frame()
	}
	if builds != 1 {
		t.Errorf("built %d times, want once", builds)
	}
}

// OnFocusOut runs beside the OnFocus of the widget's element, which it neither
// replaces nor is replaced by, whichever came first: a rich text's caret
// follows the focus with its own.
func TestOnFocusOutKeepsTheElementsOnFocus(t *testing.T) {
	for _, ownLater := range []bool{false, true} {
		var own []bool
		out := 0
		var el ui.Element
		mine := func(on bool) { own = append(own, on) }
		w := Custom(func(*ui.Context) ui.Element {
			el = ui.TextInput(ui.NewSignal("")).Label("f")
			if !ownLater {
				el.OnFocus(mine)
			}
			return el
		}).OnFocusOut(func() { out++ })
		tt := tester(t, VBox(0).Add(w, Button("other")))
		if ownLater {
			el.OnFocus(mine)
		}
		if err := tt.Focus("f"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Focus("other"); err != nil {
			t.Fatal(err)
		}
		idle()
		tt.Frame()
		if !slices.Equal(own, []bool{true, false}) || out != 1 {
			t.Errorf("own handler set after the widget's %v: it heard %v, OnFocusOut ran %d times; want [true false] and once", ownLater, own, out)
		}
		tt.Close()
	}
}

// What a control keeps goes with it to the window it is added to, and back, and
// a window that closes takes what the control had in it: typing goes on where
// the caret was in the window before.
func TestKeptStateGoesWithItsControl(t *testing.T) {
	for _, closeB := range []bool{false, true} {
		text := ui.NewSignal("hello")
		var field *CustomWidget
		field = Custom(func(*ui.Context) ui.Element {
			in := ui.TextInput(text)
			keep(field, "caret", func() any {
				start, end := in.TextSelection()
				return [2]int{start, end}
			}, func(v any) { in.SetTextSelection(v.([2]int)[0], v.([2]int)[1]) })
			return in.Label("field")
		})
		frames := func(tt *ui.Tester) { tt.Frame(); tt.Frame() }
		boxA, boxB := VBox(0).Add(field, Button("a")), VBox(0).Add(Button("b"))
		ta := tester(t, boxA)
		if err := ta.Focus("field"); err != nil {
			t.Fatal(err)
		}
		ta.Key(0, ui.KeyHome)
		ta.Type("X")
		boxA.Remove(field)
		frames(ta)
		tb := tester(t, boxB)
		boxB.Add(field)
		frames(tb)
		tb.Type("Y")
		if got := text.Peek(); got != "XYhello" {
			t.Errorf("B closed %v: typing in B went on as %q, want XYhello", closeB, got)
		}
		tb.Key(0, ui.KeyEnd)
		if closeB {
			tb.Close()
		}
		boxB.Remove(field)
		if !closeB {
			frames(tb)
		}
		boxA.Add(field)
		frames(ta)
		ta.Type("Z")
		want := "XYhelloZ"
		if closeB {
			want = "XYhello" // the focus and the caret went with B
		}
		if got := text.Peek(); got != want {
			t.Errorf("B closed %v: typing in A went on as %q, want %q", closeB, got, want)
		}
		ta.Close()
		if !closeB {
			tb.Close()
		}
		if n := len(field.kept); n != 0 { // the window's thread: this one
			t.Errorf("B closed %v: the control holds %d parts kept in windows that closed", closeB, n)
		}
	}
}

// A control that two windows show has in each a state of its own: one that a
// third shows takes none of theirs, and undo goes with a text box that moves.
func TestAWindowThatShowsAControlKeepsItsState(t *testing.T) {
	box := TextBox()
	boxA, boxB := VBox(0).Add(box), VBox(0).Add(box)
	ta, tb := tester(t, boxA), tester(t, boxB)
	frames := func(tt *ui.Tester) { tt.Frame(); tt.Frame() }
	ta.Key(0, ui.KeyTab)
	ta.Type("one")
	frames(ta)
	frames(tb)
	tc := tester(t, VBox(0).Add(box))
	frames(tc)
	if got := focused(tc); got != "" {
		t.Errorf("focus on %q in a third window", got)
	}
	if ta.Type("!"); box.Text() != "one!" {
		t.Errorf("typing in the first window went on as %q, want one!", box.Text())
	}
	boxA.Remove(box)
	frames(ta)
	boxC := VBox(0).Add(box)
	td := tester(t, boxC)
	frames(td)
	if td.Type("?"); box.Text() != "one!?" {
		t.Errorf("typing in the window it moved to went on as %q, want one!?", box.Text())
	}
	for range 3 { // "?", "!" and "one"
		td.Command("undo")
	}
	if got := box.Text(); got != "" {
		t.Errorf("undo in the window it moved to left %q, want none of what was typed before", got)
	}
}

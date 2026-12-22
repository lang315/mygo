package ui

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

func bottomOf(tt *Tester, label string) float32 {
	for _, n := range tt.AccessAll() {
		if n.Name == label && n.Role == RoleButton {
			return n.Bounds.Y + n.Bounds.H
		}
	}
	return -1
}

// A scroll container that fills its viewport lays its content out at least as
// high as the viewport, so that what grows (Grow) fills the room of a short
// content and the content scrolls when it is long; without FillViewport the
// content takes its own height.
func TestScrollFillViewport(t *testing.T) {
	build := func(fill bool, lines int) func() {
		return func() {
			Column().Style(style.Size(style.Fill)).Children(func() {
				s := ScrollView().Style(style.Grow(1))
				if fill {
					s.FillViewport()
				}
				s.Children(func() {
					Column().Style(style.Grow(1)).Children(func() {
						for i := range lines {
							Text(fmt.Sprintf("line %d", i))
						}
						Spacer() // takes the free room
						Button("Apply")
					})
				})
			})
		}
	}
	short := NewTester(build(true, 2), 300, 300)
	short.Frame()
	if b := bottomOf(short, "Apply"); b < 280 {
		t.Errorf("fill: Apply ends at %v in a 300 high viewport, want the bottom", b)
	}
	plain := NewTester(build(false, 2), 300, 300)
	plain.Frame()
	if b := bottomOf(plain, "Apply"); b >= 200 {
		t.Errorf("no fill: Apply ends at %v, want it right after the content", b)
	}
	long := NewTester(build(true, 60), 300, 300)
	long.Frame()
	if b := bottomOf(long, "Apply"); b > 0 && b < 300 {
		t.Errorf("long content: Apply ends at %v, want it below the fold", b)
	}
	long.Scroll(Point{X: 100, Y: 100}, 0, 5000)
	long.Frame()
	if b := bottomOf(long, "Apply"); b < 0 || b > 300 {
		t.Errorf("after scrolling Apply ends at %v, want it in view", b)
	}
}

// What changes in the content, and the window's size, lay it out as if it had
// been so from the start: nothing of the height it filled before stays.
func TestScrollFillViewportFollowsItsContent(t *testing.T) {
	type view struct {
		lines, inner int
		wrap         bool
	}
	made := func(v *Signal[view], nested bool) (func(), *[]Element) {
		var els []Element
		add := func(e Element) Element { els = append(els, e); return e }
		words := "a long paragraph of words that wraps at a narrow width and so its height depends on the width"
		return func() {
			Column().Style(style.Size(style.Fill)).Children(func() {
				add(ScrollView().FillViewport().Style(style.Grow(1), style.Padding(7))).Children(func() {
					add(Column().Style(style.Grow(1))).Children(func() {
						For(func() []int {
							lines := make([]int, v.Get().lines)
							for i := range lines {
								lines[i] = i
							}
							return lines
						}, func(i int) int { return i }, func(int) { Text("line") })
						Show(func() bool { return v.Get().wrap }, func() { Text(words) })
						if nested {
							add(ScrollView().FillViewport().Style(style.Grow(1))).Children(func() {
								add(Column().Style(style.Grow(1))).Children(func() {
									Show(func() bool { return v.Get().inner > 0 }, func() { Text("inner") })
									Spacer()
									add(Box().Style(style.Height(func() float32 { return float32(v.Get().inner * 20) })))
								})
							})
						}
						Spacer()
						add(Button("Apply"))
					})
				})
			})
		}, &els
	}
	r := rand.New(rand.NewPCG(1, 2))
	for _, nested := range []bool{false, true} {
		v := NewSignal(view{})
		fn, els := made(v, nested)
		tt := NewTester(fn, 300, 300)
		for i := range 60 {
			now := view{r.IntN(25), r.IntN(20), r.IntN(2) == 0}
			w, h := float32(150+r.IntN(200)), float32(100+r.IntN(300))
			tt.Resize(w, h)
			v.Set(now)
			tt.Frame()
			fresh, want := made(NewSignal(now), nested)
			NewTester(fresh, w, h).Frame()
			for j, e := range *els {
				if got, want := e.Bounds(), (*want)[j].Bounds(); got != want {
					t.Fatalf("nested %v, step %d, %+v in %vx%v: element %d at %v, made anew %v", nested, i, now, w, h, j, got, want)
				}
			}
		}
	}
}

// FillViewport on an element with a widget of its own, as a Split, keeps
// that widget: the split still sizes its panes.
func TestFillViewportKeepsTheWidget(t *testing.T) {
	pos := NewSignal[float32](150)
	tt := NewTester(func() {
		Column().Style(style.Grow(1)).Children(func() {
			Split(pos, func() { Box().Label("left").Style(style.Height(10)) }, func() { Box().Label("right").Style(style.Height(10)) }).
				Style(style.Grow(1)).FillViewport()
		})
	}, 400, 200)
	tt.Frame()
	l, r := tt.e.absRect(tt.find("left")), tt.e.absRect(tt.find("right"))
	if l.W != 150 || r.X != 151 || r.W != 249 {
		t.Errorf("Split().FillViewport(): left at %v, right at %v; want 150 wide, then the divider, then 249", l, r)
	}
}

// A view filling its viewport measures its content again only when the
// content or its width changed, not as the window changes its height.
func TestFillViewportMeasuresOnlyWhatChanged(t *testing.T) {
	lines := NewSignal(3)
	var sv Element
	tt := NewTester(func() {
		Column().Style(style.Size(style.Fill)).Children(func() {
			sv = ScrollView().FillViewport().Style(style.Grow(1))
			sv.Children(func() {
				Column().Style(style.Grow(1)).Children(func() {
					For(func() []int {
						l := make([]int, lines.Get())
						for i := range l {
							l[i] = i
						}
						return l
					}, func(i int) int { return i }, func(int) { Text("line") })
					Spacer()
					Button("Apply")
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	f := tt.e.x(sv.node()).fill
	if !f.ok {
		t.Fatal("the content was not measured")
	}
	// A height no content has: kept while nothing asks to measure again.
	const mark = -7
	f.h = mark
	tt.Resize(300, 250)
	tt.Frame()
	if f.h != mark {
		t.Errorf("a new height of the window measured the content again: %v", f.h)
	}
	lines.Set(4)
	tt.Frame()
	if f.h == mark {
		t.Error("a line more did not measure the content again")
	}
	f.h = mark
	tt.Resize(280, 250)
	tt.Frame()
	if f.h == mark {
		t.Error("a new width did not measure the content again")
	}
}

// A change deep in the content, which leaves the viewport's size as it was,
// still lays the content out as high as the viewport.
func TestFillViewportKeepsFillingAsTheContentChanges(t *testing.T) {
	label, lines := NewSignal("one"), NewSignalFunc([]int{1}, slices.Equal[[]int])
	tt := NewTester(func() {
		Column().Style(style.Size(style.Fill)).Children(func() {
			ScrollView().FillViewport().Style(style.Grow(1)).Children(func() {
				Column().Style(style.Grow(1)).Children(func() {
					Column().Children(func() {
						Text(label.Get)
						For(lines.Get, func(i int) int { return i }, func(i int) { Text(fmt.Sprint("line ", i)) })
					})
					Spacer()
					Button("Apply")
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	for i, s := range []string{"two", "three words here", "four", "five"} {
		label.Set(s)
		if i%2 == 1 {
			lines.Set(append(slices.Clone(lines.Get()), len(lines.Get())+1))
		}
		tt.Frame()
		if b := bottomOf(tt, "Apply"); b < 280 {
			t.Fatalf("step %d: Apply ends at %v in a 300 high viewport, want the bottom", i, b)
		}
	}
}

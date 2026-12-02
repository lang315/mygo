package ui

import (
	"testing"
	"unsafe"

	"github.com/egoist/mygo/internal/allocrun"
)

// A node's size is kept: its fields go in the padding. It is 1800 since
// upstream's Element.Cache (cache, a layerKeeper) and DrawObjects
// (objectFn) took 24 bytes beside Hidden's bool, which fits in padding;
// focusTo (#793, a field box's input, a number input's row's) is the one
// field that forwards the focus; and upstream's Themed (themed) and
// Scrollbars (barsFrom) took 24 more, their bools in the padding. It is
// 1848 since upstream's TranslatePercent (translatePct), ClipInset and masks
// (clipping, a pointer), the settable focus ring (ringOffset, ringColor,
// ringSet), all in paintRare, and balanced text and AccessHidden's bools
// took 48 more. It is 1936 since upstream's ObserveInput (observeFn),
// KeyShortcuts, ObjectPosition (objectPos, in paintRare), ScrollSnap, AttachedAnchors
// (placed), ZIndex, Busy, Current and DimDisabled took 88 more. It is 2112
// since upstream's accessibility attributes (RowCount and the other grid
// positions, PositionInSet, RoleDescription, Controls, HasPopup,
// DescribedBy, ErrorMessage, AutoComplete, Orientation, AccessDisabled),
// LabelledBy, AttachEdgeMargin and pretty and space-keeping text took 176
// more (hitFn went to paintRare). It is 2128 since upstream's native
// textures (texture, an interface, in paintRare); ReadOnly, Multiline and
// WindowDoubleClicked's bools went into paintRare's padding. It is 2136
// since upstream's ScrollbarStyle (barStyle, a pointer, in paintRare);
// TruncateMiddle's bool went into the padding of the text style. It is 2144
// since upstream's AccessChildren (accChildren, a func, beside accFill);
// TruncateStart's bool went into the padding of the text style too. It is
// 2176 since upstream's chunks of elements are strided by whole cache lines
// (158f8dccd: a container's walk of its children reads four lines of each,
// TestChildWalkFitsCacheLines, which holds only when every element of a
// chunk begins on a line): the pad at its end takes it from 2144 to 34
// lines; insetSet and stateRead went into padding. It is 2240 since
// upstream's references by incarnation (#1955: seven *node references
// became sixteen-byte elementRefs), as upstream's own element is: 2208
// before the pad, which takes it to 35 lines.
func TestNodeSizeIsKept(t *testing.T) {
	n := unsafe.Sizeof(node{})
	if n != 2240 {
		t.Errorf("unsafe.Sizeof(node{}) = %d, want 2240", n)
	}
	if n%64 != 0 {
		t.Errorf("unsafe.Sizeof(node{}) = %d, not a whole number of cache lines", n)
	}
}

// formOfInputs is n buttons of each kind and n text inputs in a column,
// all in view, with the nodes of the last frame kept in nodes.
func formOfInputs(n int, nodes *[]*node, th func() *Theme) *Tester {
	values := make([]string, n)
	return coreNewTester(func(c *context) {
		if th != nil {
			c.SetTheme(th())
		}
		*nodes = (*nodes)[:0]
		coreColumn(c).Gap(2).Children(func() {
			for i := range n {
				*nodes = append(*nodes, coreButton(c, "plain"))
				*nodes = append(*nodes, corePrimaryButton(c, "primary"))
				*nodes = append(*nodes, coreTextInput(c, &values[i]))
			}
		})
	}, 400, n*120+200)
}

// TestButtonsAndTextInputsMakeNothingPerFrame: the look of a button and of a
// text input is a function that reads the node, not a closure made for each
// one in each frame. The slope is what each adds to a frame.
func TestButtonsAndTextInputsMakeNothingPerFrame(t *testing.T) {
	frames := func(n int) float64 {
		var nodes []*node
		tt := formOfInputs(n, &nodes, nil)
		for range 3 {
			tt.Frame()
		}
		return allocrun.Least(20, tt.Frame)
	}
	slope := (frames(60) - frames(20)) / 40 // per (button, primary button, text input)
	t.Logf("allocations per button, primary button and text input: %.2f", slope)
	if slope > 0.5 {
		t.Errorf("a button, a primary button and a text input make %.2f allocations in a frame, want none", slope)
	}
}

// What a button and a text box paint follows the theme, light or dark, and the
// pointer, of the frame: the static functions read them as they paint.
func TestButtonsAndTextInputsFollowTheThemeAndThePointer(t *testing.T) {
	light, dark := LightTheme(), DarkTheme()
	cur := light
	var nodes []*node
	tt := formOfInputs(1, &nodes, func() *Theme { return cur })
	tt.Frame()
	plain, primary, input := func() *node { return nodes[0] }, func() *node { return nodes[1] }, func() *node { return nodes[2] }
	for _, c := range []struct {
		name string
		th   *Theme
	}{{"light", light}, {"dark", dark}, {"light again", light}} {
		cur = c.th
		tt.Frame()
		tt.Frame()
		if plain().bg != c.th.Surface || primary().bg != c.th.Accent {
			t.Errorf("%s: backgrounds %v and %v, want %v and %v", c.name, plain().bg, primary().bg, c.th.Surface, c.th.Accent)
		}
		for _, hover := range []struct {
			n    func() *node
			want Color
		}{{plain, c.th.SurfaceHover}, {primary, c.th.AccentHover}} {
			r := hover.n().Bounds()
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if got := painted(hover.n()).bg; got != hover.want {
				t.Errorf("%s: hovered background %v, want %v", c.name, got, hover.want)
			}
			tt.Press(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			want := c.th.SurfacePressed
			if hover.n() == primary() {
				want = c.th.AccentPressed
			}
			if got := painted(hover.n()).bg; got != want {
				t.Errorf("%s: pressed background %v, want %v", c.name, got, want)
			}
			tt.Release(r.X+r.W/2, r.Y+r.H/2)
			tt.Move(395, 315)
			tt.Frame()
		}
		r := input().Bounds()
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if got, want := painted(input()).borderC, c.th.Outline().Mix(c.th.Text, 0.25); got != want { // a control's outline, darker than at rest
			t.Errorf("%s: hovered input border %v, want %v", c.name, got, want)
		}
		tt.Move(395, 315)
		tt.Frame()
	}
}

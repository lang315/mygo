package widget

// The findings of review 3j, each as decided.

import (
	"testing"
)

// A disabled control neither drags nor takes drops: a disabled target sees
// no hover and no drop, and a disabled source does not drag.
func TestDisabledControlsNeitherDragNorTakeDrops(t *testing.T) {
	l := &evlog{}
	src := Label("src").DragSource("p")
	dst := Button("dst").SetDisabled(true)
	OnDrop(dst, func(v string) { l.add("drop %s", v) })
	OnDragOver(dst, func(over bool, v string) { l.add("over %v", over) })
	tt := NewTester(t, VBox(40).Add(src, dst), 300, 300)
	dragTo(tt, tt.Find(ByLabel("src")), tt.Find(ByLabel("dst")))
	if got := l.get(); len(got) != 0 {
		t.Errorf("a disabled target: events %q, want none", got)
	}
	l2 := &evlog{}
	s2 := Button("src2").DragSource("p").SetDisabled(true)
	d2 := Label("dst2").Padding(8)
	OnDrop(d2, func(v string) { l2.add("drop %s", v) })
	tt2 := NewTester(t, VBox(40).Add(s2, d2), 300, 300)
	dragTo(tt2, tt2.Find(ByLabel("src2")), tt2.Find(ByLabel("dst2")))
	if got := l2.get(); len(got) != 0 {
		t.Errorf("a disabled source: events %q, want none", got)
	}
}

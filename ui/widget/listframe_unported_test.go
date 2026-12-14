//go:build widget_unported

package widget

import (
	"strconv"
)

// The list controls not ported yet, for the tests of listframe_test.go.
func init() {
	moreListControls = unportedListControls
}

func unportedListControls(n int, st Style) map[string]func() Control {
	items := make([]vitem, n)
	nodes := make([]tnode, n)
	for i := range n {
		s := "Row " + strconv.Itoa(i)
		items[i], nodes[i] = vitem{id: s, name: s}, tnode{s, s}
	}
	view := func() *ListViewWidget[vitem, string] {
		return ListView(func(v *vitem) string { return v.id },
			Column[vitem]{Title: "Name", Text: func(v *vitem) string { return v.name }, Width: 200}).SetRows(items)
	}
	boxed := func(w Control) Control { return VBox(0).Add(w).Padding(2) }
	return map[string]func() Control{
		"ListView":           func() Control { return boxed(view().SetSize(300, 120).Apply(st)) },
		"ListView LargeIcon": func() Control { return boxed(view().SetView(ViewLargeIcon).SetSize(300, 120).Apply(st)) },
		"ListView List":      func() Control { return boxed(view().SetView(ViewList).SetSize(300, 120).Apply(st)) },
		// The style given to the table a ListView shows its details in.
		"ListView Details()": func() Control {
			lv := view().SetSize(300, 120)
			lv.Details().Apply(st)
			return boxed(lv)
		},
		"TreeView": func() Control { return boxed(newTree().SetRoots(nodes).SetSize(300, 120).Apply(st)) },
	}
}

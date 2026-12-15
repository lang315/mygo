//go:build widget_unported

package widget_test

import "github.com/egoist/mygo/ui/widget"

// The line of ExampleImageList's snippet that waits on TreeView.
func ExampleImageList_tree() {
	icons := widget.ImageList(16)
	tree := widget.TreeView(key, text).SetImageList(icons, func(n *node) string { return n.Icon })
	_ = tree
}

//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The row of TestListBoxAndTreeViewKeepTheirNodes that waits on TreeView.
func TestListBoxAndTreeViewKeepTheirNodesUnported(t *testing.T) {
	tr := tester(t, fileTree())
	if _, named := itemNodes(tr, ui.RoleTreeItem); named["Alpha"] != 2 {
		t.Errorf("TreeView: %d nodes named Alpha, the rows deliberately show their text", named["Alpha"])
	}
}

//go:build widget_unported

package widget

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

func init() {
	packedUnported = func(rows int) packedKind {
		return packedKind{"TreeView", ui.RoleTreeItem, func() Control {
			roots := make([]tnode, rows)
			for i := range roots {
				roots[i] = tnode{fmt.Sprint("n", i), fmt.Sprint("Node ", i)}
			}
			return newTree().SetRoots(roots)
		}}
	}
}

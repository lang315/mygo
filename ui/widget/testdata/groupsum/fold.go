//go:build gridfold

package main

import "github.com/egoist/mygo/ui/widget"

func init() {
	fold = func(t *widget.DataGridViewWidget[row, int]) { t.SetGroupsCollapsible(true) }
}

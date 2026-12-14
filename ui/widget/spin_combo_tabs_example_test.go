//go:build widget_unported

package widget_test

import (
	"github.com/egoist/mygo/ui/widget"
	"github.com/egoist/mygo/ui/widget/tw"
)

// The TabControl of docs/ui/widget.md, its strip styled.
func ExampleTabControlWidget_StripStyle() {
	widget.TabControl().
		AddPage("General", widget.Label("General")).
		StripStyle(tw.S("bg-slate-100 rounded-md"))
}

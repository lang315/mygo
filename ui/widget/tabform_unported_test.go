//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// T3c. A ribbon's Quick Access Toolbar on a page goes in the title bar's
// start area, before the tabs, once, and the form rests.
func TestTabFormRibbonQAT(t *testing.T) {
	r := Ribbon().AddTab("Home").AddGroup("G").AddLarge(ToolButton("Big").SetIcon(chevronDown)).
		AddQuickAccess(ToolButton("Save").SetIcon(chevronDown))
	nb := TabControl().AddPage("Doc", VBox(0).Add(r, Label("body")))
	f := NewForm("Ribbon tabs", 800, 400).SetTitleTabs(nb)
	tt := ui.NewTester(f.view, 800, 400)
	tt.SetTitleBar(windowsBar)
	for range 4 {
		tt.Frame()
	}
	if n := countNodes(tt, ui.RoleButton, "Save"); n != 1 {
		t.Fatalf("%d buttons Save, want 1", n)
	}
	if save, doc := nodeBox(t, tt, "Save"), tabBounds(t, tt, "Doc"); save.X+save.W > doc.X || save.Y > doc.Y+doc.H {
		t.Fatalf("Save %v is not before the tab %v in the title bar", save, doc)
	}
	if tt.FramePending() {
		t.Fatal("the form still asks for frames at rest")
	}
}

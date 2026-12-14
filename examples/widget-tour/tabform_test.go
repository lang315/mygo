//go:build widget_unported

package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The Navigation page opens a tabbed form, whose "+" and Ctrl+T add a page
// that shows, and whose Ctrl+W closes it.
func TestTourTabbedForm(t *testing.T) {
	if !navigationPage(t).Has(widget.ByLabel("Tabbed form…").Role(ui.RoleButton)) {
		t.Fatal("no Tabbed form… button on the Navigation page")
	}
	tt := widget.TestForm(t, tabbedForm())
	tab := func(label string) *widget.Node { return tt.Find(widget.ByLabel(label).Role(ui.RoleTab)) }
	if !tab("Page 1").Checked() {
		t.Fatal("Page 1 is not shown")
	}
	tt.Find(widget.ByLabel("New").Role(ui.RoleButton)).Click()
	tt.Settle()
	if !tab("Page 2").Checked() {
		t.Fatal("the + did not show a new Page 2")
	}
	tab("Page 2").Key(ui.Ctrl, ui.KeyT)
	tt.Settle()
	if !tab("Page 3").Checked() {
		t.Fatal("Ctrl+T did not show a new Page 3")
	}
	tab("Page 3").Key(ui.Ctrl, ui.KeyW)
	tt.Settle()
	if tt.Has(widget.ByLabel("Page 3").Role(ui.RoleTab)) || !tab("Page 2").Checked() {
		t.Fatalf("Ctrl+W did not close Page 3: %q", tt.Texts())
	}
}

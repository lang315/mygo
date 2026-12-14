//go:build widget_unported

package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The Navigation page's ribbon has a File tab, which opens the Backstage
// over the whole window on its Info page; Print shows its page, and Save
// closes it and shows in the label beside the ribbon.
func TestTourBackstage(t *testing.T) {
	tt := navigationPage(t)
	tt.Find(widget.ByLabel("File").Role(ui.RoleButton)).Click()
	tt.Settle()
	stage := tt.Find(widget.ByLabel("File").Role(ui.RoleDialog)).Bounds()
	if stage.X != 0 || stage.Y != 0 || stage.W < 600 || stage.H < 400 {
		t.Fatalf("the Backstage covers %+v, not the window", stage)
	}
	if !tt.Has(widget.ByLabel("tour.txt, 12 KB, edited today")) {
		t.Fatalf("the Backstage does not open on Info: %q", tt.Texts())
	}
	tt.Find(widget.ByLabel("Print").Role(ui.RoleButton)).Click()
	tt.Settle()
	if !tt.Has(widget.ByLabel("Printer: the system's default")) {
		t.Fatalf("Print shows no page: %q", tt.Texts())
	}
	tt.Find(widget.ByLabel("Save").Role(ui.RoleButton)).Click()
	tt.Settle()
	if tt.Has(widget.ByLabel("File").Role(ui.RoleDialog)) || !tt.Has(widget.ByLabel("File: saved")) {
		t.Fatalf("Save did not close the Backstage and show in the label: %q", tt.Texts())
	}
}

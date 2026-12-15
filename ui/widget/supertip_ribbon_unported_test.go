//go:build widget_unported

package widget

import (
	"testing"
	"time"
)

// The Ribbon row of TestSuperTipOnStripItems, waiting for the ribbon.
func TestSuperTipOnRibbonItemsUnported(t *testing.T) {
	tipThemes(t)
	w := ToolButton("Cut").SetIcon(chevronDown).SetTooltip("Plain").SetSuperTip(SuperTip{Title: "Rich cut"})
	tt := tipWindow(t, Ribbon().AddLarge(w))
	r, ok := tt.Tester.Find("Cut")
	if !ok {
		t.Fatalf("Ribbon: no Cut; texts %q", tt.Texts())
	}
	hoverTip(tt, r, time.Second)
	if !tt.HasText("Rich cut") || tt.HasText("Plain") {
		t.Errorf("Ribbon: texts %q, want the SuperTip alone", tt.Texts())
	}
}

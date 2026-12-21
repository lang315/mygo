package widget

// The findings of review 3k1 (Ribbon, key tips, QAT, contextual tabs,
// RibbonGallery, Backstage): each row holds the fork's behaviour.

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Finding 1a: in key-tip mode, the letter of a hidden contextual tab is no
// tip that shows: the fork ends the tips on it, as on any other letter, and
// keeps the tab shown. The branch shows the hidden category's tab.
func TestReview3k1HiddenContextualTabLetterEndsTips(t *testing.T) {
	withMac(t, false)
	k := contextKit(t) // Format, of Picture Tools, hidden
	tt := k.tester(800)
	typeTip(tt, ui.KeyF10)
	typeTip(tt, ui.KeyF)
	if got := k.r.Tab(); got != 0 {
		t.Fatalf("F (the hidden Format tab's letter) in tip mode shows tab %d, want 0: a hidden category's tab is not shown", got)
	}
	if got := tipsRead(tt); len(got) != 0 {
		t.Fatalf("after F, tips %v, want none: a letter no tip shows ends them", got)
	}
}

// Finding 1b: a hidden contextual tab takes no letter from the tabs after it.
func TestReview3k1HiddenContextualTabTakesNoLetter(t *testing.T) {
	withMac(t, false)
	k := contextKit(t)
	k.r.AddTab("Fonts").AddGroup("Faces").AddSmall(ToolButton("Serif"))
	tt := k.tester(800)
	typeTip(tt, ui.KeyF10)
	if got := tipsRead(tt)["Fonts"]; got != "F" {
		t.Fatalf("the Fonts tab's tip is %q, want F: the hidden Format tab shows no tip and takes no letter", got)
	}
}

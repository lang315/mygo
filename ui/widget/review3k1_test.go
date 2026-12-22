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

// Finding 2a: Backstage.Show on a disabled ribbon. The fork builds the
// Backstage over the form whatever the ribbon's state (as an app showing its
// start page with the ribbon's commands off); the branch keeps it closed in
// sight, IsOpen true and nothing drawn, as it reads the ribbon's Available.
func TestReview3k1BackstageShowsOverADisabledRibbon(t *testing.T) {
	k := newStageKit(t)
	k.r.SetDisabled(true)
	k.tt.Frame()
	k.s.Show()
	k.tt.Frame()
	if _, ok := k.stage(); !ok || !k.s.IsOpen() {
		t.Fatalf("Show on a disabled ribbon: open %v, shows %v; want it open and drawn", k.s.IsOpen(), ok)
	}
}

// Finding 2b: Ctrl+F1 on a disabled ribbon. The fork's is a window shortcut
// whatever the ribbon's state; the branch's takes the key only while the
// ribbon's column is Available, which a disabled one is not.
func TestReview3k1CtrlF1CollapsesADisabledRibbon(t *testing.T) {
	k := newRibbonKit(t)
	k.r.SetDisabled(true)
	tt := k.tester(800)
	tt.Key(ui.Ctrl, ui.KeyF1)
	tt.Frame()
	if !k.r.Collapsed() {
		t.Fatal("Ctrl+F1 left a disabled ribbon expanded; the fork collapses it")
	}
}

// Finding 2c: a disabled ribbon's Quick Access Toolbar, with a header bar.
// The fork draws it in the title bar whatever the ribbon's state; the branch
// draws it above the tabs (the window.shows shortcut: Available is false for
// a disabled element).
func TestReview3k1DisabledRibbonKeepsItsToolbarInTheHeaderBar(t *testing.T) {
	r := Ribbon().AddTab("One").AddGroup("G").AddSmall(ToolButton("A")).AddQuickAccess(ToolButton("Save").SetIcon(chevronDown))
	r.SetDisabled(true)
	f := NewForm("Off", 800, 500).SetContent(VBox(0).Add(r))
	f.UseHeaderBar("")
	tt := ui.NewTester(f.view, 800, 500)
	tt.SetTitleBar(windowsBar)
	for range 3 {
		tt.Frame()
	}
	title, save := nodeOf(t, tt, ui.RoleText, "Off").Bounds, rnode(t, tt, "Save")
	if cy := save.Y + save.H/2; cy < title.Y || cy > title.Y+title.H {
		t.Fatalf("a disabled ribbon: Save %v is not in the title bar (the title %v)", save, title)
	}
}

// Finding 3a: a Quick Access Toolbar button keeps its button's tooltip. The
// fork builds the button itself in the toolbar; the branch builds a face of
// its own, with no tooltip (nor SuperTip, style).
func TestReview3k1QATButtonKeepsItsTooltip(t *testing.T) {
	k := newQATKit(t)
	k.undo.SetTooltip("Undo typing")
	k.r.AddQuickAccess(k.undo) // Undo is in the toolbar alone, not a command
	tt := k.tester(800)
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Name == "Undo" {
			if a.Description != "Undo typing" {
				t.Fatalf("the toolbar's Undo reads description %q, want its tooltip %q", a.Description, "Undo typing")
			}
			return
		}
	}
	t.Fatal("no Undo in the toolbar")
}

// Finding 3b: a toggle in the toolbar reads as checked while on. The fork's
// is the toggle itself; the branch's face is a plain button.
func TestReview3k1QATToggleReadsChecked(t *testing.T) {
	k := newQATKit(t)
	k.r.AddQuickAccess(k.bold)
	k.bold.SetChecked(true)
	tt := k.tester(800)
	tt.Frame()
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Name == "Bold" {
			n++
			if !a.Checked {
				t.Fatalf("a Bold (%v, bounds %v) does not read checked while on", a.Role, a.Bounds)
			}
		}
	}
	if n != 2 {
		t.Fatalf("%d Bold nodes, want 2: the group's and the toolbar's", n)
	}
}

// Finding 3c: and its SuperTip, which assistive technology reads as the
// description in place of the tooltip, as the group's Undo does.
func TestReview3k1QATButtonKeepsItsSuperTip(t *testing.T) {
	k := newQATKit(t)
	k.undo.SetTooltip("Undo typing").SetSuperTip(SuperTip{Title: "Undo, richly"})
	k.r.AddQuickAccess(k.undo)
	tt := k.tester(800)
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Name == "Undo" {
			if a.Description != "Undo, richly" {
				t.Fatalf("the toolbar's Undo reads description %q, want its SuperTip's %q", a.Description, "Undo, richly")
			}
			return
		}
	}
	t.Fatal("no Undo in the toolbar")
}

// Finding 4: a ribbon tab's Alt+letter is one of the form's access keys. With
// a button of the same letter, the fork moves the focus between the two and
// runs neither, as WinForms does with two controls of one key; the branch's
// tab has a shortcut of its own beside the form's mnemonics, and one of the
// two acts.
func TestReview3k1RibbonTabSharesAltLetterWithAButton(t *testing.T) {
	withMac(t, false)
	clicks := make(chan struct{}, 4)
	r := Ribbon().AddTab("Home").AddGroup("G").AddLarge(ToolButton("Paste").SetIcon(chevronDown))
	f := NewForm("m", 800, 400).SetContent(VBox(0).Add(r, Button("&Help").OnClick(func() { clicks <- struct{}{} })))
	tt := ui.NewTester(f.view, 800, 400)
	tt.Frame()
	tt.Key(ui.Alt, ui.KeyH)
	tt.Frame()
	Update(func() {})
	tt.Frame()
	clicked := len(clicks)
	if tips := tipsRead(tt); clicked != 0 || len(tips) != 0 {
		t.Fatalf("Alt+H, taken by the Home tab and the &Help button: Help clicked %d times, tips %v; want neither to act, the focus moving between them", clicked, tips)
	}
}

// Finding 5: F10 with nothing focused, then Escape. The fork gives the focus
// back only to a control that had it, so the tab the tips focused keeps it
// (the arrows then move along the tabs); the branch takes the focus off the
// ribbon.
func TestReview3k1EscapeLeavesTheTabFocusedWhenNothingWas(t *testing.T) {
	_, tt := tipKit(t)
	typeTip(tt, ui.KeyF10)
	typeTip(tt, ui.KeyEscape)
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Focused {
			if a.Name != "Home" {
				t.Fatalf("after F10 and Escape %q has the focus, want the Home tab", a.Name)
			}
			return
		}
	}
	t.Fatal("after F10 and Escape nothing has the focus; the fork leaves it on the Home tab")
}

// Finding 6: on a collapsed ribbon, a press on a tab released off it (a
// press the user takes back by dragging away) is no click: the fork keeps the
// ribbon collapsed. The branch expands it on the press.
func TestReview3k1PressOnATabReleasedOffItExpandsNothing(t *testing.T) {
	k := newRibbonKit(t)
	k.r.SetCollapsed(true)
	tt := k.tester(800)
	h := rnode(t, tt, "Home")
	tt.Press(ui.Point{X: h.X + h.W/2, Y: h.Y + h.H/2}, 0)
	tt.Frame()
	tt.Release(ui.Point{X: 700, Y: 300})
	tt.Frame()
	if !k.r.Collapsed() {
		t.Fatal("a press on Home released off it expanded the collapsed ribbon; the fork expands it on a click only")
	}
}

// Finding 7: F10 in a form with two ribbons shows the first one's tips in the
// fork (keyTipsHook: the first ribbon of the form to build); the branch's
// ribbons each register F10, and the last registered takes it.
func TestReview3k1F10GoesToTheFirstRibbon(t *testing.T) {
	withMac(t, false)
	a := Ribbon().AddTab("Alpha").AddGroup("G").AddLarge(ToolButton("One").SetIcon(chevronDown))
	b := Ribbon().AddTab("Beta").AddGroup("G").AddLarge(ToolButton("Two").SetIcon(chevronDown))
	f := NewForm("m", 800, 400).SetContent(VBox(0).Add(a, b))
	tt := ui.NewTester(f.view, 800, 400)
	tt.Frame()
	tt.Key(0, ui.KeyF10)
	tt.Frame()
	if got := tipsRead(tt); len(got) != 1 || got["Alpha"] != "A" {
		t.Fatalf("F10 with two ribbons: tips %v, want the first ribbon's, map[Alpha:A]", got)
	}
}

// Finding 8: two ribbons with toolbars in a form with a header bar. The first
// has the header bar; once it hides, the fork gives the header bar to the
// other (endQAT frees it, the next ribbon to build takes it). The branch's
// second ribbon found the host taken and keeps its toolbar above its own tabs
// until it shows again (the claim shortcut).
func TestReview3k1QATHeaderGoesToTheOtherRibbon(t *testing.T) {
	r1 := Ribbon().AddTab("One").AddGroup("G").AddSmall(ToolButton("A")).AddQuickAccess(ToolButton("Save").SetIcon(chevronDown))
	r2 := Ribbon().AddTab("Two").AddGroup("G").AddSmall(ToolButton("B")).AddQuickAccess(ToolButton("Print").SetIcon(chevronDown))
	f := NewForm("Two", 800, 500).SetContent(VBox(0).Add(r1, r2))
	f.UseHeaderBar("")
	tt := ui.NewTester(f.view, 800, 500)
	tt.SetTitleBar(windowsBar)
	tt.Frame()
	r1.SetVisible(false)
	for range 4 {
		tt.Frame()
	}
	title, prt := nodeOf(t, tt, ui.RoleText, "Two").Bounds, rnode(t, tt, "Print")
	if cy := prt.Y + prt.H/2; cy < title.Y || cy > title.Y+title.H {
		t.Fatalf("the first ribbon hidden, Print %v is not in the title bar (the title %v)", prt, title)
	}
}

// Finding 9: AddQuickAccess promises the toolbar in the title bar's start
// area "when the form has a HeaderBar". The fork reads the form's header bar
// in each build, so a header bar the form gets after it showed takes the
// toolbar; the branch reads it once as the ribbon shows (the hostIn shortcut),
// and keeps the toolbar above the tabs.
func TestReview3k1QATMovesToAHeaderBarGivenLater(t *testing.T) {
	r := Ribbon().AddTab("One").AddGroup("G").AddSmall(ToolButton("A")).AddQuickAccess(ToolButton("Save").SetIcon(chevronDown))
	f := NewForm("Late", 800, 500).SetContent(VBox(0).Add(r))
	tt := ui.NewTester(f.view, 800, 500)
	tt.SetTitleBar(windowsBar)
	tt.Frame()
	f.UseHeaderBar("")
	for range 4 {
		tt.Frame()
	}
	title, save := nodeOf(t, tt, ui.RoleText, "Late").Bounds, rnode(t, tt, "Save")
	if cy := save.Y + save.H/2; cy < title.Y || cy > title.Y+title.H {
		t.Fatalf("a header bar given after the form showed: Save %v is not in the title bar (the title %v)", save, title)
	}
}

// Finding 10: SetItems from another goroutine while the gallery builds. The
// fork builds the gallery under mu, whole; the branch reads the items' count
// (galleryShape) and then each item (g.items[i]) under separate locks, so a
// SetItems that shortens the items in between indexes past their end on the
// window's thread: "index out of range". The interleaving is not forced: the
// test repeats it a fixed number of times (40000 SetItems), and hangs on the
// branch: the panic leaves mu locked. Run it with -timeout 20s.
func TestReview3k1GallerySetItemsFromAGoroutineWhileItBuilds(t *testing.T) {
	k := newGalleryKit(t, 40)
	k.openDropDown(t)
	long, short := galleryItems(40), galleryItems(1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 40000 {
			if i%2 == 0 {
				k.g.SetItems(long)
			} else {
				k.g.SetItems(short)
			}
		}
	}()
	for {
		select {
		case <-done:
			k.tt.Frame()
			return
		default:
			k.tt.Frame()
		}
	}
}

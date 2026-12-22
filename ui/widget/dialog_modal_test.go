package widget

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// focusedNode returns the node with the keyboard focus in fw's view, and
// whether there is one.
func focusedNode(fw *fake.Window) (platform.AccessNode, bool) {
	var tree *platform.AccessTree
	mygo.RunOnMain(func() {
		s := fw.FakeSurface()
		s.Send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
		s.Frame()
		tree, _ = s.Accessibility()
	})
	if tree == nil || tree.Focus == 0 {
		return platform.AccessNode{}, false
	}
	for _, n := range tree.Nodes {
		if n.ID == tree.Focus {
			return n, true
		}
	}
	return platform.AccessNode{}, false
}

// A dialog over a parent form is a modal child of the form's window (the
// system gives the owner no input while it is up), Escape cancels it, and
// once the owner's window has the focus back, the control the user gave it
// to has it again: for Dialog, ColorDialog and FontDialog.
func TestDialogsOverAParentAreModalEscapeCancelsAndFocusGoesBack(t *testing.T) {
	for _, c := range []struct {
		name string
		run  func(p *Form, title string) bool // reports what the dialog answered
	}{
		{"Dialog", func(p *Form, title string) bool {
			NewDialog(p, title, "", 300, 200, Button("Done")).Run()
			return false // Run has no answer: it returns as the dialog closes
		}},
		{"ColorDialog", func(p *Form, title string) bool {
			return ColorDialog().SetColor(style.Hex("#123456")).SetTitle(title).ShowDialog(p)
		}},
		{"FontDialog", func(p *Form, title string) bool {
			return FontDialog().SetTitle(title).ShowDialog(p)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			owner := "Owner of " + c.name
			title := "Modal " + c.name
			p := NewForm(owner, 600, 400).SetContent(VBox(4).Add(
				TextBox().SetText("first").Focus(),
				TextBox().SetText("second"),
			))
			p.Show()
			t.Cleanup(p.Close)
			pfw := waitFake(t, owner)
			mygo.RunOnMain(pfw.Focus)
			frame(pfw)
			key(pfw, platform.KeyTab) // the user moves the focus: nothing the app set
			before, ok := focusedNode(pfw)
			if !ok || before.Value != "second" {
				t.Fatalf("the owner's focus before the dialog: %v %+v", ok, before)
			}

			answered := runAsync(func() bool { return c.run(p, title) })
			dfw := waitFake(t, title)
			if !dfw.Opts.Modal || dfw.Opts.Parent != platform.Window(pfw) {
				t.Fatalf("not a modal child of the owner: Modal %v, Parent %v", dfw.Opts.Modal, dfw.Opts.Parent)
			}
			// The system moves the focus to the dialog.
			mygo.RunOnMain(func() { pfw.Blur(); dfw.Focus() })
			frame(dfw)
			key(dfw, platform.KeyEscape)
			if received(t, answered) {
				t.Fatal("Escape accepted the dialog")
			}
			if !dfw.IsClosed() {
				t.Fatal("Escape left the dialog open")
			}
			// The system gives the owner's window the focus back.
			mygo.RunOnMain(pfw.Focus)
			after, ok := focusedNode(pfw)
			if !ok || after.ID != before.ID || after.Value != "second" {
				t.Fatalf("the owner's focus after the dialog: %v %+v, was %+v", ok, after, before)
			}
		})
	}
}

package skin

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget/tw"
)

// Classic passes Check with its own palettes.
func TestClassicCheck(t *testing.T) {
	if err := Classic.Check(); err != nil {
		t.Errorf("Classic.Check(): %v", err)
	}
	if err := Classic.WithPalette(ClassicSlate).Check(); err != nil {
		t.Errorf("Classic.WithPalette(ClassicSlate).Check(): %v", err)
	}
	if f := Classic.textFloor(); f != 4.5 {
		t.Errorf("Classic's text floor is %v, want 4.5", f)
	}
}

// Classic's palettes are its own: Indigo, its default, and Slate.
func TestClassicPalettes(t *testing.T) {
	var names []string
	for _, p := range Classic.Palettes() {
		names = append(names, p.Name())
	}
	if !slices.Equal(names, []string{"Indigo", "Slate"}) {
		t.Errorf("Classic.Palettes() are %q, want Indigo and Slate", names)
	}
	if Classic.Palette() != ClassicIndigo {
		t.Errorf("Classic.Palette() is %v, want ClassicIndigo", Classic.Palette().Name())
	}
	if Classic.Palettes()[0] != ClassicIndigo || Classic.Palettes()[1] != ClassicSlate {
		t.Errorf("Classic.Palettes() are not ClassicIndigo and ClassicSlate")
	}
	if Classic.Tokens(false).Accent.Base == Calm.WithPalette(Indigo).Tokens(false).Accent.Base {
		t.Errorf("ClassicIndigo is Calm's Indigo")
	}
}

// Every class of Classic's looks is one tw knows.
func TestClassicLooksParse(t *testing.T) {
	l := Classic.Looks()
	for name, cl := range map[string]string{"Button": l.Button, "ToolButton": l.ToolButton, "GroupBox": l.GroupBox,
		"TabStrip": l.TabStrip, "TabHeader": l.TabHeader, "GridHeader": l.GridHeader} {
		if cl == "" {
			t.Errorf("%s has no look", name)
		}
		if _, err := tw.Parse(cl); err != nil {
			t.Errorf("%s %q: %v", name, cl, err)
		}
	}
	if l.CheckBox != "" || l.RadioButton != "" {
		t.Errorf("CheckBox %q and RadioButton %q: a look of theirs boxes their text", l.CheckBox, l.RadioButton)
	}
}

// Classic's values: radii 2 and 3, check boxes 14, no card shadow, and its
// light grays the plan's.
func TestClassicValues(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tk := Classic.Tokens(dark)
		if tk.RadiusControl != 2 || tk.RadiusCard != 3 || tk.CheckSize != 14 {
			t.Errorf("dark=%v: RadiusControl %v, RadiusCard %v, CheckSize %v; want 2, 3, 14", dark, tk.RadiusControl, tk.RadiusCard, tk.CheckSize)
		}
		if tk.CardShadow != (Shadow{}) || tk.PopupShadow == (Shadow{}) {
			t.Errorf("dark=%v: CardShadow %+v, PopupShadow %+v; want none and one", dark, tk.CardShadow, tk.PopupShadow)
		}
	}
	l := Classic.Tokens(false)
	for _, c := range []struct {
		name string
		got  style.Color
		want string
	}{{"Chrome", l.Chrome, "#eef0f3"}, {"Background", l.Background, "#ffffff"}, {"Border", l.Border, "#d0d4da"},
		{"BorderStrong", l.BorderStrong, "#aab0b9"}, {"ControlBorder", l.ControlBorder, "#7d8590"}} {
		if c.got != style.Hex(c.want) {
			t.Errorf("light %s is %v, want %s", c.name, hexOf(c.got), c.want)
		}
	}
	if Classic.Name() != "Classic" {
		t.Errorf("Classic.Name() is %q", Classic.Name())
	}
}

package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// The option the keys or the pointer are on: the accent and AccentText
// without row colors, as before them; RowSelected with Text on it when
// RowSelectedText is zero; both when set. The fork's theme held the row
// colors; on ui 1.0 the skin's tokens do, and the text of a selected row is
// skinhook.RowText's (Text, or Background on a dark RowSelected).
func TestHighlightOf(t *testing.T) {
	th := ui.LightTheme()
	if bg, fg := highlightOf(th); bg != th.Accent || fg != th.AccentText {
		t.Errorf("plain: %v on %v, want AccentText %v on Accent %v", fg, bg, th.AccentText, th.Accent)
	}
	tk := useSkin(t)
	if bg, fg := highlightOf(th); bg != th.Accent || fg != th.AccentText {
		t.Errorf("a skin with no RowSelected: %v on %v, want AccentText %v on Accent %v", fg, bg, th.AccentText, th.Accent)
	}
	tk.RowSelected = style.Hex("#e8f0fd")
	if bg, fg := highlightOf(th); bg != tk.RowSelected || fg != tk.Text {
		t.Errorf("RowSelected alone: %v on %v, want Text %v on %v", fg, bg, tk.Text, tk.RowSelected)
	}
	tk.RowSelected = style.Hex("#102030")
	if want := skinhook.RowText(tk); want != tk.Background {
		t.Fatalf("the row text on %v is %v, want the Background %v: the case cannot tell it from Text", tk.RowSelected, want, tk.Background)
	}
	if bg, fg := highlightOf(th); bg != tk.RowSelected || fg != tk.Background {
		t.Errorf("both: %v on %v, want %v on %v", fg, bg, tk.Background, tk.RowSelected)
	}
}

// Without a skin, the option under the pointer of a drop-down and of an
// editable combo fills with the accent, as before the row colors.
func TestComboHighlightKeepsThePlainAccent(t *testing.T) {
	accent := ui.LightTheme().Accent
	for _, editable := range []bool{false, true} {
		c := ComboBox(Option{"a", "Apple"}, Option{"k", "Kale"})
		if editable {
			c.Editable()
		}
		tt := NewTester(t, c, 300, 200)
		if editable {
			focus(tt.Tester, 1)
			tt.Tester.Key(0, ui.KeyDown)
		} else {
			tt.Find(ByRole(ui.RolePopUpButton)).Click()
		}
		tt.Frame()
		r := tt.Find(ByLabel("Kale").Nth(0)).Bounds() // the option, before its text
		tt.MoveTo(r.Center())
		tt.Frame()
		p := tt.Image().RGBAAt(int(r.X+r.W-6), int(r.Y+r.H/2))
		if got := style.RGB(p.R, p.G, p.B); got != accent {
			t.Errorf("editable %v: the option under the pointer fills %v, want the accent %v", editable, got, accent)
		}
	}
}

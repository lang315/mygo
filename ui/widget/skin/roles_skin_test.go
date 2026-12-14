package skin

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget"
)

// skinRole is a role a skin decides: its widget color, the token it reads,
// and its color in the plain light theme, which sets no ButtonBorder,
// RowHover or RowSelected.
type skinRole struct {
	name  string
	color widget.Color
	token func(*Tokens) style.Color
	plain style.Color
}

var skinRoles = []skinRole{
	{"chrome", widget.RoleChrome, func(t *Tokens) style.Color { return t.Chrome }, style.Hex("#f4f4f5")},                    // Surface
	{"border-strong", widget.RoleBorderStrong, func(t *Tokens) style.Color { return t.BorderStrong }, style.Hex("#d9d9de")}, // Border
	{"control-border", widget.RoleControlBorder, func(t *Tokens) style.Color { return t.ControlBorder }, style.Hex("#8a8a93")},
	{"button-border", widget.RoleButtonBorder, func(t *Tokens) style.Color { return t.ButtonBorder }, style.Hex("#8a8a93")}, // ControlBorder
	{"row-hover", widget.RoleRowHover, func(t *Tokens) style.Color { return t.RowHover }, style.Hex("#e9e9ec")},             // SurfaceHover
	{"row-selected", widget.RoleRowSelected, func(t *Tokens) style.Color { return t.RowSelected }, style.Hex("#2563eb")},    // Accent
	{"info", widget.RoleInfo, func(t *Tokens) style.Color { return t.Info.Base }, style.Hex("#2563eb")},                     // Accent
}

// roleColorSentinel is Calm with its own color, light and dark apart, for
// each token a role reads.
func roleColorSentinel() *Skin {
	l, d := Calm.Tokens(false), Calm.Tokens(true)
	l.Chrome, d.Chrome = style.Hex("#a10001"), style.Hex("#b10001")
	l.BorderStrong, d.BorderStrong = style.Hex("#a20002"), style.Hex("#b20002")
	l.ControlBorder, d.ControlBorder = style.Hex("#a30003"), style.Hex("#b30003")
	l.ButtonBorder, d.ButtonBorder = style.Hex("#a40004"), style.Hex("#b40004")
	l.RowHover, d.RowHover = style.Hex("#a50005"), style.Hex("#b50005")
	l.RowSelected, d.RowSelected = style.Hex("#a60006"), style.Hex("#b60006")
	l.Info.Base, d.Info.Base = style.Hex("#a70007"), style.Hex("#b70007")
	return New("RoleColors", l, d)
}

// roleLabels is a label per role, its background the role, padded so that
// a pixel inside the padding is the background.
func roleLabels() widget.Control {
	box := widget.VBox(4)
	for _, r := range skinRoles {
		box.Add(widget.Label(r.name).Align(widget.Start).Apply(widget.NewStyle().Padding(4).Background(r.color)))
	}
	return box
}

// backgroundOf is the color in the padding of the label text: a corner of its
// background.
func backgroundOf(t *testing.T, tt *widget.Tester, text string) style.Color {
	t.Helper()
	b := tt.Find(widget.ByLabel(text)).Bounds()
	return colorAt(tt.Image(), int(b.X)+1, int(b.Y)+1)
}

// Under a skin, each role paints its token, light and dark.
func TestSkinRolesResolve(t *testing.T) {
	s := roleColorSentinel()
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			tt := showSkin(t, roleLabels(), 300, 400, s, dark, 1)
			tk := s.Tokens(dark)
			for _, r := range skinRoles {
				if got, want := backgroundOf(t, tt, r.name), r.token(&tk); got != want {
					t.Errorf("%s paints %v, want the token's %v", r.name, got, want)
				}
			}
		})
	}
}

// After Use(nil), each role paints the plain theme's nearest field, never
// nothing; a theme that sets ButtonBorder, RowHover and RowSelected, and no
// ControlBorder, gives those.
func TestSkinRolesWithoutSkin(t *testing.T) {
	t.Run("plain", func(t *testing.T) {
		tt := showSkin(t, roleLabels(), 300, 400, roleColorSentinel(), false, 1)
		Use(nil)
		tt.Frame()
		for _, r := range skinRoles {
			if got := backgroundOf(t, tt, r.name); got != r.plain {
				t.Errorf("%s paints %v, want the plain %v", r.name, got, r.plain)
			}
		}
	})
}

type chromeRow struct{ ID, Name string }

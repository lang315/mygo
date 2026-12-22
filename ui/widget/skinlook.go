package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

func init() { skinhook.OnChange(skinChanged) }

// skinChanged tells every window that what the looks take from outside the
// theme changed.
func skinChanged() {
	locked(func() {
		for _, w := range windows {
			w.skinMoved = true
			w.mark()
		}
	})
}

// followSkin gives c the themes of the active skin, now and as the skin or
// the desktop's preferences change. High Contrast and the user's text size
// apply over them; the desktop's accent does not, as the skin has its own.
// With no skin, the window keeps the theme it has; once a skin goes, it
// follows the system's appearance again in ui's themes.
//
// shortcut: a theme the view set of its own (Context.SetTheme) gives way to
// the skin's, as ui tells no one it was set; ask ui for that if an app needs
// both.
func followSkin(c *ui.Context, w *window) {
	type themes struct {
		light, dark *ui.Theme
		prefs       ui.Preferences
	}
	skinned := false
	apply := func(t themes) {
		if t.light == nil {
			if skinned {
				// The second call alone would keep the skin's theme until the
				// system tells its appearance, as ui.Tester never does.
				p := c.Preferences()
				c.SetThemes(ui.LightTheme().WithPreferences(p), ui.DarkTheme().WithPreferences(p))
				c.SetThemes(nil, nil)
			}
			skinned = false
			return
		}
		skinned = true
		c.SetThemes(t.light.WithPreferences(t.prefs), t.dark.WithPreferences(t.prefs))
	}
	get := func() themes {
		w.skin.Get()
		l, d := skinhook.Themes()
		p := c.Preferences()
		p.Accent = style.Color{}
		return themes{l, d, p}
	}
	if l, _ := skinhook.Themes(); l != nil {
		apply(get()) // before the view's first elements take the theme
	}
	ui.Watch(get, func(t, _ themes) { apply(t) })
}

// skinOf returns the active skin's tokens for c's appearance, and the text
// scale the sizes take from them; nil when no skin is on, and the caller
// keeps its plain look. A binding that calls it follows the skin.
func skinOf(c *ui.Context) (*skinhook.Tokens, float32) {
	if w := windowOf(c); w != nil {
		w.skin.Get()
	}
	tk := skinhook.Get(c.Theme().Dark)
	if tk == nil {
		return nil, 1
	}
	scale := c.Preferences().TextScale
	if scale <= 0 {
		scale = 1
	}
	return tk, scale
}

// iconSide is the side of a control's icon in DIPs: the skin's Icon at the
// text scale, or 16 without a skin.
func iconSide(c *ui.Context) float32 {
	if tk, scale := skinOf(c); tk != nil {
		return tk.Icon * scale
	}
	return 16
}

// skinType is the size, at the text scale, and the weight of the skin's role
// of text, for a Dynamic style; without a skin it sets nothing.
func skinType(c *ui.Context, role func(*skinhook.Tokens) skinhook.Type) style.Attr {
	tk, scale := skinOf(c)
	if tk == nil {
		return style.Attr{}
	}
	r := role(tk)
	return style.Of(style.FontSize(r.Size*scale), style.FontWeight(style.Weight(r.Weight)))
}

// textRole is the role of text of a label the widgets make, as a dialog's
// title: the skin's role, or without a skin bold at size. The label's own
// style wins over both.
type textRole struct {
	role func(*skinhook.Tokens) skinhook.Type
	size Size
}

// attr is the role's look, for a Dynamic style.
func (r *textRole) attr(c *ui.Context) style.Attr {
	if tk, _ := skinOf(c); tk != nil {
		return skinType(c, r.role)
	}
	if r.size == Base {
		return style.FontWeight(style.Bold) // the size of the text around it
	}
	return style.Of(style.FontWeight(style.Bold), style.FontSize(sizeScale[r.size]*c.Theme().FontSize))
}

// The roles of a dialog's title, today LG and bold, and of a Fields
// section's heading, bold.
var (
	titleText   = textRole{titleRole, LG}
	headingText = textRole{headingRole, Base}
)

func labelRole(t *skinhook.Tokens) skinhook.Type   { return t.Label }
func captionRole(t *skinhook.Tokens) skinhook.Type { return t.Caption }
func headingRole(t *skinhook.Tokens) skinhook.Type { return t.Heading }
func titleRole(t *skinhook.Tokens) skinhook.Type   { return t.Title }

// checkedLook is the look of a toggle (ui.ToggleFace) that is on, hovered too,
// for a Dynamic style: the theme's pressed face, or under a skin the accent's
// border color as its fill, ringed in the accent, which stands out from one that
// is off as that face does not. The control's own style wins.
func checkedLook(c *ui.Context, on bool) style.Attr {
	if !on {
		return style.Attr{}
	}
	tk, _ := skinOf(c)
	if tk == nil {
		return pressedLook(c, on)
	}
	fill := style.Background(tk.Accent.Border)
	return style.Of(fill, style.BorderWidth(1), style.BorderColor(tk.Accent.Base), style.Hover(fill), style.Pressed(fill))
}

// pressedLook is the look of a toggle that is on, hovered too, for a
// Dynamic style: the theme's pressed face.
func pressedLook(c *ui.Context, on bool) style.Attr {
	if !on {
		return style.Attr{}
	}
	fill := style.Background(c.Theme().SurfacePressed)
	return style.Of(fill, style.Hover(fill), style.Pressed(fill))
}

// checkSized gives e, a check box or a radio button, the skin's CheckSize at
// the text scale; without a skin, while on says it is not checked, its box is
// in the controls' outline, as the fork's.
func checkSized(c *ui.Context, e ui.Element, on func() bool) ui.Element {
	return e.FaceStyle(style.Dynamic(func() style.Attr {
		tk, scale := skinOf(c)
		if tk == nil {
			if on() {
				return style.Attr{} // ui's fill, without a border
			}
			return style.BorderColor(skinRole(roleControlBorder, c.Theme()))
		}
		if tk.CheckSize <= 0 {
			return style.Attr{}
		}
		return style.Of(style.Width(tk.CheckSize*scale), style.Height(tk.CheckSize*scale))
	}))
}

// controlHeight is a control's least height under the skin, its
// ControlHeight at the text scale, for a Dynamic style that follows the
// control. A height or a least height the control sets itself, or the skin's
// look for it, wins in either direction, over ui's own least height too.
func (b *core) controlHeight(c *ui.Context) style.Attr {
	mu.Lock()
	set := b.style.set
	if look := b.lookStyle(); look != nil {
		set |= look.set
	}
	mu.Unlock()
	if set&(pHeight|pMinHeight) == pHeight {
		return style.MinHeight(0)
	}
	if set&pMinHeight != 0 {
		return style.Attr{}
	}
	return partHeight(c)
}

// partHeight is the least height of a button or a box that is a part of a
// control, the skin's ControlHeight at the text scale, whatever height the
// control has.
func partHeight(c *ui.Context) style.Attr {
	tk, scale := skinOf(c)
	if tk == nil || tk.ControlHeight <= 0 {
		return style.Attr{}
	}
	return style.MinHeight(style.Px(tk.ControlHeight * scale))
}

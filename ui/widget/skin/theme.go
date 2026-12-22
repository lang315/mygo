package skin

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// themeOf returns the ui.Theme the tokens make in one appearance: the
// fields a theme has, from the tokens, and the rest from LightTheme or
// DarkTheme. What a theme has no field for, as the heights of controls and
// the colors of rows, the controls take from the tokens themselves.
func themeOf(t *skinhook.Tokens, dark bool) *ui.Theme {
	th := ui.LightTheme()
	if dark {
		th = ui.DarkTheme()
	}
	th.Dark = dark
	th.Background = t.Background
	th.Surface = t.Surface
	th.SurfaceHover = t.SurfaceHover
	th.SurfacePressed = t.SurfacePressed
	th.Border = t.Border
	th.BorderStrong = t.ControlBorder // the outline of ui's check boxes and radio buttons
	th.Text = t.Text
	th.TextMuted = t.TextMuted
	th.Accent, th.AccentHover, th.AccentPressed = t.Accent.Base, t.Accent.Hover, t.Accent.Pressed
	th.AccentText = t.Accent.On
	th.Danger = t.Danger.Base
	th.Warning = t.Warning.Base
	th.Success = t.Success.Base
	th.Selection = t.Selection
	th.Focus = t.Accent.Base
	th.Radius = t.RadiusControl
	th.FontSize = t.FontSize
	th.Font = t.Font
	th.Scrollbar = t.Text.Alpha(0.32)
	if dark {
		th.Scrollbar = t.Text.Alpha(0.35)
	}
	th.Inverse, th.InverseText = t.Text, t.Background
	th.FocusRingWidth, th.FocusRingOffset = t.FocusRingWidth, t.FocusRingOffset
	th.ScrollbarWidth, th.ScrollbarStyle = t.ScrollbarWidth, t.ScrollbarStyle
	return th
}

func init() { skinhook.RowText = rowText }

// rowText is the text of a selected row: Text, or Background where that
// reads better on RowSelected, as on a skin whose selected rows are
// inverted (HighContrast's).
func rowText(t *skinhook.Tokens) style.Color {
	if ratio(t, t.Background, t.RowSelected) > ratio(t, t.Text, t.RowSelected) {
		return t.Background
	}
	return t.Text
}

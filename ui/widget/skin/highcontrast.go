package skin

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// HighContrast is for users who need text to stand out, without the
// system's own High Contrast (which still applies over any skin): text at
// 7:1 or more, no muted text, every control outlined 2 DIPs wide, a 3 DIP
// focus ring and no shadows. Dark is black and white with a yellow accent,
// light white and black with a navy one, the sizes Calm's. A selected row is
// inverted (black text on cyan in dark, white on purple in light); selected
// text in an input is a tint of those colors the text reads on, not
// inverted. It has no palettes: WithPalette and WithAccent still work, and
// Check reports what falls under 7:1.
var HighContrast = &Skin{name: "HighContrast", lazy: &lazySkin{build: func() *Skin {
	return &Skin{name: "HighContrast", light: highContrastLight(), dark: highContrastDark(), floor: 7,
		looks: highContrastLooks, parsed: parseLooks(highContrastLooks), flatStatus: true}
}}}

// highContrastLooks outline every control 2 DIPs wide. A check box's and a
// radio button's look would box their text, so they keep ui's outline.
var highContrastLooks = Looks{
	Button:     "border-2 border-button",
	ToolButton: "border-2 border-button",
	Field:      "border-2 border-control",
	ComboBox:   "border-2 border-control",
	GroupBox:   "border-2 border-strong",
	Card:       "border-2 border-strong",
	// Status text on Surface, framed in the family's border: no subtle fills.
	Badge:   "bg-surface border-2 border-status",
	InfoBar: "bg-surface border-2 border-status",
}

// highContrastDark and highContrastLight are HighContrast's tokens, made
// when it is first used.
func highContrastDark() skinhook.Tokens {
	return skinhook.Tokens{
		Chrome:          style.Hex("#000000"),
		Background:      style.Hex("#000000"),
		Border:          style.Hex("#ffffff"),
		BorderStrong:    style.Hex("#ffffff"),
		Text:            style.Hex("#ffffff"),
		TextMuted:       style.Hex("#ffffff"),
		TextPlaceholder: style.Hex("#c8c8c8"),
		Surface:         style.Hex("#000000"),
		SurfaceHover:    style.Hex("#262626"),
		SurfacePressed:  style.Hex("#404040"),
		ButtonBorder:    style.Hex("#ffffff"),
		ControlBorder:   style.Hex("#ffffff"),
		Selection:       style.Hex("#095259"), // #1aebff at 35% over black, opaque: it shows on the cyan row too
		RowHover:        style.Hex("#1a1a1a"),
		RowSelected:     style.Hex("#1aebff"),
		Accent:          DarkFamily(style.Hex("#ffff00"), style.Hex("#ffff66"), style.Hex("#e6e600"), style.Hex("#ffff00"), style.Hex("#000000")),
		Info:            flatStatus(DarkFamily(style.Hex("#1aebff"), style.Hex("#66f2ff"), style.Hex("#00d0e6"), style.Hex("#1aebff"), style.Hex("#000000"))),
		Success:         flatStatus(DarkFamily(style.Hex("#3ff23f"), style.Hex("#6ff56f"), style.Hex("#2fd02f"), style.Hex("#3ff23f"), style.Hex("#000000"))),
		Warning:         flatStatus(DarkFamily(style.Hex("#ffff00"), style.Hex("#ffff66"), style.Hex("#e6e600"), style.Hex("#ffff00"), style.Hex("#000000"))),
		Danger:          flatStatus(DarkFamily(style.Hex("#ff6b6b"), style.Hex("#ff8f8f"), style.Hex("#ff4d4d"), style.Hex("#ff8f8f"), style.Hex("#000000"))),
		Chart: [8]style.Color{style.Hex("#60a5fa"), style.Hex("#4ade80"), style.Hex("#fb923c"), style.Hex("#c084fc"),
			style.Hex("#22d3ee"), style.Hex("#f472b6"), style.Hex("#facc15"), style.Hex("#9ca3af")},
		ControlHeight: 36, RowHeight: 30, HeaderHeight: 30, SettingsRowHeight: 56,
		TabHeight: 40, MenuBarStripHeight: 34, MenuBarItemHeight: 28,
		RadiusControl: 6, RadiusCard: 10,
		ToolbarPadTop: 10, ToolbarPadBottom: 12, ToolbarGap: 10, ToolbarGroupGap: 12,
		Icon: 16, ToolbarIcon: 17, CheckSize: 15, SwitchWidth: 40, SwitchHeight: 22,
		FontSize:       13,
		Caption:        skinhook.Type{Size: 11, Weight: 400},
		Label:          skinhook.Type{Size: 12, Weight: 600},
		Heading:        skinhook.Type{Size: 15, Weight: 600},
		Title:          skinhook.Type{Size: 20, Weight: 600},
		FocusRingWidth: 3, FocusRingOffset: 1,
	}
}

// flatStatus is a dark status family as High Contrast draws it: on black, not
// on a tint of the base (which a selected cyan row would show through), and
// framed in the base itself.
func flatStatus(f skinhook.Family) skinhook.Family {
	f.Subtle, f.Border = style.Hex("#000000"), f.Base
	return f
}

func highContrastLight() skinhook.Tokens {
	return skinhook.Tokens{
		Chrome:          style.Hex("#ffffff"),
		Background:      style.Hex("#ffffff"),
		Border:          style.Hex("#000000"),
		BorderStrong:    style.Hex("#000000"),
		Text:            style.Hex("#000000"),
		TextMuted:       style.Hex("#000000"),
		TextPlaceholder: style.Hex("#4d4d4d"),
		Surface:         style.Hex("#ffffff"),
		SurfaceHover:    style.Hex("#e6e6e6"),
		SurfacePressed:  style.Hex("#cccccc"),
		ButtonBorder:    style.Hex("#000000"),
		ControlBorder:   style.Hex("#000000"),
		Selection:       style.Hex("#b9a6cc"), // #37006e at 35% over white, opaque: it shows on the purple row too
		RowHover:        style.Hex("#f0f0f0"),
		RowSelected:     style.Hex("#37006e"),
		Accent:          LightFamily(style.Hex("#00009f"), style.Hex("#0000c8"), style.Hex("#000080"), style.Hex("#00009f")),
		Info:            LightFamily(style.Hex("#00009f"), style.Hex("#0000c8"), style.Hex("#000080"), style.Hex("#00009f")),
		Success:         LightFamily(style.Hex("#005a00"), style.Hex("#004a00"), style.Hex("#003a00"), style.Hex("#005a00")),
		Warning:         LightFamily(style.Hex("#6b4100"), style.Hex("#5a3700"), style.Hex("#4a2d00"), style.Hex("#6b4100")),
		Danger:          LightFamily(style.Hex("#a00000"), style.Hex("#880000"), style.Hex("#700000"), style.Hex("#a00000")),
		Chart: [8]style.Color{style.Hex("#2563eb"), style.Hex("#16a34a"), style.Hex("#ea580c"), style.Hex("#9333ea"),
			style.Hex("#0891b2"), style.Hex("#db2777"), style.Hex("#a16207"), style.Hex("#4b5563")},
		ControlHeight: 36, RowHeight: 30, HeaderHeight: 30, SettingsRowHeight: 56,
		TabHeight: 40, MenuBarStripHeight: 34, MenuBarItemHeight: 28,
		RadiusControl: 6, RadiusCard: 10,
		ToolbarPadTop: 10, ToolbarPadBottom: 12, ToolbarGap: 10, ToolbarGroupGap: 12,
		Icon: 16, ToolbarIcon: 17, CheckSize: 15, SwitchWidth: 40, SwitchHeight: 22,
		FontSize:       13,
		Caption:        skinhook.Type{Size: 11, Weight: 400},
		Label:          skinhook.Type{Size: 12, Weight: 600},
		Heading:        skinhook.Type{Size: 15, Weight: 600},
		Title:          skinhook.Type{Size: 20, Weight: 600},
		FocusRingWidth: 3, FocusRingOffset: 1,
	}
}

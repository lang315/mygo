package skin

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Calm is a calm light ground with the accent only on what acts or is
// chosen: the primary action, the selection, the open tab and checked
// controls; green, amber and red only in status. Controls are 36 DIPs
// high and table rows 30. Its palette is Blue; Palettes lists the others
// made for it.
var Calm = (&Skin{name: "Calm", light: calmLight, dark: calmDark,
	palettes: []*Palette{Blue, Cham, Indigo, Ink, Teal}}).WithPalette(Blue)

// calmLight and calmDark are Calm's tokens but those its palette decides.
var calmLight = skinhook.Tokens{
	Chrome:          style.Hex("#f4f5f7"),
	Background:      style.Hex("#ffffff"),
	Border:          style.Hex("#e4e7eb"),
	BorderStrong:    style.Hex("#d5d9df"),
	Text:            style.Hex("#1a1d21"),
	TextMuted:       style.Hex("#565d68"),
	TextPlaceholder: style.Hex("#6b7280"),
	Surface:         style.Hex("#ffffff"),
	SurfaceHover:    style.Hex("#eaedf1"),
	SurfacePressed:  style.Hex("#dfe3e9"),
	ButtonBorder:    style.Hex("#d2d7de"),
	ControlBorder:   style.Hex("#838a94"),
	RowHover:        style.Hex("#f5f7fa"),
	Success: skinhook.Family{Base: style.Hex("#1e7b34"), Hover: style.Hex("#196a2c"), Pressed: style.Hex("#145a25"),
		Subtle: style.Hex("#e6f5ea"), Border: style.Hex("#b7e1c2"), Text: style.Hex("#1d6b31"), On: style.Hex("#ffffff")},
	Warning: skinhook.Family{Base: style.Hex("#b45309"), Hover: style.Hex("#9a4708"), Pressed: style.Hex("#803b07"),
		Subtle: style.Hex("#fdf1dc"), Border: style.Hex("#f3d39a"), Text: style.Hex("#7d4a00"), On: style.Hex("#ffffff")},
	Danger: skinhook.Family{Base: style.Hex("#c42b1c"), Hover: style.Hex("#a82418"), Pressed: style.Hex("#8c1e14"),
		Subtle: style.Hex("#fcebea"), Border: style.Hex("#f2b8b2"), Text: style.Hex("#a8261b"), On: style.Hex("#ffffff")},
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
	CardShadow:     skinhook.Shadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.04)},
	PopupShadow:    skinhook.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)},
	FocusRingWidth: 2, FocusRingOffset: 1,
}

var calmDark = skinhook.Tokens{
	Chrome:          style.Hex("#1d1f23"),
	Background:      style.Hex("#15171a"),
	Border:          style.Hex("#2a2e34"),
	BorderStrong:    style.Hex("#353a42"),
	Text:            style.Hex("#e7e9ec"),
	TextMuted:       style.Hex("#a6adb7"),
	TextPlaceholder: style.Hex("#8e96a1"),
	Surface:         style.Hex("#262a30"),
	SurfaceHover:    style.Hex("#2d3239"),
	SurfacePressed:  style.Hex("#343a42"),
	ButtonBorder:    style.Hex("#3a4048"),
	ControlBorder:   style.Hex("#79818c"),
	RowHover:        style.Hex("#1c1f23"),
	Success: skinhook.Family{Base: style.Hex("#3fb860"), Hover: style.Hex("#52c771"), Pressed: style.Hex("#2f9d4e"),
		Subtle: style.Hex("#34c759").Alpha(0.14), Border: style.Hex("#34c759").Alpha(0.35), Text: style.Hex("#7fd99a"), On: style.Hex("#0b1220")},
	Warning: skinhook.Family{Base: style.Hex("#e8a33a"), Hover: style.Hex("#f0b45a"), Pressed: style.Hex("#cf8f2c"),
		Subtle: style.Hex("#f5a623").Alpha(0.15), Border: style.Hex("#f5a623").Alpha(0.35), Text: style.Hex("#f5c271"), On: style.Hex("#1a1205")},
	Danger: skinhook.Family{Base: style.Hex("#ff6b5e"), Hover: style.Hex("#ff8378"), Pressed: style.Hex("#e85a4e"),
		Subtle: style.Hex("#ff5c4d").Alpha(0.15), Border: style.Hex("#ff5c4d").Alpha(0.35), Text: style.Hex("#ff9a90"), On: style.Hex("#1a0a08")},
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
	PopupShadow:    skinhook.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}, // the drop-downs' shadow before skins
	FocusRingWidth: 2, FocusRingOffset: 1,
}

package skin

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Classic is for screens full of data and users who know WinForms: small
// corners (2 on controls, 3 on cards), outlined buttons and group boxes,
// boxed tabs whose open one joins its page, grid headers filled with the
// chrome and divided by lines, check boxes of 14, flat tool buttons
// outlined on hover, and no shadows but under drop-downs. Its grays are a
// little cooler than Calm's. It is Compact by default: controls 30 DIPs
// high and rows 26. Its palette is ClassicIndigo; Palettes lists
// ClassicSlate too.
var Classic = &Skin{name: "Classic", lazy: &lazySkin{build: func() *Skin {
	return (&Skin{name: "Classic", light: classicLight(), dark: classicDark(), density: Compact,
		palettes: []*Palette{ClassicIndigo, ClassicSlate}}).WithPalette(ClassicIndigo).WithLooks(classicLooks)
}}}

// Classic's palettes: Indigo, a deep indigo of its own, less violet than
// Calm's; Slate, a blue-gray, whose Info is Teal's blue, since a gray sits
// too near the status colors for a red-green color-blind eye.
var (
	ClassicIndigo = &Palette{name: "Indigo", lazy: &lazyPalette{build: func() *Palette {
		return NewPalette("Indigo",
			LightFamily(style.Hex("#3949ab"), style.Hex("#303f9f"), style.Hex("#283593"), style.Hex("#303f9f")),
			DarkFamily(style.Hex("#8c9eff"), style.Hex("#a3b1ff"), style.Hex("#7986f0"), style.Hex("#b8c3ff"), style.Hex("#0b0f2a")))
	}}}
	ClassicSlate = &Palette{name: "Slate", lazy: &lazyPalette{build: func() *Palette {
		return NewPalette("Slate",
			LightFamily(style.Hex("#44607a"), style.Hex("#3a5268"), style.Hex("#31465a"), style.Hex("#3a5268")),
			DarkFamily(style.Hex("#8fa8c0"), style.Hex("#a3b8cc"), style.Hex("#7c95ad"), style.Hex("#b5c7d8"), style.Hex("#0b1220"))).
			withInfo(Teal.light.info, Teal.dark.info)
	}}}
)

var classicLooks = Looks{
	Button:     "border border-button rounded-sm",
	ToolButton: "border border-transparent hover:border-button",
	GroupBox:   "border border-strong rounded-sm",
	// The strip draws no line under it: each closed tab draws its own bottom
	// edge, and the open one has none, so it opens into its page.
	TabStrip:   "bg-chrome border-b-0",
	TabHeader:  "border border-strong px-3 bg-chrome text-muted selected:border-b-0 selected:bg-default selected:text-default",
	GridHeader: "bg-chrome border-r border-strong font-semibold",
	Badge:      "rounded-sm border border-status",
	InfoBar:    "border border-status rounded-sm",
}

// classicLight and classicDark are Classic's tokens but those its palette
// decides, made when Classic is first used.
func classicLight() skinhook.Tokens {
	return skinhook.Tokens{
		Chrome:          style.Hex("#eef0f3"),
		Background:      style.Hex("#ffffff"),
		Border:          style.Hex("#d0d4da"),
		BorderStrong:    style.Hex("#aab0b9"),
		Text:            style.Hex("#1a1d21"),
		TextMuted:       style.Hex("#545b66"),
		TextPlaceholder: style.Hex("#6b7280"),
		Surface:         style.Hex("#ffffff"),
		SurfaceHover:    style.Hex("#e2e6eb"),
		SurfacePressed:  style.Hex("#d5dae1"),
		ButtonBorder:    style.Hex("#aab0b9"),
		ControlBorder:   style.Hex("#7d8590"),
		RowHover:        style.Hex("#f3f5f8"),
		Success:         calmLight.Success,
		Warning:         calmLight.Warning,
		Danger:          calmLight.Danger,
		Chart:           calmLight.Chart,
		ControlHeight:   36, RowHeight: 30, HeaderHeight: 30, SettingsRowHeight: 56,
		TabHeight: 40, MenuBarStripHeight: 34, MenuBarItemHeight: 28,
		RadiusControl: 2, RadiusCard: 3,
		ToolbarPadTop: 10, ToolbarPadBottom: 12, ToolbarGap: 10, ToolbarGroupGap: 12,
		Icon: 16, ToolbarIcon: 17, CheckSize: 14, SwitchWidth: 40, SwitchHeight: 22,
		FontSize:       13,
		Caption:        skinhook.Type{Size: 11, Weight: 400},
		Label:          skinhook.Type{Size: 12, Weight: 600},
		Heading:        skinhook.Type{Size: 15, Weight: 600},
		Title:          skinhook.Type{Size: 20, Weight: 600},
		PopupShadow:    skinhook.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)},
		FocusRingWidth: 2, FocusRingOffset: 1,
	}
}

func classicDark() skinhook.Tokens {
	return skinhook.Tokens{
		Chrome:          style.Hex("#1c1f24"),
		Background:      style.Hex("#14171b"),
		Border:          style.Hex("#2b3038"),
		BorderStrong:    style.Hex("#4a515c"),
		Text:            style.Hex("#e7e9ec"),
		TextMuted:       style.Hex("#a6adb7"),
		TextPlaceholder: style.Hex("#8e96a1"),
		Surface:         style.Hex("#252a31"),
		SurfaceHover:    style.Hex("#2c323a"),
		SurfacePressed:  style.Hex("#343b44"),
		ButtonBorder:    style.Hex("#4a515c"),
		ControlBorder:   style.Hex("#7a8390"),
		RowHover:        style.Hex("#1b1f24"),
		Success:         calmDark.Success,
		Warning:         calmDark.Warning,
		Danger:          calmDark.Danger,
		Chart:           calmDark.Chart,
		ControlHeight:   36, RowHeight: 30, HeaderHeight: 30, SettingsRowHeight: 56,
		TabHeight: 40, MenuBarStripHeight: 34, MenuBarItemHeight: 28,
		RadiusControl: 2, RadiusCard: 3,
		ToolbarPadTop: 10, ToolbarPadBottom: 12, ToolbarGap: 10, ToolbarGroupGap: 12,
		Icon: 16, ToolbarIcon: 17, CheckSize: 14, SwitchWidth: 40, SwitchHeight: 22,
		FontSize:       13,
		Caption:        skinhook.Type{Size: 11, Weight: 400},
		Label:          skinhook.Type{Size: 12, Weight: 600},
		Heading:        skinhook.Type{Size: 15, Weight: 600},
		Title:          skinhook.Type{Size: 20, Weight: 600},
		PopupShadow:    skinhook.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)},
		FocusRingWidth: 2, FocusRingOffset: 1,
	}
}

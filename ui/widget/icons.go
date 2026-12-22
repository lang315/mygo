package widget

import (
	"github.com/egoist/mygo/ui"
)

// chevronDown is Lucide's chevron-down (ISC license).
var chevronDown = lucide(`<path d="m6 9 6 6 6-6"/>`)

// closeIcon is the x of an info bar's close button and a chip's: Lucide's x.
var closeIcon = lucide(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)

// lucide wraps the shapes of a Lucide icon in its svg element.
func lucide(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

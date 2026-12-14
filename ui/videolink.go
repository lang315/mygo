package ui

import (
	"sync"

	"github.com/egoist/mygo/internal/raster"
)

// videoOnce makes the first linkVideo the only one to write what it sets,
// which every window of the process shares.
var videoOnce sync.Once

// linkVideo links the drawing of frames of video (scene.Image.Surface) into
// the CPU rasterizer and the renderers, which draw none before. What makes
// such frames calls it first: an app that does not leaves the code out.
func linkVideo() {
	videoOnce.Do(func() {
		raster.LinkVideo()
		linkVideoRenderers()
	})
}

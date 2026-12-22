package ui

import (
	"image"
	"runtime"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/texture"
)

// TestFramesOfVideoLinkTheirDrawing checks that whatever makes a frame of
// video links its drawing first (linkVideo): the GPU renderers draw nothing
// for one otherwise, where a Tester, which draws on the CPU, shows it.
func TestFramesOfVideoLinkTheirDrawing(t *testing.T) {
	t.Cleanup(linkVideo)
	for name, do := range map[string]func(){
		"NewEngineVideoPlayer": func() { NewEngineVideoPlayer(&fakeEngine{}) },
		"UpdateYUV": func() {
			nv12, _ := yuvFrames(8, 6, BT709)
			NewBitmap(image.NewRGBA(image.Rect(0, 0, 1, 1))).UpdateYUV(nv12)
		},
		"native.Texture": func() {
			texture.New() // enables the hook once, which is this if no test did
			textureHook{}.EnableFrames()
		},
	} {
		videoOnce = sync.Once{} // as at the start of a process
		do()
		linked := true
		videoOnce.Do(func() { linked = false })
		// Only Direct3D's textures are surfaces: Metal's come from a GPUSource.
		if want := name != "native.Texture" || runtime.GOOS == "windows"; linked != want {
			t.Errorf("%s: the drawing of frames of video linked: %v, want %v", name, linked, want)
		}
	}
}

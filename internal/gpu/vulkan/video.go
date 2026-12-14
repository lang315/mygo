//go:build linux && !android && (amd64 || arm64)

package vulkan

import "github.com/egoist/mygo/internal/scene"

// planesTextureFn is how the renderer reaches planesTexture, which LinkVideo
// sets: a frame in planes comes only from a player of the system's decoder,
// so apps that play no video do not link it.
var planesTextureFn func(r *Renderer, img *scene.Image, s *scene.Surface) uintptr

// LinkVideo links the renderer's code for frames of video. Call it before
// the first frame of video.
func LinkVideo() { planesTextureFn = (*Renderer).planesTexture }

// planesTexture uploads the planes of a frame of video in NV12, the luma
// into the image whose view it returns and the chroma into the one
// chromaTexture returns, which the shader converts as it samples them.
func (r *Renderer) planesTexture(img *scene.Image, s *scene.Surface) uintptr {
	cw, ch := (img.W+1)/2, (img.H+1)/2
	t := r.images[img.ID()]
	if t != nil && (t.chroma == nil || t.im.w != img.W || t.im.h != img.H) {
		r.drop(t.im)
		r.drop(t.chroma)
		delete(r.images, img.ID())
		t = nil
	}
	if t == nil {
		luma, err := r.newImage(img.W, img.H, formatR8Unorm, imageUsageSampled|imageUsageTransferDst)
		if err != nil {
			r.buildErr = err
			return 0
		}
		chroma, err := r.newImage(cw, ch, formatR8G8Unorm, imageUsageSampled|imageUsageTransferDst)
		if err != nil {
			r.destroyImage(luma)
			r.buildErr = err
			return 0
		}
		t = &texture{im: luma, chroma: chroma, ver: img.Version() - 1}
		r.images[img.ID()] = t
	}
	if t.ver != img.Version() {
		if err := r.uploadImage(t.im, s.Planes[0].Pix, s.Planes[0].Stride, 1, []rectXYWH{{w: img.W, h: img.H}}); err != nil {
			r.buildErr = err
			return 0
		}
		if err := r.uploadImage(t.chroma, s.Planes[1].Pix, s.Planes[1].Stride, 2, []rectXYWH{{w: cw, h: ch}}); err != nil {
			r.buildErr = err
			return 0
		}
		t.ver = img.Version()
	}
	t.lastFrame = r.frame
	return t.im.view
}

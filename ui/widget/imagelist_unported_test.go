//go:build widget_unported

package widget

import (
	"image/color"
	"testing"
)

// The rows of TestImagesByDrivesListBoxAndTreeViewImages that wait on TreeView.
func TestImagesByDrivesListBoxAndTreeViewImagesUnported(t *testing.T) {
	blue := color.RGBA{0, 0, 255, 255}
	il := ImageList(16)
	if err := il.Add("doc", pngOf(t, 16, blue)); err != nil {
		t.Fatal(err)
	}
	items := []pic{{"1", "First", "doc"}}
	tv := TreeView(func(p *pic) string { return p.id }, func(p *pic) string { return p.name }).
		SetRoots(items[:1]).SetImage(ImagesBy(il, func(p *pic) string { return p.icon }))
	tt := tester(t, tv)
	if bluePixels2(tt, find(t, tt, "First")) == 0 {
		t.Error("the tree node shows no image")
	}
}

// The rows of TestImageListSizeSetsTheDrawnSide that wait on TreeView.
func TestImageListSizeSetsTheDrawnSideUnported(t *testing.T) {
	blue := color.RGBA{0, 0, 255, 255}
	il := ImageList(24)
	if err := il.Add("doc", pngOf(t, 48, blue)); err != nil {
		t.Fatal(err)
	}
	items := []pic{{"1", "First", "doc"}}
	key := func(p *pic) string { return p.icon }
	tv := TreeView(func(p *pic) string { return p.id }, func(p *pic) string { return p.name }).
		SetRoots(items).SetImageList(il, key)
	tt := tester(t, tv)
	if n := bluePixels2(tt, find(t, tt, "First")); n < 24*24 || n > 24*24+4*24 {
		t.Errorf("tree view: %d blue pixels, want about %d", n, 24*24)
	}
}

//go:build widget_unported

package nodecoders

import (
	"testing"

	"github.com/egoist/mygo/ui/widget"
)

// ImageList.Add reads the size of an image first: its error names the import too.
func TestImageListAddNamesTheImport(t *testing.T) {
	if err := widget.ImageList(16).Add("photo", jpeg(t)); !namesTheImport(err) {
		t.Errorf("ImageList.Add of a JPEG: %v", err)
	}
}

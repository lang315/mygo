//go:build widget_unported

package widget

import (
	"testing"
)

func TestTesterFormDrawsTheStatusStrip(t *testing.T) {
	f := NewForm("F", 300, 200).SetContent(Label("body")).StatusStrip(StatusStrip(Label("ready")))
	tt := TestForm(t, f)
	if !tt.Has(ByLabel("ready")) || !tt.Has(ByLabel("body")) {
		t.Fatalf("texts %q", tt.Texts())
	}
}

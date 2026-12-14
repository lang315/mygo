//go:build widget_unported

package widget

import (
	"fmt"
	"testing"
)

func TestTesterFormDrawsTheStatusStrip(t *testing.T) {
	f := NewForm("F", 300, 200).SetContent(Label("body")).StatusStrip(StatusStrip(Label("ready")))
	tt := TestForm(t, f)
	if !tt.Has(ByLabel("ready")) || !tt.Has(ByLabel("body")) {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestTesterClicksANodeScrolledOutOfViewAfterScrollingToIt(t *testing.T) {
	var clicked []int
	rows := make([]Control, 20)
	for i := range rows {
		rows[i] = Button(fmt.Sprint("row ", i)).OnClick(func() { clicked = append(clicked, i) })
	}
	tt := NewTester(t, ScrollPanel(VBox(0).Add(rows...)), 300, 100)
	tt.Find(ByLabel("row 15")).Click()
	if len(clicked) != 1 || clicked[0] != 15 {
		t.Fatalf("clicked %v, want only row 15", clicked)
	}
}

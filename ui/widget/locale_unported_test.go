//go:build widget_unported

package widget

import "testing"

func TestTreeViewLoadingRowSpeaksTheAppsLanguage(t *testing.T) {
	inLocale(t, "vi")
	tv := newTree().SetRoots([]tnode{{"A", "Alpha"}}).SetHasChildren("A", true)
	tt := tester(t, tv)
	x, y := arrow(t, tt, "Alpha")
	tt.ClickAt(point(x, y))
	tt.Frame()
	if !shows(tt, "Đang tải…") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestColorDialogTitleSpeaksTheAppsLanguage(t *testing.T) {
	inLocale(t, "vi")
	if got := ColorDialog().title; got != "Màu sắc" {
		t.Errorf("title %q", got)
	}
}

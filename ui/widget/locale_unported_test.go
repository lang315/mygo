//go:build widget_unported

package widget

import "testing"

func TestColorDialogTitleSpeaksTheAppsLanguage(t *testing.T) {
	inLocale(t, "vi")
	if got := ColorDialog().title; got != "Màu sắc" {
		t.Errorf("title %q", got)
	}
}

//go:build widget_unported

package widget

import (
	"testing"
)

// A list view in Details follows its end through Details().
func TestListViewDetailsFollowEnd(t *testing.T) {
	lv := ListView(func(a *acct) int { return a.id },
		Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 200}).Expand()
	lv.Details().FollowEnd(true)
	lv.SetRows(followRows(1, 200))
	tt := tester(t, lv)
	if !inView(tt, "r0200") {
		t.Fatalf("a list view that follows its end starts at it: %q", tt.Texts())
	}
	lv.AddRows(followRows(201, 50))
	tt.Frame()
	if !inView(tt, "r0250") {
		t.Fatal("rows added at the end are not followed")
	}
}

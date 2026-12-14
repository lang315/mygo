//go:build widget_unported

package widget

import (
	"fmt"
	"testing"
)

func followItems(from, n int) []litem {
	items := make([]litem, n)
	for i := range items {
		items[i] = litem{fmt.Sprint("k", from+i), fmt.Sprintf("r%04d", from+i)}
	}
	return items
}

func TestListBoxFollowEnd(t *testing.T) {
	lb := newListBox().SetItems(followItems(1, 200)).FollowEnd(true).Expand()
	tt := tester(t, lb)
	if !inView(tt, "r0200") {
		t.Fatalf("a list box that follows its end starts at it: %q", tt.Texts())
	}
	lb.AddItems(followItems(201, 50))
	tt.Frame()
	if !inView(tt, "r0250") {
		t.Fatal("rows added at the end are not followed")
	}
	tt.Scroll(300, 300, 0, -400)
	tt.Frame()
	lb.AddItems(followItems(251, 50))
	tt.Frame()
	if inView(tt, "r0300") {
		t.Fatal("a list box the user scrolled away from the end follows it")
	}
	lb.ScrollToEnd()
	tt.Frame()
	tt.Frame()
	if !inView(tt, "r0300") {
		t.Fatalf("ScrollToEnd left r0300 out of view: %q", tt.Texts())
	}
}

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

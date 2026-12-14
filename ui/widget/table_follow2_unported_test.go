//go:build widget_unported

package widget

import (
	"sync"
	"testing"
)

// ScrollToEnd through Details() while another view shows.
func TestFollowListViewScrollToEndWaitsForTheDetailsView(t *testing.T) {
	lv := ListView(func(a *acct) int { return a.id },
		Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 200}).Expand()
	lv.SetRows(followRows(1, 200))
	tt := tester(t, lv)
	tt.Frame()
	lv.SetView(ViewList)
	tt.Frame()
	lv.Details().ScrollToEnd()
	tt.Frame()
	tt.Frame()
	lv.SetView(ViewDetails)
	tt.Frame()
	tt.Frame()
	if !inView(tt, "r0200") {
		t.Fatalf("ScrollToEnd called while the List view showed did not wait for the Details view: %q", tt.Texts())
	}
}

// Following in Details, switched to List, rows added, back to Details.
func TestListViewFollowEndAcrossViews(t *testing.T) {
	lv := ListView(func(a *acct) int { return a.id },
		Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 200}).Expand()
	lv.Details().FollowEnd(true)
	lv.SetRows(followRows(1, 200))
	tt := tester(t, lv)
	lv.SetView(ViewList)
	tt.Frame()
	lv.AddRows(followRows(201, 50))
	tt.Frame()
	lv.SetView(ViewDetails)
	tt.Frame()
	tt.Frame()
	if !inView(tt, "r0250") {
		t.Fatalf("back in Details, following, r0250 not in view")
	}
}

func TestFollowEndSettersFromAWorkerDoNotRaceUnported(t *testing.T) {
	lb := newListBox().SetItems(followItems(1, 200)).Expand()
	tt := tester(t, lb)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 200 {
			lb.FollowEnd(i%2 == 0).ScrollToEnd()
		}
	}()
	for range 100 {
		tt.Frame()
	}
	wg.Wait()
}

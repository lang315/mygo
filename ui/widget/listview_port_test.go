package widget

import (
	"fmt"
	"strconv"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Setters from a goroutine while the user clicks, keys and the view
// switches: the last of each shows, and nothing races.
func TestListViewWhileSettersRun(t *testing.T) {
	rows := make([]vitem, 40)
	for i := range rows {
		rows[i] = vitem{"k" + strconv.Itoa(i), "Item " + strconv.Itoa(i), "g" + strconv.Itoa(i%3)}
	}
	lv := newView().SetRows(rows).CheckBoxes().SetGroupBy(kindOf)
	tt := NewTester(t, lv, 400, 600)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 400 { // ends by itself: a Tester's frame runs what is posted until nothing is
			k := "k" + strconv.Itoa(i%40)
			lv.UpdateRow(k, func(v *vitem) { v.name = fmt.Sprint("Item ", i%40, " v", i) })
			lv.SetChecked([]string{k}, i%2 == 0)
			lv.SetSelected(k)
			lv.SetView(ViewMode(i % 4))
		}
	})
	for i := range 20 {
		_ = tt.Tester.Click(fmt.Sprint("Item ", i%5)) // the setters rename the rows as they go: a miss is no failure
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeySpace)
	}
	wg.Wait()
	lv.SetView(ViewSmallIcon).SetSelected("k39")
	tt.Settle()
	if r, _ := lv.Row("k39"); r.name != "Item 39 v399" || !tt.Find(ByRole(ui.RoleListItem).Label("Item 39 v399")).Selected() {
		t.Errorf("k39 is %q, want its last name shown chosen", r.name)
	}
}

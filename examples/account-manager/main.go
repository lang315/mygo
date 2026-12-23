// Account-manager rebuilds the account manager of the pilot app, a GTK tool that
// runs jobs on many accounts, in native UI: 100,000 made-up accounts in
// folders, in a table that sorts, searches and checks them, with a menu
// on its rows, and workers whose results the rows show as they come. Tabs
// show the Ads and Email columns of the same accounts, and a menu bar has
// the actions on accounts and on folders.
//
//	go run ./examples/account-manager
//	go run ./examples/account-manager -rows 1000000
//
// MYGO_FRAME_STATS=8 logs the frames slower than 8 ms. -stress changes
// that many rows a second, as a busy run would, and logs how the app
// keeps up once a second, as -stats does without it:
//
//	go run ./examples/account-manager -stress 10000
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// actions are the jobs Start runs, the first of the pilot app's.
var actions = []string{"Đăng nhập", "Backup", "Bật 2FA", "Kiểm tra tài nguyên"}

// app is the state the window shows.
type app struct {
	s     *store
	table *dataTable // the first tab's accounts of the folder shown that the search finds
	// The other tabs' tables: the same accounts, other columns, and their
	// own checks, highlights, sort and search.
	ads, email *dataTable
	tab        *ui.Signal[int]      // the tab shown
	shownTab   int                  // the tab the search typed belongs to
	folder     *ui.Signal[string]   // the folder shown
	names      *ui.Signal[[]string] // the folders' names, for the select
	// searches are the column and keyword typed in each tab; those of the
	// tab shown are column and keyword below.
	searches [len(tabColumns)]struct{ column, keyword string }
	// The search typed: the title of the column searched, and what to find.
	column, keyword *ui.Signal[string]
	action          *ui.Signal[string]
	loops, threads  *ui.Signal[float64]
	run             *runner          // the run going on, nil when none
	busy            *ui.Signal[bool] // a run is going on
	stopping        *ui.Signal[bool]
	stress          *runner // the stress run going on, nil when none
	stats           *stats  // what -stats logs, nil without it
	// c is the window's context, which the view takes as it is made, for the
	// toasts.
	c *ui.Context
	// update runs fn on the main thread, then builds a frame:
	// Window.Update, or a test's.
	update func(fn func())
	// work makes the function a run applies to each account for an action;
	// nil is fakeWork. A test gives its own, to end a run when it says.
	work func(action string) func(ctx context.Context, id int) result
}

// newApp does not search or read the table, so the table is not started
// before the first frame: a test can still change its columns.
func newApp(rows int) *app {
	a := &app{
		s:   newStore(rows, 1),
		tab: ui.NewSignal(0), column: ui.NewSignal("UID"), keyword: ui.NewSignal(""),
		action: ui.NewSignal(""), loops: ui.NewSignal(0.0), threads: ui.NewSignal(10.0),
		busy: ui.NewSignal(false), stopping: ui.NewSignal(false),
	}
	a.folder = ui.NewSignal(a.s.folders[0].Name)
	a.names = ui.NewSignalFunc(a.s.names(), nil)
	for i := range a.searches {
		a.searches[i].column = "UID"
	}
	var tabs [len(tabColumns)]*dataTable
	for i := range tabs {
		t := newDataTable(func(x *account) int { return x.ID }, dataColumns(tabColumns[i]))
		t.Rows = func() []account { return a.s.accounts }
		t.IndexOf = func(id int) (int, bool) { i, ok := a.s.index[id]; return i, ok }
		t.Copy = func(rows []*account) string { return copyText(rows, colUID, colPassword, colTwoFA) }
		t.Filter = func(x *account) bool { return x.Folder == t.filter }
		tabs[i] = t
	}
	a.table, a.ads, a.email = tabs[0], tabs[1], tabs[2]
	a.filterFolder()
	return a
}

// tables are the tabs' tables, in the order of the strip.
func (a *app) tables() [len(tabColumns)]*dataTable {
	return [...]*dataTable{a.table, a.ads, a.email}
}

// shown is the table of the tab shown.
func (a *app) shown() *dataTable { return a.tables()[a.tab.Peek()] }

// selectTab runs as the tab shown changed: the search typed goes with the tab
// left, and that of the new tab comes back.
func (a *app) selectTab() {
	i := a.tab.Peek()
	a.searches[a.shownTab].column, a.searches[a.shownTab].keyword = a.column.Peek(), a.keyword.Peek()
	a.shownTab = i
	a.column.Set(a.searches[i].column)
	a.keyword.Set(a.searches[i].keyword)
}

// touch says that accounts were appended to the store, to every tab: a hidden
// one places them once shown.
func (a *app) touch() {
	for _, tb := range a.tables() {
		tb.Touch()
	}
}

// changed says that the account at index i of the store changed, to every
// tab: a hidden one places the rows changed once shown. It holds no more
// than an eighth of its rows named before it places them all instead. Call
// touch once the batch of changes is done.
func (a *app) changed(i int) {
	for _, tb := range a.tables() {
		tb.mark(i)
	}
}

// reset says that accounts were removed, to every tab; touch follows.
func (a *app) reset() {
	for _, tb := range a.tables() {
		tb.start()
		tb.view.Reset()
	}
}

func (a *app) build() {
	a.c = ui.Current()
	if a.stats != nil {
		// The view runs once: a frame has no build to time, only when it came.
		ui.AfterFrame(func() {
			now := time.Now()
			a.stats.frame(now, now)
			a.logStats()
		})
	}
	ui.Column().Style(s.Grow(1), s.Padding(10), s.Gap(10)).Children(func() {
		a.toolbar()
		a.tabStrip()
		a.showTable()
		a.footer()
	})
}

// onTrash tells whether the folder shown is the trash, in a binding.
func (a *app) onTrash() bool {
	cur, _ := a.s.folderByName(a.folder.Get())
	return cur.ID == trash
}

// toolbar is the pilot app's: a run's controls on the left, the folders' on the
// right.
func (a *app) toolbar() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Button("Thêm tài khoản").OnClick(a.addAccount)
		ui.Select(a.action, actions).Label("Hành động").Style(s.Width(190))
		ui.NumberInput(a.loops, 0, 1_000_000, 1).Label("Số lần lặp").Tooltip("Số lần lặp")
		ui.NumberInput(a.threads, 1, 1_000_000, 1).Label("Số luồng").Tooltip("Số luồng")
		ui.Show(a.busy, func() {
			ui.Button("Stop").Disabled(a.stopping).OnClick(a.stop)
		}, func() {
			ui.PrimaryButton("Start").OnClick(a.start)
		})
		ui.Spacer()
		ui.Select(a.folder, a.names).Label("Thư mục").Style(s.Width(220)).OnChange(a.showFolder)
		// Results reach the rows by ID, so only deleting a folder, which
		// moves its rows, waits for the run to end.
		ui.Button("Thêm thư mục").OnClick(a.addFolder)
		ui.Button("Đổi tên").Disabled(a.onTrash).OnClick(a.renameFolder)
		ui.Button("Xóa thư mục").Disabled(func() bool { return a.busy.Get() || a.onTrash() }).OnClick(a.deleteFolder)
	})
}

// addAccount appends one generated account to the folder shown. The tables
// place a row appended, no need to place them all again.
func (a *app) addAccount() {
	cur, _ := a.s.folderByName(a.folder.Peek())
	a.s.add(cur.ID)
	a.touch()
}

func (a *app) addFolder() {
	a.folder.Set(a.s.addFolder().Name)
	a.names.Set(a.s.names())
	a.showFolder()
}

// renameFolder renames the folder shown, but the trash.
func (a *app) renameFolder() {
	cur, _ := a.s.folderByName(a.folder.Peek())
	if cur.ID == trash {
		a.c.Toast("Không đổi tên được thùng rác!")
		return
	}
	a.folder.Set(a.s.renameFolder(cur.ID))
	a.names.Set(a.s.names())
}

// deleteFolder deletes the folder shown, but the trash, and none while a run
// goes on: its results reach the rows by ID.
func (a *app) deleteFolder() {
	cur, _ := a.s.folderByName(a.folder.Peek())
	switch {
	case cur.ID == trash:
		a.c.Toast("Không xóa được thùng rác!")
	case a.run != nil:
		a.c.Toast("Đang chạy, chưa xóa được thư mục!")
	default:
		a.s.deleteFolder(cur.ID)
		a.folder.Set(a.s.folders[0].Name)
		a.names.Set(a.s.names())
		a.showFolder()
	}
}

// stop asks the run going on to end.
func (a *app) stop() {
	if a.run == nil {
		a.c.Toast("Không có lượt chạy nào để dừng!")
		return
	}
	if !a.stopping.Peek() {
		a.stopping.Set(true)
		a.run.cancel()
	}
}

// begin runs action on the accounts checked in the tab shown, as Start does
// once an action is chosen.
func (a *app) begin(action string) {
	if a.run != nil {
		a.c.Toast("Đang chạy!")
		return
	}
	// The select shows the action of a run: a refused one leaves it as it was.
	before := a.action.Peek()
	a.action.Set(action)
	if a.start(); a.run == nil {
		a.action.Set(before)
	}
}

// later runs fn on the main thread, in a frame of the window: a menu's Click
// runs on no frame, and Window.Update builds one, so a click with no input in
// the window runs it too.
func (a *app) later(fn func()) { a.update(fn) }

// menu is the menu bar: the pilot app's menus for the actions on accounts and for
// folders, between the usual ones.
func (a *app) menu() []*mygo.MenuItem {
	item := func(label string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { a.later(fn) }}
	}
	accounts := []*mygo.MenuItem{item("Thêm tài khoản", a.addAccount), mygo.Separator()}
	for _, act := range actions {
		accounts = append(accounts, item(act, func() { a.begin(act) }))
	}
	accounts = append(accounts, mygo.Separator(), item("Dừng", a.stop))
	return []*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "Tài khoản", Submenu: accounts},
		{Label: "Thư mục", Submenu: []*mygo.MenuItem{
			item("Thêm thư mục", a.addFolder),
			item("Đổi tên", a.renameFolder),
			item("Xóa thư mục", a.deleteFolder),
		}},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
	}
}

// tabStrip shows the tabs and switches to the one clicked.
func (a *app) tabStrip() {
	ui.Tabs(a.tab, tabLabels...).OnChange(a.selectTab)
}

// showFolder shows the folder a.folder names afresh, none of its
// accounts checked or highlighted, as the pilot app loads a folder.
func (a *app) showFolder() {
	for _, tb := range a.tables() {
		tb.Checked.Clear()
		tb.Chosen.Clear()
	}
	a.filterFolder()
}

// filterFolder has the tables show the accounts of the folder a.folder names.
// The table does nothing when its key is the one it has: the rows are
// filtered again only when the folder changes.
func (a *app) filterFolder() {
	f, _ := a.s.folderByName(a.folder.Peek())
	for _, tb := range a.tables() {
		tb.SetFilterKey(f.ID)
	}
}

// filter shows the accounts of the folder shown that the search finds. The
// table does nothing when they are the rows shown already: a search goes
// through all rows.
func (a *app) filter() { a.shown().SetSearch(a.column.Peek(), a.keyword.Peek()) }

func (a *app) showTable() {
	// A table of its own for each tab: its scroll, widths and focus are not the others'.
	ui.Dynamic(func() {
		t := a.tables()[a.tab.Get()]
		t.RowMenu = a.rowMenu
		t.build()
	})
}

// copyText is columns cols of rows, | between them, a line each.
func copyText(rows []*account, cols ...int) string {
	var b strings.Builder
	for i, x := range rows {
		if i > 0 {
			b.WriteByte('\n')
		}
		for j, col := range cols {
			if j > 0 {
				b.WriteByte('|')
			}
			b.WriteString(cellText(x, col))
		}
	}
	return b.String()
}

// copies are the Copy submenu's items, and the columns each copies.
var copies = []struct {
	label string
	cols  []int
}{
	{"UID", []int{colUID}},
	{"Mật khẩu", []int{colPassword}},
	{"2FA", []int{colTwoFA}},
	{"Cookie", []int{colCookie}},
	{"Proxy", []int{colProxy}},
	{"UID|Mật khẩu|2FA", []int{colUID, colPassword, colTwoFA}},
}

// rowMenu is the pilot app's menu of the rows chosen, but for its items opening
// Chrome, proxies and tokens.
func (a *app) rowMenu(m *ui.Menu, rows []*account) {
	ids := make([]int, len(rows))
	for i, x := range rows {
		ids[i] = x.ID
	}
	m.Submenu("Chọn/Bỏ chọn", func(m *ui.Menu) {
		m.Item("Chọn").OnClick(func() {
			for _, id := range ids {
				a.shown().Checked.Add(id)
			}
		})
		m.Item("Bỏ chọn").OnClick(func() {
			for _, id := range ids {
				a.shown().Checked.Delete(id)
			}
		})
	})
	m.Submenu("Copy", func(m *ui.Menu) {
		for _, it := range copies {
			m.Item(it.label).OnClick(func() {
				a.c.Clipboard().SetText(copyText(rows, it.cols...))
				a.c.Toast(fmt.Sprintf("Đã copy %d dòng", len(rows)))
			})
		}
	})
	cur, _ := a.s.folderByName(a.folder.Peek())
	m.Submenu("Chuyển thư mục", func(m *ui.Menu) {
		for _, f := range a.s.folders {
			if f.ID != cur.ID {
				m.Item(f.Name).OnClick(func() {
					a.s.move(ids, f.ID)
					a.gone(ids)
				})
			}
		}
	})
	m.Separator()
	if len(ids) > 1 {
		m.Item(fmt.Sprintf("Lọc trùng UID %d tài khoản", len(ids))).OnClick(func() {
			dups := a.s.dedupe(ids)
			if len(dups) > 0 {
				a.gone(dups)
			}
			a.c.Toast(fmt.Sprintf("Đã lọc %d tài khoản trùng", len(dups)))
		})
	}
	m.Item(fmt.Sprintf("Xóa %d tài khoản", len(ids))).OnClick(func() {
		if cur.ID == trash {
			a.s.remove(ids)
		} else {
			a.s.move(ids, trash)
		}
		a.gone(ids)
	})
}

// forget drops the accounts ids from every tab's checks and highlights, and
// has the tab shown place again only the rows moved, and all of them after
// rows were removed. The other tabs place all rows again when shown.
func (a *app) forget(ids []int) {
	for _, id := range ids {
		for _, tb := range a.tables() {
			tb.Checked.Delete(id)
			tb.Chosen.Delete(id)
		}
		if i, ok := a.s.index[id]; ok {
			a.changed(i)
		} else {
			a.reset()
		}
	}
	a.touch()
}

// gone shows the accounts ids left the folder shown.
func (a *app) gone(ids []int) { a.forget(ids) }

func (a *app) footer() {
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		// Read each time, as the tab shown, the rows and the checks change.
		count := func(n func(t *dataTable) int) func() int {
			return func() int {
				t := a.tables()[a.tab.Get()]
				t.tick.Get()
				return n(t)
			}
		}
		rows := count((*dataTable).Len)
		chosen := count(func(t *dataTable) int { return t.Chosen.Len() })
		checked := count(func(t *dataTable) int { return t.Checked.Len() })
		ui.Text(func() string { return fmt.Sprintf("Tổng số dòng: %d", rows()) })
		ui.Text(func() string { return fmt.Sprintf("Số dòng đang bôi đen: %d", chosen()) })
		ui.Text(func() string { return fmt.Sprintf("Đã chọn: %d", checked()) })
		ui.Spacer()
		ui.Select(a.column, func() []string { return tabTitles[a.tab.Get()] }).Label("Cột tìm kiếm").Style(s.Width(170)).OnChange(a.filter)
		const hint = "Nhập từ khoá (UID1|UID2|…)"
		// A text input, as the pilot app's entry: a search field shows "Search".
		// The search runs on Tìm kiếm or Enter, as the pilot app's, or once
		// cleared: on every key it would go through all the rows.
		ui.TextInput(a.keyword).OnSubmit(a.filter).OnChange(func() {
			if a.keyword.Peek() == "" {
				a.filter()
			}
		}).Placeholder(hint).Label(hint).Style(s.Width(400))
		ui.Button("Tìm kiếm").OnClick(a.filter)
	})
}

// start runs the action on the accounts checked, in the order shown.
func (a *app) start() {
	t := a.shown()
	var ids []int
	for i := range t.Len() {
		if id := t.At(i).ID; t.Checked.PeekHas(id) {
			ids = append(ids, id)
		}
	}
	switch {
	case len(ids) == 0 && t.Checked.PeekLen() > 0:
		a.c.Toast("Các dòng đã chọn đang bị ẩn bởi tìm kiếm!")
		return
	case len(ids) == 0:
		a.c.Toast("Bạn chưa chọn tài khoản nào để chạy!")
		return
	case a.action.Peek() == "":
		a.c.Toast("Bạn chưa chọn hành động để chạy!")
		return
	}
	work := fakeWork
	if a.work != nil {
		work = a.work
	}
	r := run(ids, int(a.loops.Peek()), int(a.threads.Peek()), work(a.action.Peek()))
	a.setRun(r)
	a.follow(r, func() { a.setRun(nil) })
}

// setRun makes r the run going on, nil when it ended.
func (a *app) setRun(r *runner) {
	a.run = r
	a.stopping.Set(false)
	a.busy.Set(r != nil)
}

// startStress changes rate rows a second until a.stress is cancelled.
func (a *app) startStress(rate int) {
	r := stress(a.s.nextID, rate, 2)
	a.stress = r
	a.follow(r, func() { a.stress = nil })
}

// follow applies r's results to the rows ten times a second, then, once r
// is done, runs end on the main thread.
func (a *app) follow(r *runner, end func()) {
	go func() {
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				a.update(func() { a.apply(r) })
			case <-r.done:
				a.update(func() {
					a.apply(r)
					end()
				})
				return
			}
		}
	}()
}

// apply shows the results r's workers gave since the last batch.
func (a *app) apply(r *runner) {
	start := time.Now()
	batch := r.take()
	for _, res := range batch {
		i, ok := a.s.index[res.id]
		if !ok {
			continue // deleted meanwhile
		}
		x := &a.s.accounts[i]
		x.state, x.Status = res.state, res.status
		if res.at != 0 {
			x.LastRunAt, x.IP = res.at, res.ip
		}
		x.Friends, x.Groups = max(0, x.Friends+res.friends), max(0, x.Groups+res.groups)
		if res.note != "" {
			x.Note = res.note
		}
		a.changed(i)
	}
	a.touch()
	if a.stats != nil {
		a.stats.applied(len(batch), time.Since(start))
		a.logStats()
	}
}

// logStats logs the line of the second just ended, if one did.
func (a *app) logStats() {
	if line := a.stats.flush(time.Now(), a); line != "" {
		log.Print(line)
	}
}

func main() {
	rows := flag.Int("rows", 100_000, "how many accounts to make")
	rate := flag.Int("stress", 0, "how many rows to change a second, as a busy run would")
	logStats := flag.Bool("stats", false, "log how the app keeps up once a second")
	flag.Parse()
	a := newApp(*rows)
	if *logStats || *rate > 0 {
		a.stats = newStats(time.Now())
	}
	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(mygo.NewMenu(a.menu()))
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Quản lý tài khoản", Width: 1280, Height: 800, Content: ui.View(a.build)})
		a.update = w.Update
		if *rate > 0 {
			a.startStress(*rate)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

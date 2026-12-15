package widget

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/wait"
)

// shownBrowser shows b in a form on the fake backend and returns the form
// and its surface.
func shownBrowser(t *testing.T, b *WebBrowserWidget) (*Form, *fake.Surface) {
	t.Helper()
	f := NewForm("Web", 400, 300).SetContent(b)
	f.Show()
	t.Cleanup(f.Close)
	s := lastFake(t).FakeSurface()
	return f, s
}

// webViews draws a frame and returns the web views of the surface.
func webViews(s *fake.Surface) []*fake.WebView {
	var vs []*fake.WebView
	mygo.RunOnMain(func() { s.Frame(); vs = s.WebViews() })
	return vs
}

// theView waits for the one web view to be made and bound: the surface has it
// from when the window makes it, and the browser binds its handlers (and sets
// b.view) after, on the event goroutine, so a handler is called only once
// b.view is the view.
func theView(t *testing.T, b *WebBrowserWidget, s *fake.Surface) *fake.WebView {
	t.Helper()
	var v *fake.WebView
	wait.Until(t, "the web view", func() bool {
		if vs := webViews(s); len(vs) == 1 {
			mu.Lock()
			bound := b.view != nil
			mu.Unlock()
			if bound {
				v = vs[0]
			}
		}
		return v != nil
	})
	return v
}

func TestWebBrowserMakesItsViewOnlyOnceTheFormIsShown(t *testing.T) {
	b := WebBrowser().Navigate("https://example.com/a")
	tt := NewTester(t, b, 400, 300) // no window: an empty box
	tt.Frame()
	if b.Url() != "https://example.com/a" {
		t.Fatalf("Url %q before any view", b.Url())
	}
	shown := WebBrowser()
	f, s := shownBrowser(t, shown)
	_ = f
	v := theView(t, shown, s)
	for i := 0; i < 3; i++ {
		webViews(s)
	}
	if n := len(webViews(s)); n != 1 {
		t.Fatalf("%d web views after several frames", n)
	}
	if v.URL() != "" && !strings.HasPrefix(v.URL(), "about:") {
		t.Errorf("a browser nobody told to navigate loaded %q", v.URL())
	}
}

func TestWebBrowserCreatesItsViewOffTheLock(t *testing.T) {
	var held atomic.Int32
	old := webViewCreateHook.Load()
	hook := func() {
		// Another goroutine (a frame) may hold mu for a moment; this one
		// holding it would never let go.
		for i := 0; i < 100000; i++ {
			if mu.TryLock() {
				mu.Unlock()
				return
			}
			runtime.Gosched()
		}
		held.Add(1)
	}
	webViewCreateHook.Store(&hook)
	t.Cleanup(func() { webViewCreateHook.Store(old) })
	b := WebBrowser()
	_, s := shownBrowser(t, b)
	theView(t, b, s)
	if held.Load() != 0 {
		t.Fatal("the web view was made with the package lock held")
	}
}

func TestWebBrowserAppliesWhatWasSetBeforeTheViewExisted(t *testing.T) {
	b := WebBrowser().Navigate("https://example.com/start")
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	wait.Until(t, "the page to load", func() bool { return v.URL() == "https://example.com/start" })

	h := WebBrowser().SetDocumentText("<p>hi</p>")
	_, s2 := shownBrowser(t, h)
	v2 := theView(t, h, s2)
	wait.Until(t, "the document", func() bool { return len(v2.Documents()) == 1 })
	if v2.Documents()[0] != "<p>hi</p>" || h.DocumentText() != "<p>hi</p>" {
		t.Fatalf("HTML %q, DocumentText %q", v2.Documents(), h.DocumentText())
	}
}

func TestWebBrowserNavigateAfterTheViewExistsLoadsAtOnce(t *testing.T) {
	b := WebBrowser()
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	b.Navigate("https://example.com/later")
	wait.Until(t, "the page", func() bool { return v.URL() == "https://example.com/later" })
	b.GoBack().GoForward().Reload().Stop()
	wait.Until(t, "the commands", func() bool { return strings.Join(v.Navigations(), ",") == "back,forward,reload,stop" })
}

func TestWebBrowserCanGoBackAsksThePage(t *testing.T) {
	b := WebBrowser()
	if b.CanGoBack() || b.CanGoForward() {
		t.Fatal("a browser without a view can go back")
	}
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	v.CanBack = true
	// The surface lists the view as soon as it is made; the control has it a
	// moment later, once its handlers are set.
	wait.Until(t, "the control to ask its view", b.CanGoBack)
	if b.CanGoForward() {
		t.Fatal("CanGoForward true")
	}
}

func TestWebBrowserEventsArePostedAndNavigatingIsSynchronousOffTheLock(t *testing.T) {
	var navigated, finished atomic.Int32
	url := make(chan string, 4)
	title := make(chan string, 4)
	var b *WebBrowserWidget
	cancelled := false
	b = WebBrowser().
		OnNavigating(func(u string) bool {
			// A getter locks the package: the handler must run off mu.
			_ = b.Url()
			return cancelled
		}).
		OnNavigated(func(u string) {
			navigated.Add(1)
			if !onEvents() {
				t.Error("OnNavigated ran off the event goroutine")
			}
			url <- u
		}).
		OnDocumentCompleted(func() { finished.Add(1) }).
		OnTitleChanged(func(s string) { title <- s })
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	mygo.RunOnMain(func() {
		if !v.H.WillNavigate(navigationTo("https://example.com/x")) {
			t.Error("a navigation was cancelled that the handler allowed")
		}
		v.H.NavigationCommitted("https://example.com/x")
		v.H.LoadFinished()
		v.H.TitleChanged("X page")
	})
	if got := received(t, url); got != "https://example.com/x" {
		t.Fatalf("OnNavigated saw %q", got)
	}
	if got := received(t, title); got != "X page" {
		t.Fatalf("title %q", got)
	}
	wait.Until(t, "OnDocumentCompleted", func() bool { return finished.Load() == 1 })
	cancelled = true
	mygo.RunOnMain(func() {
		if v.H.WillNavigate(navigationTo("https://example.com/y")) {
			t.Error("OnNavigating returned true (cancel) and the navigation went on")
		}
	})
}

func TestWebBrowserKeepsItsPageInAHiddenTabAndGoesWithTheWindow(t *testing.T) {
	b := WebBrowser()
	tabs := TabControl().AddPage("Web", b).AddPage("Other", Label("other"))
	f := NewForm("Tabs", 400, 300).SetContent(tabs)
	f.Show()
	s := lastFake(t).FakeSurface()
	v := theView(t, b, s)
	tabs.SetPage(1)
	webViews(s)
	tabs.SetPage(0)
	if n := len(webViews(s)); n != 1 || webViews(s)[0] != v {
		t.Fatalf("%d views after switching tabs; the page must stay", n)
	}
	f.Close()
	wait.Until(t, "the view to close", func() bool { return v.IsClosed() })
}

func TestWebBrowserMovedToAnotherFormGetsAFreshViewWithTheCurrentUrl(t *testing.T) {
	b := WebBrowser().Navigate("https://example.com/one")
	f1, s1 := shownBrowser(t, b)
	v1 := theView(t, b, s1)
	wait.Until(t, "load", func() bool { return v1.URL() == "https://example.com/one" })
	f2 := NewForm("Second", 400, 300).SetContent(b)
	f2.Show()
	t.Cleanup(f2.Close)
	s2 := lastFake(t).FakeSurface()
	v2 := theView(t, b, s2)
	wait.Until(t, "replay", func() bool { return v2.URL() == "https://example.com/one" })
	_ = f1
	wait.Until(t, "the old view to go", func() bool { return v1.IsClosed() })
}

type browserService struct{ calls atomic.Int32 }

var (
	browserSvc     = &browserService{}
	bindBrowserSvc sync.Once
)

func (b *browserService) Hello(name string) string { b.calls.Add(1); return "hello " + name }

// A page cannot call Go whatever its origin: not an https page, not about:
// or file: pages, and not HTML the app gave with SetDocumentText.
func TestAWebBrowserPageNeverCallsGo(t *testing.T) {
	svc := browserSvc
	bindBrowserSvc.Do(func() { mygo.BindAs("BrowserHello", svc) })
	b := WebBrowser().SetDocumentText("<p>app's HTML</p>")
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	// The bridge of each document says its secret in a hello after the commit.
	const secret = "0123456789abcdef0123456789abcdef"
	for i, url := range []string{"about:blank", "file:///tmp/x.html", "https://example.com/", "http://localhost:5173/"} {
		mygo.RunOnMain(func() { v.H.NavigationCommitted(url) })
		mygo.RunOnMain(func() { v.H.Message(`{"t":"hello","k":"` + secret + `"}`) })
		id := 300 + i
		msg := fmt.Sprintf(`{"t":"call","id":%d,"k":"tok","m":"BrowserHello.Hello","a":["x"]}`, id)
		mygo.RunOnMain(func() { v.H.Message(secret + msg) })
		wait.Until(t, "the reply", func() bool {
			for _, sc := range v.Scripts() {
				if strings.Contains(sc, fmt.Sprintf(`"id":%d`, id)) && strings.Contains(sc, `"ok":false`) {
					return true
				}
			}
			return false
		})
	}
	if n := svc.calls.Load(); n != 0 {
		t.Fatalf("a page called a Go method %d times", n)
	}
}

func TestWebBrowserRefusesJavascriptURLs(t *testing.T) {
	b := WebBrowser()
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	b.Navigate("JavaScript:alert(1)")
	b.Navigate(" javascript:void(0)")
	<-posted()
	if u := v.URL(); strings.Contains(strings.ToLower(u), "javascript:") {
		t.Fatalf("the page was sent to %q", u)
	}
}

// A browser built in a Tester, or in a plain View, after a Form drew must
// not make its view in that Form's window.
func TestWebBrowserOutsideAFormMakesNoViewInAnotherFormsWindow(t *testing.T) {
	f := NewForm("Plain", 300, 200).SetContent(Label("a form that drew"))
	f.Show()
	t.Cleanup(f.Close)
	s := lastFake(t).FakeSurface()
	webViews(s)
	b := WebBrowser().Navigate("https://example.com/")
	tt := NewTester(t, b, 300, 200)
	tt.Frame()
	tt.Settle()
	if n := len(webViews(s)); n != 0 {
		t.Fatalf("a browser built by a Tester made %d web view(s) in a form's window", n)
	}
}

func TestAPanickingOnNavigatingIsReportedAndTheNavigationGoesOn(t *testing.T) {
	var reported atomic.Int32
	OnPanic(func(v any, stack []byte) { reported.Add(1) })
	t.Cleanup(func() { OnPanic(nil) })
	b := WebBrowser().OnNavigating(func(string) bool { panic("boom") })
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	allowed := false
	mygo.RunOnMain(func() { allowed = v.H.WillNavigate(navigationTo("https://example.com/")) })
	if !allowed || reported.Load() != 1 {
		t.Fatalf("navigation allowed %v, panics reported %d", allowed, reported.Load())
	}
}

// A Navigate that comes while a new view takes the page to load wins.
func TestWebBrowserNavigateDuringTheFirstLoadWins(t *testing.T) {
	paused := make(chan struct{}, 1)
	release := make(chan struct{})
	old := webViewReplayHook.Load()
	hook := func() {
		select {
		case paused <- struct{}{}:
			<-release
		default:
		}
	}
	webViewReplayHook.Store(&hook)
	t.Cleanup(func() { webViewReplayHook.Store(old) })
	b := WebBrowser().Navigate("https://example.com/old")
	_, s := shownBrowser(t, b)
	wait.Until(t, "the replay to pause", func() bool {
		webViews(s)
		select {
		case <-paused:
			return true
		default:
			return false
		}
	})
	done := make(chan struct{})
	go func() { b.Navigate("https://example.com/new"); close(done) }()
	wait.Until(t, "Navigate to record the new URL", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return b.url == "https://example.com/new"
	})
	close(release)
	wait.For(t, "Navigate", done)
	v := theView(t, b, s)
	wait.Until(t, "the newest page", func() bool { return v.URL() == "https://example.com/new" })
}

func TestWebBrowserViewIsMadeAgainIfTheFormIsShownAgainAfterAClosedCreation(t *testing.T) {
	// The form closes between the build and the creation.
	gate := make(chan struct{})
	old := webViewCreateHook.Load()
	hook := func() { <-gate }
	webViewCreateHook.Store(&hook)
	b := WebBrowser()
	f := NewForm("Again", 300, 200).SetContent(b)
	f.Show()
	s1 := lastFake(t).FakeSurface()
	mygo.RunOnMain(func() { s1.Frame() })
	f.Close()
	f.Show() // shown again while the first creation is still waiting
	t.Cleanup(f.Close)
	s2 := lastFake(t).FakeSurface()
	mygo.RunOnMain(func() { s2.Frame() }) // its build finds a creation under way
	close(gate)
	webViewCreateHook.Store(old)
	theView(t, b, s2)
}

func navigationTo(url string) platform.Navigation {
	return platform.Navigation{URL: url, IsMainFrame: true, UserInitiated: true}
}

func TestWebBrowserDownloadsAreRefusedUnlessTheAppAllows(t *testing.T) {
	var reported atomic.Int32
	OnPanic(func(v any, stack []byte) { reported.Add(1) })
	t.Cleanup(func() { OnPanic(nil) })
	path := filepath.Join(t.TempDir(), "ok.zip")
	mode := "none"
	var b *WebBrowserWidget
	b = WebBrowser()
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	ask := func() string {
		var got string
		mygo.RunOnMain(func() { got = v.H.DownloadStarted("https://example.com/a.zip", "a.zip") })
		return got
	}
	if got := ask(); got != "" {
		t.Fatalf("no handler: saved to %q", got)
	}
	b.OnDownload(func(url, name string) (string, bool) {
		_ = b.Url() // off the lock: getters work
		switch mode {
		case "allow":
			return path, true
		case "panic":
			panic("boom")
		}
		return "", false
	})
	mode = "allow"
	if got := ask(); got != path {
		t.Fatalf("allowed: %q", got)
	}
	mode = "refuse"
	if got := ask(); got != "" {
		t.Fatalf("refused: %q", got)
	}
	mode = "panic"
	if got := ask(); got != "" || reported.Load() != 1 {
		t.Fatalf("panic: saved to %q, %d reported", got, reported.Load())
	}
}

func TestWebBrowserOpensNoWindowByItselfAndTellsTheApp(t *testing.T) {
	urls := make(chan string, 4)
	b := WebBrowser()
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	before := len(fake.OpenedExternal())
	mygo.RunOnMain(func() { v.H.NewWindow(platform.NewWindowRequest{URL: "https://example.com/popup"}) })
	for i := 0; i < 20000; i++ {
		runtime.Gosched()
	}
	if n := len(fake.OpenedExternal()) - before; n != 0 {
		t.Fatalf("%d windows opened without a handler", n)
	}
	b.OnNewWindow(func(url string) { urls <- url })
	var win platform.Window
	mygo.RunOnMain(func() { win = v.H.NewWindow(platform.NewWindowRequest{URL: "https://example.com/two"}) })
	if win != nil {
		t.Fatal("a window was made")
	}
	if got := received(t, urls); got != "https://example.com/two" {
		t.Fatalf("OnNewWindow saw %q", got)
	}
}

func TestWebBrowserRefusedJavascriptURLIsNotStored(t *testing.T) {
	b := WebBrowser().Navigate("https://example.com/a")
	b.Navigate("javascript:alert(1)")
	if b.Url() != "https://example.com/a" {
		t.Fatalf("Url %q after a refused URL", b.Url())
	}
	h := WebBrowser().SetDocumentText("<p>x</p>")
	h.Navigate("JavaScript:void(0)")
	if h.DocumentText() != "<p>x</p>" {
		t.Fatalf("DocumentText %q was cleared by a refused URL", h.DocumentText())
	}
}

// Navigate from a goroutine while OnNavigating, on the main thread, calls
// Navigate (a redirect): nothing may wait for the other.
func TestWebBrowserNavigateFromTwoThreadsDoesNotDeadlock(t *testing.T) {
	var b *WebBrowserWidget
	b = WebBrowser().OnNavigating(func(url string) bool {
		b.Navigate("https://example.com/redirected")
		return true
	})
	_, s := shownBrowser(t, b)
	v := theView(t, b, s)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			b.Navigate(fmt.Sprintf("https://example.com/%d", i))
		}
	}()
	for i := 0; i < 200; i++ {
		mygo.RunOnMain(func() { v.H.WillNavigate(navigationTo("https://example.com/link")) })
	}
	wait.For(t, "the navigations", done)
}

// Building a browser before the app runs (in main, in a test of a package
// that runs no app) must not wait for a main loop.
func TestWebBrowserBeforeItsViewNeverWaitsForTheMainThread(t *testing.T) {
	var calls atomic.Int32
	old := runOnMain
	runOnMain = func(fn func()) { calls.Add(1); old(fn) }
	t.Cleanup(func() { runOnMain = old })
	b := WebBrowser().Navigate("https://example.com/").SetDocumentText("<p>x</p>")
	b.Navigate("/docs")
	if calls.Load() != 0 {
		t.Fatalf("%d hops to the main thread with no view", calls.Load())
	}
}

// A view the window cannot make (a background that is no color; every view
// of a native-only app) is asked for once, not again and again.
func TestWebBrowserFailingToMakeItsViewTriesOnce(t *testing.T) {
	var calls atomic.Int32
	old := webViewCreateHook.Load()
	hook := func() { calls.Add(1) }
	webViewCreateHook.Store(&hook)
	t.Cleanup(func() { webViewCreateHook.Store(old) })
	b := WebBrowser().SetBackgroundColor("not a color")
	_, s := shownBrowser(t, b)
	wait.Until(t, "the first try", func() bool { webViews(s); return calls.Load() >= 1 })
	for range 10 {
		webViews(s)
		<-posted()
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("%d tries to make the view", n)
	}
}

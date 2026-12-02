//go:build !js

package e2e

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
)

const downloadSize = 2 << 20

// downloadGate is the gate of the case running (bigDownload): once armed,
// serveBigDownload holds the rest of the file after the next chunk until
// more closes, which the case does on its first progress (or at its end),
// so a download of it is still running when its first progress arrives,
// however slowly the engine reports it (WebView2 coalesces progress to
// about twice a second).
type downloadGate struct {
	armed atomic.Bool
	more  chan struct{}
}

var bigDownload atomic.Pointer[downloadGate]

// holdBigDownload gives the case a new gate, armed at once when armed is
// true, and returns its arm and its release. A case of a custom scheme
// arms it as its download starts: on Windows the page's request is served
// whole before the core knows it is a download and serves it again into
// one (internal/windows, schemeResponse.Finish), which a held page request
// would never reach.
func holdBigDownload(t *testing.T, armed bool) (arm, release func()) {
	g := &downloadGate{more: make(chan struct{})}
	g.armed.Store(armed)
	bigDownload.Store(g)
	release = sync.OnceFunc(func() { close(g.more) })
	t.Cleanup(release)
	return func() { g.armed.Store(true) }, release
}

// serveBigDownload writes a 2 MiB attachment in chunks of 64 KiB, held
// once by the case's gate (bigDownload) after a chunk written armed.
func serveBigDownload(w http.ResponseWriter) {
	g := bigDownload.Load()
	held := false
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="big.bin"`)
	w.Header().Set("Content-Length", strconv.Itoa(downloadSize))
	chunk := make([]byte, 64<<10)
	for i := range chunk {
		chunk[i] = byte(i)
	}
	for sent := 0; sent < downloadSize; sent += len(chunk) {
		w.Write(chunk)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if g != nil && !held && g.armed.Load() {
			held = true
			<-g.more
		}
	}
}

func checkDownloadContent(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || len(b) != downloadSize {
		t.Fatalf("saved %d bytes, %v, want %d", len(b), err, downloadSize)
	}
	for _, i := range []int{0, 1000, downloadSize / 2, downloadSize - 1} {
		if b[i] != byte(i%(64<<10)) {
			t.Fatalf("byte %d = %d, want %d", i, b[i], byte(i%(64<<10)))
		}
	}
}

// downloadPauseCase checks progress events, then pauses on the first one
// and resumes, and the file arrives whole. engine tells whether the
// webview's engine downloads the URL (a loopback server) or the core
// serves it (a custom scheme); only the engine's downloads may refuse to
// pause, as WKWebView and WebKitGTK do.
func downloadPauseCase(t *testing.T, url, name string, engine bool) {
	w := newWindow(t, mygo.WindowOptions{Title: "Download pause", Width: 300, Height: 200})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, `window.run`)
	dir := t.TempDir()
	arm, release := holdBigDownload(t, engine)
	var events, badTotal, outOfOrder atomic.Int32
	var last atomic.Int64
	var handle atomic.Pointer[mygo.DownloadControl]
	paused := make(chan error, 1)
	done := make(chan *mygo.Download, 1)
	w.Page().OnWillDownload(func(e *mygo.DownloadEvent) {
		e.Path = filepath.Join(dir, name)
		arm()
		c := mygo.ControlDownload(e)
		handle.Store(c)
		c.OnProgress(func(received, total int64) {
			if events.Add(1) == 1 {
				paused <- c.Pause()
				release()
			}
			if total != downloadSize {
				badTotal.Add(1)
			}
			if received < last.Load() {
				outOfOrder.Add(1)
			}
			last.Store(received)
		})
	})
	w.Page().OnDownloadDone(func(d *mygo.Download) { done <- d })
	mustEval(t, w, fmt.Sprintf(`(location.href = %q, true)`, url))
	pauseErr := wait.For(t, "the first progress event", paused)
	switch {
	case pauseErr != nil && engine && (runtime.GOOS == "linux" || runtime.GOOS == "darwin"):
		// WKWebView and WebKitGTK cannot pause; the download runs on.
	case pauseErr != nil:
		t.Errorf("Pause: %v", pauseErr)
	default:
		if err := handle.Load().Resume(); err != nil {
			t.Errorf("Resume: %v", err)
		}
	}
	d := wait.For(t, "the download to end", done)
	if d.Err != nil {
		t.Fatalf("download ended with %v", d.Err)
	}
	checkDownloadContent(t, d.Path)
	if events.Load() == 0 || badTotal.Load() != 0 || outOfOrder.Load() != 0 {
		t.Errorf("progress: %d events, %d wrong totals, %d out of order", events.Load(), badTotal.Load(), outOfOrder.Load())
	}
}

func downloadCancelCase(t *testing.T, url, name string, engine bool) {
	w := newWindow(t, mygo.WindowOptions{Title: "Download cancel", Width: 300, Height: 200})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, `window.run`)
	dir := t.TempDir()
	arm, release := holdBigDownload(t, engine)
	var canceled atomic.Bool
	done := make(chan *mygo.Download, 1)
	w.Page().OnWillDownload(func(e *mygo.DownloadEvent) {
		e.Path = filepath.Join(dir, name)
		arm()
		c := mygo.ControlDownload(e)
		c.OnProgress(func(received, total int64) {
			if !canceled.Swap(true) {
				c.Cancel()
				release()
			}
		})
	})
	w.Page().OnDownloadDone(func(d *mygo.Download) { done <- d })
	mustEval(t, w, fmt.Sprintf(`(location.href = %q, true)`, url))
	d := wait.For(t, "the canceled download to end", done)
	if d.Err == nil {
		t.Error("the canceled download ended without an error")
	} else if !errors.Is(d.Err, mygo.ErrDownloadCanceled) {
		t.Errorf("the canceled download ended with %v, want ErrDownloadCanceled", d.Err)
	}
	if b, err := os.ReadFile(d.Path); err == nil && len(b) == downloadSize {
		t.Error("the canceled download saved the whole file")
	}
}

// TestDownloadProgressAndControl downloads a held 2 MiB attachment both
// through the webview's engine (a loopback server, trusted in development)
// and through a custom scheme the core serves itself, checking progress
// events, pause and resume, and cancel on each path.
func TestDownloadProgressAndControl(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveBigDownload(w)
	}))
	defer srv.Close()
	engine := srv.URL + "/big.bin"
	t.Run("engine pause", func(t *testing.T) { downloadPauseCase(t, engine, "engine-paused.bin", true) })
	t.Run("engine cancel", func(t *testing.T) { downloadCancelCase(t, engine, "engine-canceled.bin", true) })
	t.Run("scheme pause", func(t *testing.T) { downloadPauseCase(t, "big.bin", "scheme-paused.bin", false) })
	t.Run("scheme cancel", func(t *testing.T) { downloadCancelCase(t, "big.bin", "scheme-canceled.bin", false) })
}

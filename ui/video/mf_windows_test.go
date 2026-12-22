//go:build windows && (amd64 || arm64)

package video

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// TestSeekedOfTheSeekBefore checks that the position of a seek is its
// time while the engine seeks, though the eventSeeked of the seek before
// comes after it began, as it does once that seek's picture came first
// (TestSeek on Windows on Arm: "sought to 500ms: position 0s").
func TestSeekedOfTheSeekBefore(t *testing.T) {
	var e *mfEngine
	p, tt, shows := played(t, func() (*ui.VideoPlayer, error) {
		m, err := newEngine(source{data: rgbMP4})
		if err != nil {
			return nil, err
		}
		e = m.(*mfEngine)
		return ui.NewEngineVideoPlayer(m), nil
	})
	p.Pause()
	p.Seek(900 * time.Millisecond)
	wait.Until(t, "the picture at 900ms", func() bool {
		tt.Frame()
		return near(shows(), blue)
	})
	p.Seek(500 * time.Millisecond)
	e.event(eventSeeked, 0, 0) // the seek to 900 ms's, late
	if pos := p.Position(); pos < 400*time.Millisecond || pos > 600*time.Millisecond {
		t.Errorf("sought to 500ms, then the seek before's eventSeeked: position %v", pos)
	}
}

// TestMFBackToBackSeekPosition checks that Position does not report 0 while
// Media Foundation is still completing the second of two back-to-back seeks
// after the first seek's eventSeeked came (#4027).
func TestMFBackToBackSeekPosition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "seconds.mkv", time.Time{}, bytes.NewReader(secondsMKV))
	}))
	t.Cleanup(srv.Close)
	p, tt, shows := played(t, func() (*ui.VideoPlayer, error) { return OpenURL(srv.URL + "/seconds.mkv") })
	p.Pause()
	const first, second = 500 * time.Millisecond, 1500 * time.Millisecond
	p.Seek(first)
	p.Seek(second)
	wait.Until(t, "the picture at 1.5s", func() bool {
		tt.Frame()
		checkErr(t, p)
		if pos := p.Position(); pos < first-100*time.Millisecond {
			t.Fatalf("during back-to-back seek to %v: position dropped to %v", second, pos)
		}
		return near(shows(), green)
	})
	if pos := p.Position(); pos < second-100*time.Millisecond || pos > second+100*time.Millisecond {
		t.Errorf("sought to %v: position %v", second, pos)
	}
}

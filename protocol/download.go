//go:build !js

package protocol

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/egoist/mygo/internal/schemehook"
)

// download serves a URL of a custom scheme into a download.
func download(d schemehook.Download) {
	rawURL := d.URL
	scheme, _, _ := strings.Cut(rawURL, ":")
	scheme = strings.ToLower(scheme)
	mu.RLock()
	handler := handlers[scheme]
	mu.RUnlock()
	if handler == nil && scheme == schemehook.FrontendScheme {
		handler = frontendHandler()
	}
	finish := d.Finished
	ctx := d.Context
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil || handler == nil {
		finish("", fmt.Errorf("mygo: cannot download %s", rawURL))
		return
	}
	schemehook.ServeDownload(d, func(w *schemehook.DownloadWriter) {
		handler.ServeHTTP(downloadWriter{w}, req)
	})
}

// downloadWriter is the http.ResponseWriter of a download: schemehook's,
// with an http.Header.
type downloadWriter struct{ *schemehook.DownloadWriter }

func (d downloadWriter) Header() http.Header { return d.DownloadWriter.Header() }

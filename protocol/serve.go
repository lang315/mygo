//go:build !js

package protocol

import (
	"log"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/schemehook"
)

// serve runs on the main thread when the webview requests a custom scheme.
func serve(req *platform.SchemeRequest, call schemehook.Call) {
	scheme, _, _ := strings.Cut(req.URL, ":")
	scheme = strings.ToLower(scheme)
	mu.RLock()
	h := handlers[scheme]
	mu.RUnlock()
	if h == nil && scheme == schemehook.FrontendScheme {
		h = frontendHandler()
	}
	go serveScheme(h, req, call)
}

func serveScheme(h http.Handler, req *platform.SchemeRequest, call schemehook.Call) {
	rw := schemeWriter{schemehook.NewWriter(req, call)}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("mygo: panic serving %s: %v\n%s", req.URL, r, debug.Stack())
			rw.Panicked()
		}
		rw.Finish()
	}()
	// The body's bytes count against SetBodyLimits until the handler
	// returns, panics included.
	defer req.BodyReservation.Release()
	if h == nil {
		rw.WriteHeader(http.StatusNotFound)
		return
	}
	body := req.Body
	if body == nil {
		body = http.NoBody
	}
	// Handlers tell the page asking with mygo.CallerPage(r.Context()).
	r, err := http.NewRequestWithContext(call.Context, req.Method, req.URL, body)
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	r.Header = req.Header
	if r.Header == nil {
		r.Header = http.Header{}
	}
	r.RequestURI = r.URL.RequestURI()
	r.RemoteAddr = "mygo:" + strconv.Itoa(call.Window)
	// A server request's ContentLength 0 means no body, -1 an unknown
	// length: http.NewRequest cannot see through a backend's ReadCloser,
	// and WebKit leaves the header out for a fetch's body.
	if b, ok := body.(interface{ Len() int }); ok {
		r.ContentLength = int64(b.Len())
		if r.ContentLength == 0 {
			r.Body = http.NoBody
		}
	} else if cl := r.Header.Get("Content-Length"); cl != "" {
		r.ContentLength, _ = strconv.ParseInt(cl, 10, 64)
	} else if body != http.NoBody {
		r.ContentLength = -1
	}
	if call.CORS(rw.Header(), r.Method, r.Header) {
		rw.WriteHeader(http.StatusNoContent) // a preflight, answered here
		return
	}
	h.ServeHTTP(rw, r)
}

// schemeWriter is the http.ResponseWriter for custom scheme requests:
// schemehook's, which package mygo shares to serve the frontend without
// net/http, with an http.Header.
type schemeWriter struct{ *schemehook.Writer }

func (w schemeWriter) Header() http.Header { return w.Writer.Header() }

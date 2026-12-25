//go:build !js

package mygo

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/textproto"
	"net/url"
	"runtime"
	"strings"
	"unsafe"

	"github.com/egoist/mygo/internal/bridge"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/schemehook"
	"github.com/egoist/mygo/internal/schemehost"
)

// The serving of custom schemes and of the frontend is package protocol,
// which imports net/http and so is not imported here (2.2 MB of every app):
// it sets schemehook.Linked when an app imports it. Until then mygo://
// serves the frontend of SetFrontend, without net/http (frontend_files.go),
// and serveUnlinked answers the rest.

// schemeCall is what the serving of a request of the window gets from it.
func (w *Window) schemeCall(req *platform.SchemeRequest) schemehook.Call {
	return schemehook.Call{
		// Handlers tell the page asking with CallerPage(r.Context()).
		Context: context.WithValue(context.WithValue(req.Context, callerKey{}, w.top()), pageKey{}, w.pg),
		Window:  w.id,
		CORS: func(header map[string][]string, method string, request map[string][]string) bool {
			return allowCORS(w, header, method, request)
		},
		OnMain:   onMain,
		PostMain: postMain,
	}
}

func (h *windowHandler) SchemeRequest(req *platform.SchemeRequest) {
	if h.w.ipcRequest(req) {
		return
	}
	if req.RejectStatus == 0 {
		req.RejectStatus = req.CountBody()
	}
	if req.RejectStatus != 0 {
		// The backend refused the body (protocol.SetBodyLimits): answer
		// without the handler, with CORS headers so the page reads the
		// status.
		header := map[string][]string{}
		allowCORS(h.w, header, req.Method, req.Header)
		req.Responder.Respond(req.RejectStatus, header)
		req.Responder.Finish()
		return
	}
	if l := schemeServing(req.URL); l != nil {
		// The body's bytes count against protocol.SetBodyLimits until the
		// handler returns (the serving releases them).
		l.Serve(req, h.w.schemeCall(req))
		return
	}
	req.BodyReservation.Release()
	serveUnlinked(h.w, req)
}

// stringOf shares b as a string without copying it: b must not be
// modified while the string exists. A request body is never modified
// once it arrives, and the string's pointer keeps its bytes alive
// until the messages sharing it are decoded.
func stringOf(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

// ipcRequest takes a batch of messages the bridge posted with fetch
// (bridge.IPC), a line each with the window's secret, as the script
// message handler takes them one by one, and reports whether req was one.
// Other requests to the path, without the secret, go on to the scheme's
// handler. Main thread only.
func (w *Window) ipcRequest(req *platform.SchemeRequest) bool {
	if req.Method != "POST" || req.Body == nil || w.secret == "" {
		return false
	}
	if u, err := url.Parse(req.URL); err != nil || u.Path != bridge.IPCPath {
		return false
	}
	body, ok := req.BodyBytes()
	if !ok {
		// A body that streams (every backend holds its body in memory):
		// read it whole, and put it back for the handler.
		body, _ = io.ReadAll(req.Body)
		req.Body = platform.BytesBody(body)
	}
	if !bytes.HasPrefix(body, stringBytes(w.secret)) {
		return false
	}
	// Split the batch in place, its messages sharing its bytes: no copy of
	// the whole batch.
	for line := range bytes.SplitSeq(body, []byte{'\n'}) {
		w.handleMessage(stringOf(line))
	}
	req.BodyReservation.Release()
	req.Responder.Respond(204, nil) // http.StatusNoContent
	req.Responder.Finish()
	return true
}

// serveUnlinked answers a request of an app that does not import package
// protocol and did not call SetFrontend, so it has no handler and no
// frontend, as the serving would without any (a test checks that the
// answers are the same, the page of mygo:// apart): the only scheme such an app has is mygo, which says it has no
// frontend, and a request of another gets what a scheme without a handler
// gets.
func serveUnlinked(win *Window, req *platform.SchemeRequest) {
	resp := req.Responder
	if scheme, _, _ := strings.Cut(req.URL, ":"); !strings.EqualFold(scheme, frontendScheme) {
		resp.Respond(404, map[string][]string{"Content-Type": {"text/plain; charset=utf-8"}})
		resp.Finish()
		return
	}
	if !validRequest(req) {
		resp.Respond(400, map[string][]string{"Content-Type": {"text/plain; charset=utf-8"}})
		resp.Finish()
		return
	}
	header := map[string][]string{}
	if allowCORS(win, header, req.Method, req.Header) {
		resp.Respond(204, header) // a preflight, answered here
		resp.Finish()
		return
	}
	header["Content-Type"] = []string{"text/html; charset=utf-8"}
	resp.Respond(404, header)
	page := []byte(noFrontendPage)
	if body, ok := resp.(platform.SchemeBodyWriter); ok {
		// The body goes to the backend off the main thread.
		go func() {
			_ = body.WriteBody(page)
			postMain(resp.Finish)
		}()
		return
	}
	resp.Write(page)
	resp.Finish()
}

// noFrontendPage is what mygo:// answers in an app that does not import
// package protocol.
const noFrontendPage = `<!doctype html>
<meta charset="utf-8">
<title>No frontend</title>
<style>body{font:15px/1.5 system-ui,sans-serif;margin:3em;color:#444}code{font-size:90%}</style>
<h1>No frontend</h1>
<p>Run the app with <code>mygo dev</code>, which loads <code>devUrl</code> from mygo.config.ts,
or build it with <code>mygo build</code>, which embeds <code>frontendDist</code>.</p>
<p>An app built another way calls <code>mygo.SetFrontend</code>.</p>
`

// validRequest reports whether http.NewRequest would make a request of req:
// its method is a token and its URL parses. serveScheme answers 400 to the
// others, and so does serveUnlinked, which has no net/http to ask.
func validRequest(req *platform.SchemeRequest) bool {
	for _, r := range req.Method {
		if r >= 128 || !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", r)) {
			return false
		}
	}
	_, err := url.Parse(req.URL)
	return err == nil
}

func (h *windowHandler) SchemeDownload(rawURL string) {
	if l := schemeServing(rawURL); l != nil {
		// ctl is the download's controls' write, nil unless the app
		// controls it (schemeControl): set by Started, read by the writes
		// after it, on the download's goroutine.
		var ctl func(length int64, n int) error
		go l.Download(schemehook.Download{
			URL: rawURL,
			// As schemeCall: handlers tell the page with CallerPage(r.Context()).
			Context: context.WithValue(context.WithValue(context.Background(), callerKey{}, h.w.top()), pageKey{}, h.w.pg),
			Started: func(name string) (path string) {
				onMain(func() {
					servingScheme = true // DownloadStarted resets it
					path = h.DownloadStarted(rawURL, name)
					ctl, schemeControl = schemeControl, nil
				})
				return path
			},
			Wrote: func(length int64, n int) error {
				if ctl == nil {
					return nil
				}
				return ctl(length, n)
			},
			Finished: func(path string, err error) {
				postMain(func() { h.DownloadFinished(rawURL, path, err) })
			},
		})
		return
	}
	// What the serving reports of an app that has no handler and no frontend.
	err := fmt.Errorf("mygo: cannot download %s", rawURL)
	if scheme, _, _ := strings.Cut(rawURL, ":"); strings.EqualFold(scheme, frontendScheme) && validRequest(&platform.SchemeRequest{URL: rawURL}) {
		err = fmt.Errorf("mygo: downloading %s: 404 Not Found", rawURL)
	}
	postMain(func() { h.DownloadFinished(rawURL, "", err) })
}

// allowCORS lets the app's own pages read responses of custom schemes,
// which are other origins than theirs: the frontend, another scheme, or
// the dev server fetching thumbs://localhost/ for example. It sets the
// CORS headers for those origins, which handlers may still override, and
// reports whether the request is a preflight it answered. Pages of other
// sites get no CORS headers, unless the window trusts them
// (PageOptions.TrustedOrigins); a view without bindings gets none.
func allowCORS(win *Window, header map[string][]string, requestMethod string, request map[string][]string) (preflight bool) {
	origin := headerGet(request, "Origin")
	if origin == "" || origin == "null" || win.noBindings || !win.isTrusted(appOrigin(origin)) {
		return false
	}
	headerSet(header, "Access-Control-Allow-Origin", origin)
	headerSet(header, "Access-Control-Expose-Headers", "*")
	key := textproto.CanonicalMIMEHeaderKey("Vary")
	header[key] = append(header[key], "Origin")
	method := headerGet(request, "Access-Control-Request-Method")
	if requestMethod != "OPTIONS" || method == "" {
		return false
	}
	headerSet(header, "Access-Control-Allow-Methods", method)
	if h := headerGet(request, "Access-Control-Request-Headers"); h != "" {
		headerSet(header, "Access-Control-Allow-Headers", h)
	}
	headerSet(header, "Access-Control-Max-Age", "600")
	return true
}

// headerGet and headerSet are http.Header's Get and Set, on the map type
// the backends and platform use, so that answering a request does not need
// net/http (serveUnlinked).
func headerGet(h map[string][]string, key string) string {
	if v := h[textproto.CanonicalMIMEHeaderKey(key)]; len(v) > 0 {
		return v[0]
	}
	return ""
}

func headerSet(h map[string][]string, key, value string) {
	h[textproto.CanonicalMIMEHeaderKey(key)] = []string{value}
}

// schemeHosts is set where the webview serves custom schemes at
// http://[<host>.]<scheme>.localhost (WebView2). Elsewhere, such an origin
// is a server on the loopback interface, not the app's.
var schemeHosts = runtime.GOOS == "windows"

// appOrigin maps the origin WebView2 gives pages of a custom scheme,
// http://<scheme>.localhost or http://<host>.<scheme>.localhost, back to
// <scheme>://localhost or <scheme>://<host>, as the rest of MyGo names it.
func appOrigin(origin string) string {
	if !schemeHosts {
		return origin
	}
	return schemehost.AppOrigin(origin, isAppScheme)
}

func isAppScheme(scheme string) bool { return scheme == frontendScheme || schemehook.Handled(scheme) }

// appURL maps a URL WebView2 gives a page of a custom scheme back to that
// scheme's, as the Windows backend does for Page.URL.
func appURL(raw string) string {
	if !schemeHosts {
		return raw
	}
	return schemehost.AppURL(raw, isAppScheme)
}

// appURLs maps the URLs of text, a stack, that WebView2 gives scripts of
// custom schemes back to those schemes' (appURL), leaving the rest as it
// is. A URL ends at a space or a parenthesis, as in V8's frames ("at f
// (http://app.localhost/main.js:3:7)"), and only its scheme and host
// change, so the end matters only after the host.
func appURLs(text string) string {
	if !schemeHosts || !strings.Contains(text, "http://") {
		return text
	}
	var b strings.Builder
	for {
		i := strings.Index(text, "http://")
		if i < 0 {
			break
		}
		b.WriteString(text[:i])
		rest := text[i+len("http://"):]
		end := strings.IndexAny(rest, "/?# \t\r\n()")
		if end < 0 {
			end = len(rest)
		}
		host := rest[:end]
		if scheme, h, ok := schemehost.AppHost(host, isAppScheme); ok && !strings.ContainsAny(host, ":@") {
			b.WriteString(scheme + "://" + h)
		} else {
			b.WriteString("http://" + host)
		}
		text = rest[end:]
	}
	b.WriteString(text)
	return b.String()
}

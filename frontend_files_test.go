//go:build !js

package mygo

import (
	"bytes"
	"context"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/internal/httplite"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/schemehook"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/protocol"
)

type filesRecorder struct {
	header map[string][]string
	status int
	body   bytes.Buffer
}

func (r *filesRecorder) Header() map[string][]string { return r.header }
func (r *filesRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}

func (r *filesRecorder) Write(p []byte) (int, error) {
	r.WriteHeader(200)
	return r.body.Write(p)
}

// testFrontend is a frontend with the files the frontend's requests hit. It
// gives their extensions the types of Go's own table: package mime, which
// net/http asks, prefers the system's (a Windows registry may say
// application/javascript of .js), and the tests compare with net/http.
func testFrontend() fstest.MapFS {
	for ext, typ := range map[string]string{
		".html": "text/html; charset=utf-8",
		".js":   "text/javascript; charset=utf-8",
		".css":  "text/css; charset=utf-8",
		".svg":  "image/svg+xml",
		".json": "application/json",
		".mp4":  "video/mp4",
		".txt":  "text/plain; charset=utf-8",
	} {
		if err := mime.AddExtensionType(ext, typ); err != nil {
			panic(err)
		}
	}
	return fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html><title>app</title>")},
		"assets/app.js":        {Data: []byte("console.log(1)")},
		"assets/app.css":       {Data: []byte("body{}")},
		"assets/logo.svg":      {Data: []byte("<svg></svg>")},
		"assets/data.json":     {Data: []byte(`{"a":1}`)},
		"video.mp4":            {Data: []byte(strings.Repeat("0123456789", 100))},
		"about/index.html":     {Data: []byte("<!doctype html><title>about</title>")},
		"notes/README":         {Data: []byte("plain text\n")},
		"notes/page.unknownxt": {Data: []byte("<html><body>hi</body></html>")},
		"notes/blob.unknownxt": {Data: []byte{0, 1, 2, 3, 4}},
		"empty.txt":            {Data: nil},
	}
}

type filesCase struct {
	method, path string
	header       map[string]string
}

func (c filesCase) name() string {
	name := c.method + " " + c.path
	for k, v := range c.header {
		name += " " + k + ": " + v
	}
	return name
}

var filesCases = []filesCase{
	{"GET", "/", nil},
	{"GET", "", nil},
	{"GET", "/index.html", nil},
	{"GET", "/index.html?x=1", nil},
	{"GET", "/assets/app.js", nil},
	{"GET", "/assets/app.css", nil},
	{"GET", "/assets/logo.svg", nil},
	{"GET", "/assets/data.json", nil},
	{"GET", "/assets/missing.js", nil},
	{"GET", "/settings", nil},     // a client-side route
	{"GET", "/settings/a/b", nil}, // a nested one
	{"GET", "/about", nil},
	{"GET", "/about?tab=1", nil},
	{"GET", "/about/", nil},
	{"GET", "/assets/app.js/", nil},
	{"GET", "/notes/README", nil},
	{"GET", "/notes/page.unknownxt", nil},
	{"GET", "/notes/blob.unknownxt", nil},
	{"GET", "/empty.txt", nil},
	{"GET", "/../index.html", nil},
	{"HEAD", "/video.mp4", nil},
	{"GET", "/video.mp4", nil},
	{"GET", "/video.mp4", map[string]string{"Range": "bytes=0-9"}},
	{"GET", "/video.mp4", map[string]string{"Range": "bytes=990-"}},
	{"GET", "/video.mp4", map[string]string{"Range": "bytes=-5"}},
	{"GET", "/video.mp4", map[string]string{"Range": "bytes=10-5000"}},
	{"GET", "/video.mp4", map[string]string{"Range": "bytes=1000-"}},
	{"GET", "/video.mp4", map[string]string{"Range": "bytes=0-9", "If-Range": `"x"`}},
	{"HEAD", "/video.mp4", map[string]string{"Range": "bytes=100-199"}},
}

// The frontend's file server, which package mygo has without net/http,
// answers the frontend's requests as protocol.FileServer does with it:
// statuses, the headers that matter and bodies.
func TestServeFilesAsFileServer(t *testing.T) {
	fsys := testFrontend()
	ref := protocol.FileServer(fsys)
	for _, c := range filesCases {
		t.Run(c.name(), func(t *testing.T) {
			hr := httptest.NewRequest(c.method, "mygo://localhost"+c.path, nil)
			header := map[string][]string{}
			for k, v := range c.header {
				hr.Header.Set(k, v)
				httplite.Header(header).Set(k, v)
			}
			want := httptest.NewRecorder()
			ref.ServeHTTP(want, hr)

			got := &filesRecorder{header: map[string][]string{}}
			serveFiles(fsys, got, c.method, "mygo://localhost"+c.path, header)
			if got.status == 0 {
				got.status = 200
			}
			if got.status != want.Code {
				t.Fatalf("status %d, FileServer's %d", got.status, want.Code)
			}
			for _, h := range []string{"Content-Type", "Content-Range", "Location", "Accept-Ranges", "X-Content-Type-Options"} {
				if g, w := httplite.Header(got.header).Get(h), want.Header().Get(h); g != w {
					t.Errorf("%s %q, FileServer's %q", h, g, w)
				}
			}
			// net/http leaves Content-Length out of the responses it writes
			// whole (the SPA's index.html), and writes it otherwise.
			if g, w := httplite.Header(got.header).Get("Content-Length"), want.Header().Get("Content-Length"); w != "" && g != w {
				t.Errorf("Content-Length %q, FileServer's %q", g, w)
			}
			if !bytes.Equal(got.body.Bytes(), want.Body.Bytes()) {
				t.Errorf("body %q, FileServer's %q", got.body.Bytes(), want.Body.Bytes())
			}
		})
	}
}

// TestFrontendWithoutProtocolAnswersAsServing: a window of an app that
// called SetFrontend and does not link package protocol answers the
// frontend's requests as the serving of package protocol does, through
// the webview's responder, which takes the body as Write or as WriteBody:
// the status, the headers the page sees (but Content-Length, which net/http
// leaves out of the responses it writes whole) and the body.
func TestFrontendWithoutProtocolAnswersAsServing(t *testing.T) {
	linked := unlinkedScheme(t)
	win, fw := testWindow(t, WindowOptions{Page: PageOptions{TrustedOrigins: []string{"https://partner.example"}}})
	SetFrontend(testFrontend())
	cases := append([]filesCase{
		{"GET", "/%zz", nil},
		{"BAD METHOD", "/", nil},
		{"GET", "/assets/app.js", map[string]string{"Origin": "mygo://localhost"}},
		{"GET", "/", map[string]string{"Origin": "https://evil.example"}},
		{"OPTIONS", "/assets/data.json", map[string]string{"Origin": "https://partner.example", "Access-Control-Request-Method": "PUT"}},
		{"POST", "/api", nil},
	}, filesCases...)
	for _, c := range cases {
		for _, bodyWriter := range []bool{false, true} {
			answer := func(serve func(*platform.SchemeRequest)) *schemeRec {
				rec := newSchemeRec()
				var resp platform.SchemeResponder = rec
				if bodyWriter {
					resp = bodyRec{rec}
				}
				req := &platform.SchemeRequest{Context: context.Background(), Method: c.method, URL: "mygo://localhost" + c.path, Header: map[string][]string{}, Responder: resp}
				for k, v := range c.header {
					httplite.Header(req.Header).Set(k, v)
				}
				onMain(func() { serve(req) })
				awaitScheme(t, rec)
				delete(rec.header, "Content-Length")
				return rec
			}
			want := answer(func(req *platform.SchemeRequest) { linked.Serve(req, win.schemeCall(req)) })
			got := answer(func(req *platform.SchemeRequest) { fw.H.SchemeRequest(req) })
			if got.status != want.status || !reflect.DeepEqual(got.header, want.header) || string(got.body) != string(want.body) || got.failed != want.failed {
				t.Errorf("%s (body as WriteBody: %v):\nserving:  %d %v %q %v\nmygo:     %d %v %q %v",
					c.name(), bodyWriter, want.status, want.header, want.body, want.failed, got.status, got.header, got.body, got.failed)
			}
		}
	}
}

// TestFrontendWithoutProtocolDownloads: a file of the frontend downloads in
// an app without package protocol as it does with it, and a missing one
// fails the same.
func TestFrontendWithoutProtocolDownloads(t *testing.T) {
	linked := unlinkedScheme(t)
	App.SetPath(PathDownloads, t.TempDir())
	defer App.SetPath(PathDownloads, "")
	w, fw := testWindow(t, WindowOptions{})
	SetFrontend(testFrontend())
	done := make(chan *Download, 1)
	defer w.Page().OnDownloadDone(func(d *Download) { done <- d })()
	download := func(url string) (string, string) {
		onMain(func() { fw.H.SchemeDownload(url) })
		d := wait.For(t, "the download of "+url, done)
		if d.Err != nil {
			return "", d.Err.Error()
		}
		b, err := os.ReadFile(d.Path)
		if err != nil {
			t.Fatal(err)
		}
		os.Remove(d.Path)
		return string(b), ""
	}
	for _, url := range []string{"mygo://localhost/assets/data.json", "mygo://localhost/missing.js", "mygo://localhost/%zz"} {
		schemehook.Linked.Store(linked)
		wantBody, wantErr := download(url)
		schemehook.Linked.Store(nil)
		gotBody, gotErr := download(url)
		if gotBody != wantBody || gotErr != wantErr {
			t.Errorf("%s: without protocol %q %q, with it %q %q", url, gotBody, gotErr, wantBody, wantErr)
		}
	}
}

// typeByExtension has a type for the files of a frontend, which parses. It is
// Go's own table: the system's tables, which mime.TypeByExtension reads too,
// may name some otherwise (macOS: .ico image/x-icon, .wav audio/x-wav, .xml
// application/xml), which the webviews take alike.
func TestTypeByExtension(t *testing.T) {
	for _, ext := range []string{".html", ".HTML", ".js", ".mjs", ".css", ".json", ".svg", ".png", ".jpg", ".webp", ".avif",
		".gif", ".ico", ".wasm", ".mp4", ".webm", ".mp3", ".ogg", ".wav", ".txt", ".xml", ".pdf", ".zip", ".woff", ".woff2", ".ttf", ".otf"} {
		got := typeByExtension(ext)
		if _, _, err := mime.ParseMediaType(got); err != nil {
			t.Errorf("typeByExtension(%q) = %q: %v", ext, got, err)
		}
	}
	if got := typeByExtension(".unknownxt"); got != "" {
		t.Errorf("an unknown extension has %q", got)
	}
}

// What net/http would sniff of a body: package mygo tells HTML, other text
// and bytes apart without it, for the frontend's files of extensions the
// system does not know.
func TestSniffContentTypeWithoutNetHTTP(t *testing.T) {
	for _, b := range []string{
		"<!DOCTYPE html><p>x", "  \n<html>", "<HEAD>", "<script>1</script>", "<!-- c -->",
		"plain text\n", "", "{\"a\":1}", "\x00\x01\x02", "a\x1bb",
	} {
		if got, want := schemehook.SniffContentType([]byte(b)), http.DetectContentType([]byte(b)); got != want {
			t.Errorf("SniffContentType(%q) = %q, http.DetectContentType's %q", b, got, want)
		}
	}
}

func TestParseRange(t *testing.T) {
	for _, c := range []struct {
		s             string
		size          int64
		start, length int64
		ok            bool
	}{
		{"bytes=0-9", 100, 0, 10, true},
		{"bytes=90-", 100, 90, 10, true},
		{"bytes=-10", 100, 90, 10, true},
		{"bytes=-1000", 100, 0, 100, true},
		{"bytes=50-1000", 100, 50, 50, true},
		{"bytes=100-", 100, 0, 0, false},
		{"bytes=-0", 100, 0, 0, false},
		{"bytes=0-1,5-6", 100, 0, -1, true},
		{"items=0-1", 100, 0, -1, true},
		{"bytes=5-1", 100, 0, -1, true},
		{"bytes=x-1", 100, 0, -1, true},
	} {
		start, length, ok := parseRange(c.s, c.size)
		if start != c.start || length != c.length || ok != c.ok {
			t.Errorf("parseRange(%q, %d) = %d, %d, %v; want %d, %d, %v", c.s, c.size, start, length, ok, c.start, c.length, c.ok)
		}
	}
}

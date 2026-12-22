package schemehook

import (
	"bytes"
	"fmt"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/internal/httplite"
	"github.com/egoist/mygo/internal/platform"
)

// The app's frontend, which mygo.SetFrontend and protocol.SetFrontend set and
// the serving of mygo:// reads.
var frontend atomic.Pointer[frontendFS]

type frontendFS struct{ fsys fs.FS }

// SetFrontend makes fsys the app's frontend.
func SetFrontend(fsys fs.FS) { frontend.Store(&frontendFS{fsys}) }

// Frontend returns the app's frontend, nil if it has none.
func Frontend() fs.FS {
	if f := frontend.Load(); f != nil {
		return f.fsys
	}
	return nil
}

// Sniff tells the content type of a body whose response names none:
// http.DetectContentType, which package protocol sets when an app links
// net/http, or else SniffContentType.
var Sniff = SniffContentType

// SniffContentType is what http.DetectContentType says of HTML, other text
// and bytes, without net/http: what the frontend's files of extensions the
// system does not know are.
func SniffContentType(b []byte) string {
	b = b[:min(len(b), 512)]
	t := bytes.TrimLeft(b, "\t\n\x0c\r ")
	for _, sig := range []string{"<!doctype html", "<html", "<head", "<body", "<script", "<!--"} {
		if len(t) >= len(sig) && strings.EqualFold(string(t[:len(sig)]), sig) {
			return "text/html; charset=utf-8"
		}
	}
	for _, c := range b {
		if c <= 0x08 || c == 0x0b || 0x0e <= c && c <= 0x1a || 0x1c <= c && c <= 0x1f {
			return "application/octet-stream"
		}
	}
	return "text/plain; charset=utf-8"
}

// Writer writes the response of a custom scheme's request to the webview.
// Body bytes are buffered and handed to the main thread in chunks, or
// written to backends that take them on the serving goroutine
// (platform.SchemeBodyWriter). Package protocol wraps it in an
// http.ResponseWriter.
type Writer struct {
	req         *platform.SchemeRequest
	call        Call
	header      httplite.Header
	status      int
	wroteHeader bool
	buf         []byte
	// chunked is set once the body filled a chunk: the next ones are
	// allocated whole.
	chunked    bool
	sentHeader bool
	finished   bool
	// body takes the body from this goroutine, if the backend can
	// (platform.SchemeBodyWriter); err is its first error.
	body platform.SchemeBodyWriter
	err  error
	// queued holds a token per chunk waiting for the main thread.
	queued chan struct{}
}

const (
	schemeChunk = 256 << 10
	// A handler faster than the main thread waits once this many chunks
	// wait for it, so a large body does not pile up in memory.
	schemeQueued = 4
)

// NewWriter returns the writer of the response to req.
func NewWriter(req *platform.SchemeRequest, call Call) *Writer {
	return &Writer{req: req, call: call, header: httplite.Header{}}
}

// Header returns the header of the response, an http.Header.
func (w *Writer) Header() map[string][]string { return w.header }

// WriteHeader sets the status of the response, once.
func (w *Writer) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.status = status
}

// Write appends p to the body.
func (w *Writer) Write(p []byte) (int, error) {
	if err := w.writeErr(); err != nil {
		return 0, err
	}
	if !w.wroteHeader {
		w.WriteHeader(httplite.StatusOK)
	}
	for n := 0; n < len(p); {
		if w.buf == nil && w.chunked {
			w.buf = make([]byte, 0, schemeChunk)
		}
		k := min(len(p)-n, schemeChunk-len(w.buf))
		w.buf = append(w.buf, p[n:n+k]...)
		n += k
		if len(w.buf) == schemeChunk {
			w.chunked = true
			w.Flush()
			if err := w.writeErr(); err != nil {
				return n, err
			}
		}
	}
	return len(p), nil
}

// writeErr reports why the body can no longer be written.
func (w *Writer) writeErr() error {
	if w.err != nil {
		return w.err
	}
	return w.req.Context.Err()
}

// Flush sends buffered data to the page.
func (w *Writer) Flush() {
	if !w.wroteHeader {
		w.WriteHeader(httplite.StatusOK)
	}
	if !w.sentHeader {
		w.sentHeader = true
		if w.header.Get("Content-Type") == "" && w.status != httplite.StatusNoContent && w.status != 304 {
			w.header.Set("Content-Type", Sniff(w.buf))
		}
		status, header, resp := w.status, w.header.Clone(), w.req.Responder
		if body, ok := resp.(platform.SchemeBodyWriter); ok {
			// The body goes to the backend from here, once it responded.
			w.call.OnMain(func() { resp.Respond(status, header) })
			w.body = body
		} else {
			w.call.PostMain(func() { resp.Respond(status, header) })
		}
	}
	switch {
	case len(w.buf) == 0:
	case w.body != nil:
		if w.err == nil {
			w.err = w.body.WriteBody(w.buf)
		}
		w.buf = w.buf[:0] // written: the buffer is free again
	default:
		chunk, resp := w.buf, w.req.Responder
		w.buf = nil
		if w.queued == nil {
			w.queued = make(chan struct{}, schemeQueued)
		}
		w.queued <- struct{}{}
		if !w.call.PostMain(func() { resp.Write(chunk); <-w.queued }) {
			<-w.queued
		}
	}
}

// Panicked answers 500 if the handler that panicked wrote no header.
func (w *Writer) Panicked() {
	if !w.wroteHeader {
		w.header = httplite.Header{}
		w.WriteHeader(500) // http.StatusInternalServerError
	}
}

// Finish sends what is left of the response and ends it.
func (w *Writer) Finish() {
	if w.finished {
		return
	}
	w.finished = true
	w.Flush()
	resp := w.req.Responder
	w.call.PostMain(resp.Finish)
}

// ServeDownload serves d with serve, which writes the response into the
// file the window chose with the DownloadWriter it is given, and finishes
// d: a handler's panic fails the download rather than ending the app.
// filename, if not nil, reads the name of the file from a Content-Disposition
// (mime.ParseMediaType, which package mygo leaves out: its init costs every
// app); else, or without one, the name is the URL's last element.
func ServeDownload(d Download, filename func(contentDisposition string) string, serve func(w *DownloadWriter)) {
	rw := &DownloadWriter{d: d, header: httplite.Header{}, filename: filename}
	if !serveDownload(d.URL, rw, serve) {
		// The part of the file written is removed; the download fails at
		// the path it had, if it started.
		path := ""
		if rw.file != nil {
			rw.file.Close()
			os.Remove(rw.path)
			path = rw.path
		}
		d.Finished(path, fmt.Errorf("mygo: downloading %s: the handler panicked", d.URL))
		return
	}
	rw.WriteHeader(httplite.StatusOK) // nothing written
	if rw.file == nil {
		if rw.err != nil {
			d.Finished(rw.path, rw.err) // "" unless the file could not be made
		}
		return // canceled
	}
	if err := rw.file.Close(); rw.err == nil {
		rw.err = err
	}
	if rw.err != nil {
		os.Remove(rw.path)
	}
	d.Finished(rw.path, rw.err)
}

// serveDownload runs serve, reporting false if it panicked: a page can
// start a download, so a handler's panic must not end the app.
func serveDownload(rawURL string, rw *DownloadWriter, serve func(w *DownloadWriter)) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("mygo: scheme handler panic for %s: %v", rawURL, r)
			ok = false
		}
	}()
	serve(rw)
	return true
}

// DownloadWriter writes a response into the file the window chose.
type DownloadWriter struct {
	d        Download
	header   httplite.Header
	filename func(string) string
	wrote    bool
	path     string
	file     *os.File
	err      error
}

// Header returns the header of the response, an http.Header.
func (d *DownloadWriter) Header() map[string][]string { return d.header }

// WriteHeader starts the download, or fails it for a status of an error.
func (d *DownloadWriter) WriteHeader(status int) {
	if d.wrote {
		return
	}
	d.wrote = true
	if status >= 400 {
		d.err = fmt.Errorf("mygo: downloading %s: %d %s", d.d.URL, status, httplite.StatusText(status))
		return
	}
	name := ""
	if d.filename != nil {
		name = d.filename(d.header.Get("Content-Disposition"))
	}
	if name == "" {
		if u, err := url.Parse(d.d.URL); err == nil {
			name = path.Base(u.Path)
		}
	}
	d.path = d.d.Started(name)
	if d.path == "" {
		return
	}
	d.file, d.err = os.Create(d.path)
	if d.err != nil {
		d.file = nil
	}
}

// Write writes b into the file.
func (d *DownloadWriter) Write(b []byte) (int, error) {
	d.WriteHeader(httplite.StatusOK)
	if d.file == nil || d.err != nil {
		return len(b), nil // canceled: drain
	}
	if d.d.Wrote != nil {
		length, _ := strconv.ParseInt(d.header.Get("Content-Length"), 10, 64)
		if d.err = d.d.Wrote(length, len(b)); d.err != nil {
			return len(b), nil
		}
	}
	n, err := d.file.Write(b)
	if err != nil {
		d.err = err
	}
	return n, err
}

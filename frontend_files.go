//go:build !js

package mygo

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/url"
	"path"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/internal/httplite"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/schemehook"
)

// SetFrontend serves fsys as the app's frontend at mygo://localhost/. Paths
// without a file extension that match no file serve index.html, for
// client-side routing.
//
// `mygo build` calls it with the frontendDist files it embeds into the app,
// from a file it adds, so apps rarely need to; and `mygo dev` without a dev
// server calls it with the files on disk. Call it to ship a frontend without
// the mygo CLI, e.g. from an embed.FS.
//
// The frontend is served without net/http, which an app links only when it
// imports package protocol (protocol.SetFrontend is this function); such an
// app serves it with protocol.FileServer, which answers the same.
func SetFrontend(fsys fs.FS) {
	schemehook.SetFrontend(fsys)
	frontendServing.Store(&schemehook.Serving{Serve: serveFrontend, Download: downloadFrontend})
}

// frontendServing serves mygo:// in an app that called SetFrontend and does
// not link package protocol: set by SetFrontend, so that other apps link
// none of the file server.
var frontendServing atomic.Pointer[schemehook.Serving]

// schemeServing returns what serves rawURL: package protocol, if the app
// links it, or else the frontend of SetFrontend for mygo://; nil if nothing
// does (serveUnlinked answers).
func schemeServing(rawURL string) *schemehook.Serving {
	if l := schemehook.Linked.Load(); l != nil {
		return l
	}
	if scheme, _, _ := strings.Cut(rawURL, ":"); strings.EqualFold(scheme, frontendScheme) {
		return frontendServing.Load()
	}
	return nil
}

// serveFrontend answers a request of mygo:// on the main thread, as package
// protocol does, with the frontend's files.
func serveFrontend(req *platform.SchemeRequest, call schemehook.Call) {
	go func() {
		w := schemehook.NewWriter(req, call)
		defer func() {
			if r := recover(); r != nil {
				log.Printf("mygo: panic serving %s: %v\n%s", req.URL, r, debug.Stack())
				w.Panicked()
			}
			w.Finish()
		}()
		defer req.BodyReservation.Release() // as package protocol's serving
		if !validRequest(req) {
			w.WriteHeader(400) // http.StatusBadRequest
			return
		}
		if call.CORS(w.Header(), req.Method, req.Header) {
			w.WriteHeader(httplite.StatusNoContent) // a preflight, answered here
			return
		}
		serveFiles(schemehook.Frontend(), w, req.Method, req.URL, req.Header)
	}()
}

// downloadFrontend downloads a file of the frontend, as package protocol does.
func downloadFrontend(d schemehook.Download) {
	if !validRequest(&platform.SchemeRequest{Method: "GET", URL: d.URL}) {
		d.Finished("", fmt.Errorf("mygo: cannot download %s", d.URL))
		return
	}
	schemehook.ServeDownload(d, nil, func(w *schemehook.DownloadWriter) {
		serveFiles(schemehook.Frontend(), w, "GET", d.URL, map[string][]string{})
	})
}

// filesWriter is the http.ResponseWriter that serveFiles writes to.
type filesWriter interface {
	Header() map[string][]string
	WriteHeader(status int)
	Write(p []byte) (int, error)
}

// serveFiles serves the app's frontend from fsys, as protocol.FileServer
// serves files with net/http, which package mygo leaves out (see
// schemehook): a file with the content type of its extension, or else of
// its first bytes; index.html for a directory, and for an unknown path
// without an extension, so that client side routers work; and a single
// range of bytes, which media elements ask for. A directory without
// index.html is not found rather than listed. A nil fsys has no files.
func serveFiles(fsys fs.FS, w filesWriter, method, rawURL string, reqHeader map[string][]string) {
	header := httplite.Header(w.Header())
	u, err := url.Parse(rawURL)
	if err != nil {
		w.WriteHeader(400) // http.StatusBadRequest
		return
	}
	if fsys == nil {
		notFound(w)
		return
	}
	upath := u.Path
	if !strings.HasPrefix(upath, "/") {
		upath = "/" + upath
	}
	name := strings.TrimPrefix(path.Clean(upath), "/")
	if name == "" {
		name = "."
	}
	info, err := fs.Stat(fsys, name)
	if err != nil && path.Ext(name) == "" {
		if info, err = fs.Stat(fsys, "index.html"); err != nil || info.IsDir() {
			notFound(w)
			return
		}
		header.Set("Content-Type", "text/html; charset=utf-8")
		serveFile(fsys, "index.html", info, w, method, reqHeader, false)
		return
	}
	if strings.HasSuffix(upath, "/index.html") {
		redirect(w, u, "./") // as net/http: a directory's index is the directory
		return
	}
	if err != nil {
		notFound(w)
		return
	}
	if info.IsDir() {
		if !strings.HasSuffix(upath, "/") {
			redirect(w, u, path.Base(upath)+"/")
			return
		}
		name = path.Join(name, "index.html")
		if info, err = fs.Stat(fsys, name); err != nil || info.IsDir() {
			notFound(w)
			return
		}
	} else if strings.HasSuffix(upath, "/") {
		redirect(w, u, "../"+path.Base(upath))
		return
	}
	serveFile(fsys, name, info, w, method, reqHeader, true)
}

// serveFile serves the file name of fsys, whose info is info, the range
// that the request asks for if ranges is set.
func serveFile(fsys fs.FS, name string, info fs.FileInfo, w filesWriter, method string, reqHeader map[string][]string, ranges bool) {
	header := httplite.Header(w.Header())
	f, err := fsys.Open(name)
	if err != nil {
		notFound(w)
		return
	}
	defer func() { f.Close() }()
	size := info.Size()
	if header.Get("Content-Type") == "" {
		ctype := typeByExtension(path.Ext(name))
		if ctype == "" {
			// The first bytes tell, as net/http sniffs them: read them, then
			// start again.
			var buf [512]byte
			n, _ := io.ReadFull(f, buf[:])
			ctype = schemehook.Sniff(buf[:n])
			if s, ok := f.(io.Seeker); ok {
				_, err = s.Seek(0, io.SeekStart)
			} else {
				f.Close()
				f, err = fsys.Open(name)
			}
			if err != nil {
				w.WriteHeader(500) // http.StatusInternalServerError
				return
			}
		}
		header.Set("Content-Type", ctype)
	}
	status, start, length := httplite.StatusOK, int64(0), size
	if ranges {
		header.Set("Accept-Ranges", "bytes")
		if rng := headerGet(reqHeader, "Range"); rng != "" && headerGet(reqHeader, "If-Range") == "" {
			s, l, ok := parseRange(rng, size)
			switch {
			case !ok:
				// As http.Error answers it.
				delete(header, "Accept-Ranges")
				header.Set("Content-Type", "text/plain; charset=utf-8")
				header.Set("X-Content-Type-Options", "nosniff")
				header.Set("Content-Range", "bytes */"+strconv.FormatInt(size, 10))
				w.WriteHeader(416) // http.StatusRequestedRangeNotSatisfiable
				_, _ = io.WriteString(w, "invalid range: failed to overlap\n")
				return
			case l >= 0:
				status, start, length = 206, s, l // http.StatusPartialContent
				header.Set("Content-Range", "bytes "+strconv.FormatInt(s, 10)+"-"+strconv.FormatInt(s+l-1, 10)+"/"+strconv.FormatInt(size, 10))
			}
		}
	}
	header.Set("Content-Length", strconv.FormatInt(length, 10))
	w.WriteHeader(status)
	if method == "HEAD" {
		return
	}
	if start > 0 {
		if s, ok := f.(io.Seeker); ok {
			if _, err := s.Seek(start, io.SeekStart); err != nil {
				return
			}
		} else if _, err := io.CopyN(io.Discard, f, start); err != nil {
			return
		}
	}
	_, _ = io.CopyN(w, f, length)
}

// parseRange parses the value of a Range header for a body of size bytes.
// It returns the one range it asks for, or a length of -1 when the whole
// body is served instead: several ranges, which a server may answer with
// the whole body, or a header it does not understand. ok is false when
// the range is outside the body.
func parseRange(s string, size int64) (start, length int64, ok bool) {
	spec, found := strings.CutPrefix(s, "bytes=")
	if !found || strings.Contains(spec, ",") {
		return 0, -1, true
	}
	first, last, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return 0, -1, true
	}
	first, last = strings.TrimSpace(first), strings.TrimSpace(last)
	if first == "" {
		// The last bytes: -n.
		n, err := strconv.ParseInt(last, 10, 64)
		if err != nil || n < 0 {
			return 0, -1, true
		}
		if n == 0 || size == 0 {
			return 0, 0, false
		}
		n = min(n, size)
		return size - n, n, true
	}
	i, err := strconv.ParseInt(first, 10, 64)
	if err != nil || i < 0 {
		return 0, -1, true
	}
	if i >= size {
		return 0, 0, false
	}
	j := size - 1
	if last != "" {
		if j, err = strconv.ParseInt(last, 10, 64); err != nil || j < i {
			return 0, -1, true
		}
		j = min(j, size-1)
	}
	return i, j - i + 1, true
}

func notFound(w filesWriter) {
	header := httplite.Header(w.Header())
	header.Set("Content-Type", "text/plain; charset=utf-8")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(404) // http.StatusNotFound
	_, _ = io.WriteString(w, "404 page not found\n")
}

// redirect sends the request to location, relative to its URL u, with u's
// query.
func redirect(w filesWriter, u *url.URL, location string) {
	if u.RawQuery != "" {
		location += "?" + u.RawQuery
	}
	httplite.Header(w.Header()).Set("Location", location)
	w.WriteHeader(301) // http.StatusMovedPermanently
}

// typeByExtension is mime.TypeByExtension of the extensions a frontend has,
// without package mime, whose init every app would pay for (about 30 KB):
// Go's own table, which the system's adds to, and the fonts of the web,
// which it leaves to the system. Another extension is sniffed.
func typeByExtension(ext string) string {
	switch strings.ToLower(ext) {
	case ".ai", ".eps", ".ps":
		return "application/postscript"
	case ".apk":
		return "application/vnd.android.package-archive"
	case ".apng":
		return "image/apng"
	case ".avif":
		return "image/avif"
	case ".bin", ".com", ".exe":
		return "application/octet-stream"
	case ".bmp":
		return "image/bmp"
	case ".css":
		return "text/css; charset=utf-8"
	case ".csv":
		return "text/csv; charset=utf-8"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".ehtml", ".htm", ".html", ".shtml":
		return "text/html; charset=utf-8"
	case ".eml":
		return "message/rfc822"
	case ".flac":
		return "audio/flac"
	case ".gif":
		return "image/gif"
	case ".gz":
		return "application/gzip"
	case ".ico":
		return "image/vnd.microsoft.icon"
	case ".ics":
		return "text/calendar; charset=utf-8"
	case ".jfif", ".jpeg", ".jpg", ".pjp", ".pjpeg":
		return "image/jpeg"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json"
	case ".m4a":
		return "audio/mp4"
	case ".mp3":
		return "audio/mpeg"
	case ".mp4":
		return "video/mp4"
	case ".oga", ".ogg", ".opus":
		return "audio/ogg"
	case ".ogv":
		return "video/ogg"
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".ppt":
		return "application/vnd.ms-powerpoint"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".rdf":
		return "application/rdf+xml"
	case ".rtf":
		return "application/rtf"
	case ".svg":
		return "image/svg+xml"
	case ".text", ".txt":
		return "text/plain; charset=utf-8"
	case ".tif", ".tiff":
		return "image/tiff"
	case ".vtt":
		return "text/vtt; charset=utf-8"
	case ".wasm":
		return "application/wasm"
	case ".wav":
		return "audio/wav"
	case ".weba":
		return "audio/webm"
	case ".webm":
		return "video/webm"
	case ".webp":
		return "image/webp"
	case ".xbl", ".xml", ".xsl":
		return "text/xml; charset=utf-8"
	case ".xbm":
		return "image/x-xbitmap"
	case ".xht", ".xhtml":
		return "application/xhtml+xml"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".zip":
		return "application/zip"
	case ".otf":
		return "font/otf"
	case ".ttf":
		return "font/ttf"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	}
	return ""
}

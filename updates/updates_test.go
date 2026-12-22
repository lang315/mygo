//go:build !js

package updates

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/update"
	"github.com/egoist/mygo/internal/updatehook"
	"github.com/egoist/mygo/internal/updatehttp"
)

// TestDefaultSource: where Check reads from. The feed of mygo.config.ts is
// fetched by package updatefeed, which package mygo does not import: until it
// is linked Check says what to import, and a source of SetSource is used
// whether it is or not.
func TestDefaultSource(t *testing.T) {
	saved := updatehook.Feed.Load()
	defer updatehook.Feed.Store(saved)
	defer func(f string) { buildFeed = f }(buildFeed)
	defer SetSource(nil)
	buildFeed = "https://updates.example/update.json"

	updatehook.Feed.Store(nil)
	SetSource(nil)
	if _, err := defaultSource(); err == nil || !strings.Contains(err.Error(), `import _ "github.com/egoist/mygo/updatefeed"`) {
		t.Errorf("without the HTTP feed linked, defaultSource says %v", err)
	}
	own := fixedSource{}
	SetSource(own)
	if src, err := defaultSource(); err != nil || src != Source(own) {
		t.Errorf("a source of SetSource, without the HTTP feed: %v, %v", src, err)
	}

	SetSource(nil)
	var asked string
	feed := func(url string) updatehook.Source { asked = url; return fixedSource{} }
	updatehook.Feed.Store(&feed)
	if src, err := defaultSource(); err != nil || src == nil || asked != buildFeed {
		t.Errorf("with the HTTP feed linked: %v, %v; it was asked for %q", src, err, asked)
	}
	SetSource(own)
	asked = ""
	if src, err := defaultSource(); err != nil || src != Source(own) || asked != "" {
		t.Errorf("a source of SetSource wins over the feed: %v, %v, asked %q", src, err, asked)
	}
}

type fixedSource struct{}

func (fixedSource) Manifest(context.Context, bool) (io.ReadCloser, error) {
	return nil, errors.New("fixed")
}
func (fixedSource) Open(context.Context, string) (io.ReadCloser, error) {
	return nil, errors.New("fixed")
}

// An Update that did not come from Check has no source to download from.
func TestInstallNeedsASource(t *testing.T) {
	if err := (&Update{}).Install(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "did not come from Check") {
		t.Errorf("an Update with no source: %v", err)
	}
}

// updateKeys are the private keys of the public keys updateServer returns.
var updateKeys sync.Map

// updateServer serves a signed update whose app holds main with content,
// and with deltaFrom, a delta of it from that version of installedApp.
// requests counts the requests of each file.
func updateServer(t *testing.T, version, content, deltaFrom string) (srv *httptest.Server, key string, m update.Manifest, requests func(string) int) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(nil)
	updateKeys.Store(base64.StdEncoding.EncodeToString(pub), priv)
	src := t.TempDir()
	app := "app"
	if runtime.GOOS == "darwin" {
		app = "Test.app"
	}
	main := filepath.Join(src, app, "main")
	if err := os.MkdirAll(filepath.Dir(main), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, app, "resource"), []byte("unchanged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, app, "code"), newCode, 0o644); err != nil {
		t.Fatal(err)
	}
	entries := []string{app}
	if runtime.GOOS != "darwin" {
		// Elsewhere the archive holds the files of the app directory.
		src, entries = filepath.Join(src, app), []string{"code", "main", "resource"}
	}
	var archive bytes.Buffer
	if err := update.WriteArchive(&archive, src, entries); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(archive.Bytes())
	m = update.Manifest{Version: version, Notes: "- Faster", Date: "2026-09-27T10:00:00Z", Size: int64(archive.Len()), Signature: update.Sign(priv, sum[:]),
		Signature2: update.SignFile(priv, update.File{App: buildIdentifier, Kind: "archive", Target: updateTarget(), Version: version}, sum[:])}
	var mu sync.Mutex
	counts := map[string]int{}
	mux := http.NewServeMux()
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		counts[r.URL.Path]++
		mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	m.URL = srv.URL + "/app.tar.gz"
	mux.HandleFunc("/app.tar.gz", func(w http.ResponseWriter, r *http.Request) { w.Write(archive.Bytes()) })
	if deltaFrom != "" {
		old, _ := installedApp(t)
		var delta bytes.Buffer
		if err := update.WriteDelta(&delta, deltaFrom, version, old, filepath.Join(src, entries[0]), nil); runtime.GOOS != "darwin" {
			delta.Reset()
			err = update.WriteDelta(&delta, deltaFrom, version, old, src, entries)
		} else if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(delta.Bytes())
		m.Deltas = []update.Delta{{From: deltaFrom, URL: srv.URL + "/app.delta", Size: int64(delta.Len()), Signature: update.Sign(priv, sum[:]),
			Signature2: update.SignFile(priv, update.File{App: buildIdentifier, Kind: "delta", Target: updateTarget(), Version: version, From: deltaFrom}, sum[:])}}
		mux.HandleFunc("/app.delta", func(w http.ResponseWriter, r *http.Request) { w.Write(delta.Bytes()) })
	}
	mux.HandleFunc("/update.json", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(m) })
	return srv, base64.StdEncoding.EncodeToString(pub), m, func(path string) int {
		mu.Lock()
		defer mu.Unlock()
		return counts[path]
	}
}

// installedApp creates what an update replaces, holding main with "v1".
func installedApp(t *testing.T) (target, main string) {
	t.Helper()
	dir := t.TempDir()
	target = dir
	if runtime.GOOS == "darwin" {
		target = filepath.Join(dir, "My App.app")
	}
	main = filepath.Join(target, "main")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "resource"), []byte("unchanged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "code"), oldCode, 0o644); err != nil {
		t.Fatal(err)
	}
	return target, main
}

// oldCode is a file of installedApp, which newCode, of the update, changes
// a little: a delta patches it.
var oldCode, newCode = func() ([]byte, []byte) {
	r := rand.New(rand.NewPCG(1, 2))
	old := make([]byte, 64<<10)
	for i := range old {
		old[i] = byte(r.Uint32())
	}
	new := bytes.Clone(old)
	for range 20 {
		new[r.IntN(len(new))]++
	}
	return old, new
}()

func TestUpdater(t *testing.T) {
	ctx := context.Background()
	srv, key, m, _ := updateServer(t, "1.2.0", "v2", "")

	if _, err := Check(ctx); err != ErrDisabled {
		t.Errorf("Check without updates: %v", err)
	}
	up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", false)
	if err != nil || up == nil || up.Version != "1.2.0" || up.Notes != "- Faster" || up.Date.Year() != 2026 {
		t.Fatalf("checkUpdate = %+v, %v", up, err)
	}
	// An app on a prerelease, whose user turned prereleases off, takes no
	// older version, and the release of its version once there is one.
	for _, current := range []string{"1.2.0", "1.10.0", "1.3.0-beta.1"} {
		if up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, current, false); up != nil || err != nil {
			t.Errorf("checkUpdate from %s = %+v, %v", current, up, err)
		}
	}
	if up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.2.0-rc.1", false); err != nil || up == nil || up.Version != "1.2.0" {
		t.Errorf("checkUpdate from 1.2.0-rc.1 = %+v, %v", up, err)
	}
	// Feeds of updates.url are the same with prereleases on.
	if up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", true); err != nil || up == nil || up.Version != "1.2.0" {
		t.Errorf("checkUpdate with prereleases = %+v, %v", up, err)
	}
	if _, err := checkUpdate(ctx, updatehttp.Feed("http://example.com/update.json"), key, "1.0.0", false); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("plain HTTP: %v", err)
	}

	target, main := installedApp(t)
	quit := runningApp(t)
	var progress [2]int64
	err = installUpdate(ctx, updatehttp.Get, up.manifest, key, up.current, target, func(n, total int64) { progress = [2]int64{n, total} })
	if err != nil {
		t.Fatal(err)
	}
	quit()
	if b, _ := os.ReadFile(main); string(b) != "v2" {
		t.Errorf("after the update main = %q", b)
	}
	if progress != [2]int64{m.Size, m.Size} {
		t.Errorf("progress = %v, want %d", progress, m.Size)
	}
	if leftovers := leftoversBeside(target); runtime.GOOS == "darwin" && len(leftovers) > 0 {
		t.Errorf("left behind: %q", leftovers)
	}

	// A tampered archive, or one signed with another key, is refused and
	// changes nothing.
	target, main = installedApp(t)
	bad := up.manifest
	bad.Signature2 = base64.StdEncoding.EncodeToString(make([]byte, 64))
	if err := installUpdate(ctx, updatehttp.Get, bad, key, up.current, target, nil); err == nil || !strings.Contains(err.Error(), "signed") {
		t.Errorf("bad signature: %v", err)
	}
	// So is an archive signed with the app's key for another version,
	// platform or app, or with the bare signature of its digest alone: a
	// feed that served an older version's archive as this one's, another
	// platform's, or that of another app signed with the same key, is not
	// believed.
	for _, f := range []update.File{
		{App: buildIdentifier, Kind: "archive", Target: updateTarget(), Version: "1.1.0"},
		{App: buildIdentifier, Kind: "archive", Target: "plan9-386", Version: up.Version},
		{App: buildIdentifier, Kind: "delta", Target: updateTarget(), Version: up.Version},
		{App: "com.example.other", Kind: "archive", Target: updateTarget(), Version: up.Version},
	} {
		priv, _ := updateKeys.Load(key)
		resp, err := http.Get(up.manifest.URL)
		if err != nil {
			t.Fatal(err)
		}
		archive, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		sum := sha256.Sum256(archive)
		replayed := up.manifest
		replayed.Signature2 = update.SignFile(priv.(ed25519.PrivateKey), f, sum[:])
		if err := installUpdate(ctx, updatehttp.Get, replayed, key, up.current, target, nil); err == nil || !strings.Contains(err.Error(), "signed") {
			t.Errorf("signed as %+v: %v", f, err)
		}
	}
	bare := up.manifest
	bare.Signature2 = bare.Signature
	if err := installUpdate(ctx, updatehttp.Get, bare, key, up.current, target, nil); err == nil || !strings.Contains(err.Error(), "signed") {
		t.Errorf("the bare signature: %v", err)
	}
	otherKey, _, _ := ed25519.GenerateKey(nil)
	if err := installUpdate(ctx, updatehttp.Get, up.manifest, base64.StdEncoding.EncodeToString(otherKey), up.current, target, nil); err == nil {
		t.Error("an update signed with another key was installed")
	}
	short := up.manifest
	short.Size++
	if err := installUpdate(ctx, updatehttp.Get, short, key, up.current, target, nil); err == nil || !strings.Contains(err.Error(), "bytes") {
		t.Errorf("wrong size: %v", err)
	}
	if b, _ := os.ReadFile(main); string(b) != "v1" {
		t.Errorf("a refused update changed main to %q", b)
	}
}

// TestUpdateRefusesARelabelledOlderArchive: a feed that serves the signed
// archive of 1.0.0 as 9.9.9 installs nothing.
func TestUpdateRefusesARelabelledOlderArchive(t *testing.T) {
	_, key, m, _ := updateServer(t, "1.0.0", "old", "")
	m.Version = "9.9.9"
	target, main := installedApp(t)
	err := installUpdate(context.Background(), updatehttp.Get, m, key, "2.0.0", target, nil)
	if err == nil || !strings.Contains(err.Error(), "9.9.9") {
		t.Errorf("a relabelled archive: %v", err)
	}
	if b, _ := os.ReadFile(main); string(b) != "v1" {
		t.Errorf("a refused update changed main to %q", b)
	}
}

func TestUpdaterDelta(t *testing.T) {
	ctx := context.Background()
	srv, key, m, requests := updateServer(t, "1.2.0", "v2, a bigger version", "1.1.9")
	up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", false)
	if err != nil || len(up.manifest.Deltas) != 1 {
		t.Fatalf("checkUpdate = %+v, %v", up, err)
	}
	install := func(m update.Manifest, current string, corrupt bool) (progress [][2]int64) {
		t.Helper()
		target, main := installedApp(t)
		quit := runningApp(t)
		if corrupt {
			os.WriteFile(filepath.Join(target, "code"), newCode[:1000], 0o644)
		}
		err := installUpdate(ctx, updatehttp.Get, m, key, current, target, func(n, total int64) { progress = append(progress, [2]int64{n, total}) })
		if err != nil {
			t.Fatal(err)
		}
		quit()
		if b, _ := os.ReadFile(main); string(b) != "v2, a bigger version" {
			t.Errorf("after the update main = %q", b)
		}
		if b, _ := os.ReadFile(filepath.Join(target, "resource")); string(b) != "unchanged" {
			t.Errorf("after the update resource = %q", b)
		}
		if b, _ := os.ReadFile(filepath.Join(target, "code")); !bytes.Equal(b, newCode) {
			t.Error("after the update code is not the new one")
		}
		if leftovers := leftoversBeside(target); runtime.GOOS == "darwin" && len(leftovers) > 0 {
			t.Errorf("left behind: %q", leftovers)
		}
		return progress
	}
	delta := m.Deltas[0]

	// The delta of the running version is all it downloads.
	if delta.Size > m.Size/10 {
		t.Errorf("the delta takes %d bytes, the archive %d", delta.Size, m.Size)
	}
	if progress := install(up.manifest, up.current, false); progress[len(progress)-1] != [2]int64{delta.Size, delta.Size} {
		t.Errorf("progress = %v, want the delta's %d bytes", progress, delta.Size)
	}
	if requests("/app.delta") != 1 || requests("/app.tar.gz") != 0 {
		t.Errorf("downloaded the delta %d times and the archive %d", requests("/app.delta"), requests("/app.tar.gz"))
	}

	// An app that the delta was not made from gets the archive, and so do
	// other versions and deltas that are not signed.
	if progress := install(up.manifest, up.current, true); progress[len(progress)-1] != [2]int64{m.Size, m.Size} {
		t.Errorf("progress = %v, want the archive's %d bytes last", progress, m.Size)
	}
	if requests("/app.delta") != 2 || requests("/app.tar.gz") != 1 {
		t.Errorf("downloaded the delta %d times and the archive %d", requests("/app.delta"), requests("/app.tar.gz"))
	}
	install(up.manifest, "1.1.8", false)
	if requests("/app.delta") != 2 || requests("/app.tar.gz") != 2 {
		t.Errorf("downloaded the delta %d times and the archive %d", requests("/app.delta"), requests("/app.tar.gz"))
	}
	unsigned := up.manifest
	unsigned.Deltas = []update.Delta{delta}
	unsigned.Deltas[0].Signature2 = m.Signature2 // the archive's, not signed as a delta
	install(unsigned, up.current, false)
	if requests("/app.delta") != 3 || requests("/app.tar.gz") != 3 {
		t.Errorf("downloaded the delta %d times and the archive %d", requests("/app.delta"), requests("/app.tar.gz"))
	}
}

// leftoversBeside returns the hidden entries beside target that an update
// left, but for the previous version it keeps.
func leftoversBeside(target string) []string {
	all, _ := filepath.Glob(filepath.Join(filepath.Dir(target), ".*"))
	return slices.DeleteFunc(all, func(p string) bool { return p == previousDir(target) })
}

// An update keeps the version it replaced until the new one has started
// well: a start after a first start that did not prove itself puts it
// back and starts it, and one that proved itself deletes it.
func TestUpdaterRollback(t *testing.T) {
	ctx := context.Background()
	srv, key, _, _ := updateServer(t, "1.2.0", "v2", "")
	up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", false)
	if err != nil || up == nil {
		t.Fatalf("checkUpdate = %+v, %v", up, err)
	}
	var started []string
	old := startRestored
	startRestored = func(target string) bool { started = append(started, target); return true }
	t.Cleanup(func() { startRestored = old })
	rolledBack := filepath.Join(t.TempDir(), "mygo-rolled-back")
	oldFile := rolledBackFile
	rolledBackFile = func() (string, error) { return rolledBack, nil }
	t.Cleanup(func() { rolledBackFile = oldFile })
	install := func() (target, main string) {
		t.Helper()
		target, main = installedApp(t)
		quit := runningApp(t)
		if err := installUpdate(ctx, updatehttp.Get, up.manifest, key, up.current, target, nil); err != nil {
			t.Fatal(err)
		}
		quit()
		if b, _ := os.ReadFile(main); string(b) != "v2" {
			t.Fatalf("after the update main = %q", b)
		}
		return target, main
	}

	// A first start that dies: the next start puts 1.1.9 back.
	target, main := install()
	prev := previousDir(target)
	if v, from, started, err := readPreviousMark(prev); v != "1.2.0" || started || err != nil || runtime.GOOS != "darwin" && from != "1.1.9" {
		t.Fatalf("the mark is %q from %q, %v, %v", v, from, started, err)
	}
	if checkUpdatedStart(target, "1.1.9") {
		t.Error("another version judged the update")
	}
	if checkUpdatedStart(target, "1.2.0") {
		t.Fatal("the first start was rolled back")
	}
	if v, from, started, _ := readPreviousMark(prev); !started || v != "1.2.0" || runtime.GOOS != "darwin" && from != "1.1.9" {
		t.Errorf("the mark of the first start is %q from %q, started %v", v, from, started)
	}
	// While the first start runs, another start goes on.
	if checkUpdatedStart(target, "1.2.0") || len(started) != 0 {
		t.Fatal("a start while the first one ran was rolled back")
	}
	firstStart.Lock()
	firstStart.lock.Close() // the first start ends without proving itself
	firstStart.lock = nil
	firstStart.Unlock()
	if !checkUpdatedStart(target, "1.2.0") || len(started) != 1 || started[0] != target {
		t.Fatalf("a start after a first one that died started %q", started)
	}
	// 1.2.0 is offered no more, only a newer version, and the app is told
	// once.
	if !skipsUpdate("1.2.0") || !skipsUpdate("1.1.9") || skipsUpdate("1.2.1") {
		t.Error("Check skips other versions than those up to the one put back")
	}
	if v := RolledBack(); v != "1.2.0" {
		t.Errorf("RolledBack = %q", v)
	}
	if v := RolledBack(); v != "" {
		t.Errorf("RolledBack told again: %q", v)
	}
	if !skipsUpdate("1.2.0") {
		t.Error("telling the app forgot the version")
	}
	if b, _ := os.ReadFile(main); string(b) != "v1" {
		t.Errorf("after the rollback main = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(target, "code")); !bytes.Equal(b, oldCode) {
		t.Error("after the rollback code is not the old one")
	}
	if _, err := os.Stat(prev); err == nil {
		t.Error("the previous version is still kept")
	}
	if left := leftoversBeside(target); len(left) > 0 {
		t.Errorf("left behind: %q", left)
	}
	if runtime.GOOS != "darwin" {
		if b, _ := os.ReadFile(filepath.Join(target, update.FileList)); len(b) > 0 {
			t.Errorf("the list of the files of 1.2.0 stayed: %q", b)
		}
	}

	// A first start that proved itself: the previous version goes.
	target, main = install()
	prev = previousDir(target)
	if checkUpdatedStart(target, "1.2.0") {
		t.Fatal("the first start was rolled back")
	}
	ConfirmStart() // as its first window shows
	if _, err := os.Stat(prev); err == nil {
		t.Error("the previous version is kept after the update proved itself")
	}
	ConfirmStart() // and as it quits: nothing left to do
	confirmUpdate(target, "1.2.0")
	if _, err := os.Stat(prev); err == nil {
		t.Error("the previous version is kept after the update proved itself")
	}
	deletingPrevious.Wait()
	if aside, _ := filepath.Glob(prev + ".old-*"); len(aside) > 0 {
		t.Errorf("the previous version moved aside stayed: %q", aside)
	}
	// What an app that quit before it finished deleting left goes at the
	// next start.
	aside := prev + ".old-1"
	if err := os.MkdirAll(filepath.Join(aside, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	removeConfirmedLeftovers(target)
	if _, err := os.Stat(aside); err == nil {
		t.Error("removeConfirmedLeftovers left a previous version moved aside")
	}
	if checkUpdatedStart(target, "1.2.0") || len(started) != 1 {
		t.Error("a start after one that proved itself was rolled back")
	}
	if b, _ := os.ReadFile(main); string(b) != "v2" {
		t.Errorf("main = %q", b)
	}
}

// runningApp stands in for the app that installUpdate updates on macOS,
// where the update waits for the app to exit: quit ends it and returns once
// the update is in place.
func runningApp(t *testing.T) (quit func()) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		return func() {}
	}
	app := exec.Command("/bin/sleep", "60")
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	old := appPid
	appPid = app.Process.Pid
	t.Cleanup(func() { appPid = old })
	return func() {
		t.Helper()
		app.Process.Kill()
		app.Wait()
		p := pendingUpdate.Swap(nil)
		if p == nil {
			t.Fatal("no update staged")
		}
		if err := p.helper.Wait(); err != nil {
			t.Fatal(err)
		}
	}
}

// On macOS the bundle of the running app stays in place until the app has
// exited: moving it away took the app's Dock tile with it, and the
// relaunched version got a second tile.
func TestUpdaterWaitsForTheAppToExit(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS waits for the app to exit")
	}
	ctx := context.Background()
	srv, key, _, _ := updateServer(t, "1.2.0", "v2", "")
	up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", false)
	if err != nil {
		t.Fatal(err)
	}
	target, main := installedApp(t)
	quit := runningApp(t)
	if err := installUpdate(ctx, updatehttp.Get, up.manifest, key, up.current, target, nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if b, _ := os.ReadFile(main); string(b) != "v1" {
		t.Errorf("while the app runs main = %q", b)
	}
	quit()
	if b, _ := os.ReadFile(main); string(b) != "v2" {
		t.Errorf("after the app exited main = %q", b)
	}
	if leftovers := leftoversBeside(target); len(leftovers) > 0 {
		t.Errorf("left behind: %q", leftovers)
	}
}

func TestUpdaterWaitsForOpenFiles(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows keeps open files from being renamed")
	}
	ctx := context.Background()
	srv, key, _, _ := updateServer(t, "1.2.0", "v2", "")
	up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", false)
	if err != nil {
		t.Fatal(err)
	}
	target, main := installedApp(t)
	// Open main as antivirus software does to scan it: Go opens files
	// without sharing their deletion, which renaming needs.
	f, err := os.Open(main)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	time.AfterFunc(500*time.Millisecond, func() { f.Close() })
	if err := installUpdate(ctx, updatehttp.Get, up.manifest, key, up.current, target, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(main); string(b) != "v2" {
		t.Errorf("after the update main = %q", b)
	}
}

func TestUpdaterPrereleases(t *testing.T) {
	t.Cleanup(func() { SetPrereleases(false) })
	if Prereleases() {
		t.Error("prereleases are on at launch")
	}
	// Check may run on another goroutine.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			Prereleases()
		}
	}()
	SetPrereleases(true)
	<-done
	if !Prereleases() {
		t.Error("SetPrereleases(true) did not turn them on")
	}
	SetPrereleases(false)
	if Prereleases() {
		t.Error("SetPrereleases(false) did not turn them off")
	}
}

// testSource serves the update of updateServer as an update service of the
// app's own could: its manifest names the files by ids that only Open
// knows, and Open reads them from srv with a client of its own.
type testSource struct {
	srv *httptest.Server
	m   update.Manifest
	// pre holds the prereleases argument of each call of Manifest, and
	// opened the URL of each call of Open.
	pre    []bool
	opened []string
}

func (s *testSource) Manifest(ctx context.Context, pre bool) (io.ReadCloser, error) {
	s.pre = append(s.pre, pre)
	b, err := json.Marshal(s.m)
	return io.NopCloser(bytes.NewReader(b)), err
}

func (s *testSource) Open(ctx context.Context, url string) (io.ReadCloser, error) {
	s.opened = append(s.opened, url)
	name, ok := strings.CutPrefix(url, "service:")
	if !ok {
		return nil, fmt.Errorf("%s is not a file of the service", url)
	}
	resp, err := s.srv.Client().Get(s.srv.URL + "/" + name)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func TestUpdaterSource(t *testing.T) {
	ctx := context.Background()
	srv, key, m, requests := updateServer(t, "1.2.0", "v2", "")
	// updatehttp.Get refuses this URL: only the source can download it.
	m.URL = "service:app.tar.gz"
	src := &testSource{srv: srv, m: m}
	up, err := checkUpdate(ctx, src, key, "1.1.9", true)
	if err != nil || up == nil || up.Version != "1.2.0" || up.Notes != "- Faster" {
		t.Fatalf("checkUpdate = %+v, %v", up, err)
	}
	if len(src.pre) != 1 || !src.pre[0] || requests("/update.json") != 0 {
		t.Errorf("Manifest got prereleases %v, and the feed was read %d times", src.pre, requests("/update.json"))
	}

	target, main := installedApp(t)
	quit := runningApp(t)
	if err := installUpdate(ctx, up.source.Open, up.manifest, key, up.current, target, nil); err != nil {
		t.Fatal(err)
	}
	quit()
	if b, _ := os.ReadFile(main); string(b) != "v2" {
		t.Errorf("after the update main = %q", b)
	}
	if len(src.opened) != 1 || src.opened[0] != "service:app.tar.gz" || requests("/app.tar.gz") != 1 {
		t.Errorf("opened %q, and the archive was downloaded %d times", src.opened, requests("/app.tar.gz"))
	}

	// A source's updates are checked as the feed's: Check refuses one that
	// is not signed, and Install one that is signed badly, which changes
	// nothing.
	src.m.Signature2 = ""
	if up, err := checkUpdate(ctx, src, key, "1.1.9", false); err == nil {
		t.Errorf("an unsigned update was offered: %+v", up)
	}
	src.m.Signature2 = base64.StdEncoding.EncodeToString(make([]byte, 64))
	up, err = checkUpdate(ctx, src, key, "1.1.9", false)
	if err != nil || up == nil {
		t.Fatalf("checkUpdate = %+v, %v", up, err)
	}
	target, main = installedApp(t)
	if err := installUpdate(ctx, up.source.Open, up.manifest, key, up.current, target, nil); err == nil || !strings.Contains(err.Error(), "signed") {
		t.Errorf("bad signature: %v", err)
	}
	if b, _ := os.ReadFile(main); string(b) != "v1" {
		t.Errorf("a refused update changed main to %q", b)
	}

	// SetSource sets the source that Check reads, and nil the feed again.
	t.Cleanup(func() { SetSource(nil) })
	SetSource(src)
	if s := updateSource.Load(); s == nil || *s != Source(src) {
		t.Error("SetSource did not set the source")
	}
	SetSource(nil)
	if updateSource.Load() != nil {
		t.Error("SetSource(nil) did not restore the feed")
	}
}

// cancelBeforeCommit observes the fully extracted native payload, so cancellation
// happens after verification/extraction and before the replacement boundary.
type cancelBeforeCommit struct {
	context.Context
	parent   string
	observed bool
}

func (c *cancelBeforeCommit) Err() error {
	matches, _ := filepath.Glob(filepath.Join(c.parent, ".*.update-*", "app", "*"))
	for _, path := range matches {
		if filepath.Base(path) == "main" || strings.HasSuffix(path, ".app") {
			c.observed = true
			return context.Canceled
		}
	}
	return nil
}

func TestUpdaterCanceledBeforeCommit(t *testing.T) {
	for _, delta := range []bool{false, true} {
		t.Run(fmt.Sprint("delta=", delta), func(t *testing.T) {
			from := ""
			if delta {
				from = "1.1.9"
			}
			_, key, manifest, _ := updateServer(t, "1.2.0", "new version", from)
			target, main := installedApp(t)
			ctx := &cancelBeforeCommit{Context: context.Background(), parent: filepath.Dir(target)}
			err := installUpdate(ctx, updatehttp.Get, manifest, key, "1.1.9", target, nil)
			if !ctx.observed || !errors.Is(err, context.Canceled) {
				t.Fatalf("commit cancellation: observed=%v, err=%v", ctx.observed, err)
			}
			content, err := os.ReadFile(main)
			if err != nil || string(content) != "v1" {
				t.Fatalf("canceled update replaced installation: %q, %v", content, err)
			}
		})
	}
}

// Package mygo is not the updater: an app that does not update itself links
// neither package updates nor the signatures and archives under it, on any system.
func TestPackageMygoDoesNotLinkTheUpdater(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command: ", err)
	}
	for _, target := range [][2]string{{"darwin", "arm64"}, {"linux", "amd64"}, {"windows", "amd64"}, {"js", "wasm"}} {
		cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "github.com/egoist/mygo", "github.com/egoist/mygo/ui")
		cmd.Env = append(os.Environ(), "GOOS="+target[0], "GOARCH="+target[1], "CGO_ENABLED=0")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("go list for %s/%s: %v\n%s", target[0], target[1], err, out)
			continue
		}
		for pkg := range strings.FieldsSeq(string(out)) {
			switch pkg {
			case "github.com/egoist/mygo/updates", "github.com/egoist/mygo/internal/update", "crypto/ed25519":
				t.Errorf("%s/%s: package mygo links %s", target[0], target[1], pkg)
			}
		}
	}
}

// Package updates gives package mygo the relaunch of an update it staged.
func TestUpdatesGivesTheRelaunchOfAStagedUpdate(t *testing.T) {
	if updatehook.RelaunchStaged.Load() == nil {
		t.Error("package updates did not register how a staged update is relaunched")
	}
}

// fakeUninstall is the entry of the installed app in Settings > Apps.
type fakeUninstall struct {
	location string
	versions []string
	err      error
}

func (f *fakeUninstall) Location(string) (string, bool) { return f.location, f.location != "" }
func (f *fakeUninstall) SetVersion(_, v string) error {
	if f.err != nil {
		return f.err
	}
	f.versions = append(f.versions, v)
	return nil
}

// An update that was installed says so in the entry of the app in Settings >
// Apps; one that rolled back, or whose entry cannot be written, changes the
// update's result in no way.
func TestInstalledUpdateRecordsItsVersion(t *testing.T) {
	ctx := context.Background()
	srv, key, _, _ := updateServer(t, "1.2.0", "v2", "")
	up, err := checkUpdate(ctx, updatehttp.Feed(srv.URL+"/update.json"), key, "1.1.9", false)
	if err != nil || up == nil {
		t.Fatalf("checkUpdate = %+v, %v", up, err)
	}
	// Installed: the version is written, for the entry of this folder only.
	target, _ := installedApp(t)
	reg := &fakeUninstall{location: target}
	if err := installAndRecord(ctx, updatehttp.Get, up.manifest, key, up.current, target, nil, reg, "com.example.app"); err != nil || len(reg.versions) != 1 || reg.versions[0] != "1.2.0" {
		t.Errorf("installed: %v, versions %v", err, reg.versions)
	}
	// The entry of a copy installed elsewhere is left alone.
	reg = &fakeUninstall{location: filepath.Join(t.TempDir(), "elsewhere")}
	target, _ = installedApp(t)
	if err := installAndRecord(ctx, updatehttp.Get, up.manifest, key, up.current, target, nil, reg, "com.example.app"); err != nil || len(reg.versions) != 0 {
		t.Errorf("another copy: %v, versions %v", err, reg.versions)
	}
	// An entry that cannot be written does not fail the update.
	target, _ = installedApp(t)
	reg = &fakeUninstall{location: target, err: errors.New("access denied")}
	if err := installAndRecord(ctx, updatehttp.Get, up.manifest, key, up.current, target, nil, reg, "com.example.app"); err != nil {
		t.Errorf("a failed write of the version failed the update: %v", err)
	}
	// An update refused writes nothing.
	target, main := installedApp(t)
	reg = &fakeUninstall{location: target}
	bad := up.manifest
	bad.Signature2 = base64.StdEncoding.EncodeToString(make([]byte, 64))
	if err := installAndRecord(ctx, updatehttp.Get, bad, key, up.current, target, nil, reg, "com.example.app"); err == nil || len(reg.versions) != 0 {
		t.Errorf("refused: %v, versions %v", err, reg.versions)
	}
	if b, _ := os.ReadFile(main); string(b) != "v1" {
		t.Errorf("a refused update changed main to %q", b)
	}
}

// TestWorkPattern checks that an app at the root of a drive or share, as
// D:\, unpacks its update next to it (#1529).
func TestWorkPattern(t *testing.T) {
	roots := []string{string(filepath.Separator), "."}
	if runtime.GOOS == "windows" {
		roots = append(roots, `D:\`, `\\server\share\`)
	}
	for _, target := range roots {
		pattern := workPattern(target)
		if strings.ContainsFunc(pattern, func(r rune) bool { return r < 0x80 && os.IsPathSeparator(uint8(r)) }) {
			t.Errorf("workPattern(%q) = %q, which holds a separator", target, pattern)
		}
	}
	if got, want := workPattern(filepath.Join(t.TempDir(), "MyApp")), ".MyApp.update-"; got != want {
		t.Errorf("workPattern of an app in a folder = %q, want %q", got, want)
	}
	// The pattern makes a directory next to a root.
	dir, err := os.MkdirTemp(t.TempDir(), workPattern(string(filepath.Separator)))
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(dir)
}

// TestRelaunchArguments: Relaunch's arguments reach the new instance
// through Launch Services, and after a staged update on macOS (the root
// package's TestRelaunchArgumentsReplaceTheApps has the rest).
func TestRelaunchArguments(t *testing.T) {
	args := []string{"--reason", "it's an update", "a b", `$HOME "quoted" \ back`, "line\nbreak", ""}
	if got := openArgs("/A.app", nil); !slices.Equal(got, []string{"/A.app"}) {
		t.Errorf("open without arguments: %q", got)
	}
	if got := openArgs("/A.app", args); !slices.Equal(got, append([]string{"/A.app", "--args"}, args...)) {
		t.Errorf("open with arguments: %q", got)
	}

	if runtime.GOOS == "windows" {
		return
	}
	// The script that installs a staged update opens the app with the
	// arguments of open that the relaunch file sets, as Relaunch wrote
	// them once the update was staged. It prints them here.
	dir := t.TempDir()
	target, bundle, work := filepath.Join(dir, "A.app"), filepath.Join(dir, "new", "A.app"), filepath.Join(dir, "work")
	for _, d := range []string{target, bundle, work} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(work, "relaunch"), []byte(setArgs(openArgs(target, args))), 0o644); err != nil {
		t.Fatal(err)
	}
	exited := exec.Command("/bin/sh", "-c", "exit 0")
	if err := exited.Run(); err != nil {
		t.Fatal(err)
	}
	script := strings.Replace(installAfterExit, "exec /usr/bin/open", `printf '%s\0'`, 1)
	out, err := exec.Command("/bin/sh", "-c", script, "mygo-update", strconv.Itoa(exited.Process.Pid), target, bundle, work).Output()
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(string(out), "\x00")
	if want := openArgs(target, args); !slices.Equal(got[:len(got)-1], want) {
		t.Errorf("the update opened the app with %q, want %q", got, want)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Error("the update left its work")
	}
}

// A feed still serving a release of an earlier MyGo, signed without
// signature2, has nothing newer for the app: checking finds it up to
// date. Its newer releases need signature2.
func TestCheckUpdateLegacyManifest(t *testing.T) {
	src := &testSource{m: update.Manifest{Version: "0.2.9", URL: "https://example.com/a.tar.gz", Signature: "legacy"}}
	for _, current := range []string{"0.2.9", "0.2.10-beta.1", "0.2.10"} {
		if up, err := checkUpdate(t.Context(), src, "", current, false); up != nil || err != nil {
			t.Errorf("running %s: checkUpdate = %+v, %v; want up to date", current, up, err)
		}
	}
	if up, err := checkUpdate(t.Context(), src, "", "0.2.8", false); up != nil || err == nil || !strings.Contains(err.Error(), "signature2") {
		t.Errorf("running 0.2.8: checkUpdate = %+v, %v; want an error naming signature2", up, err)
	}
}

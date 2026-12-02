//go:build !js

// Package updatefeed is the HTTP source of the updates that mygo.config.ts
// configures: the manifest and the files of an update, fetched over HTTPS
// through the system's proxy.
//
// Package mygo reads no feed itself, so that the apps that do not update
// themselves over HTTP do not link net/http, which costs an app 2.2 MB.
// Importing this package gives package updates its feed:
//
//	import _ "github.com/egoist/mygo/updatefeed"
//
// `mygo build` adds that import to the apps with updates in
// mygo.config.ts, and the update window of plugins/updater has it, so most
// apps never write it. An app built another way, with the -ldflags that
// name the feed, and an app that wraps the feed in its own source
// (updates.SetSource) need it themselves; updates.Check says so when it is
// missing.
package updatefeed

import (
	"net/http"

	"github.com/egoist/mygo/internal/updatehook"
	"github.com/egoist/mygo/internal/updatehttp"
	"github.com/egoist/mygo/updates"
)

func init() {
	feed := func(feed string) updatehook.Source { return updatehttp.Feed(feed) }
	updatehook.Feed.Store(&feed)
}

// Source returns the source of the feed at url, the manifest of a platform
// or a feed that names it (GitHub's included), as mygo.config.ts configures
// it. updates.SetSource takes it, for an app that adds to what the feed
// does, such as a header or a channel:
//
//	updates.SetSource(channelSource{feed: updatefeed.Source(url)})
func Source(url string) updates.Source { return updatehttp.Feed(url) }

// SetHTTPClient makes the feed of mygo.config.ts, and the files it names,
// be fetched through client instead of the updater's own, as for a corporate
// proxy, the app's own CA roots, or a RoundTripper of the app's policy; nil
// restores the default client. It may be called from any goroutine, and
// applies to the requests that start after it, including the download of an
// Update that updates.Check already returned. It does not apply to a source
// of updates.SetSource, which makes its own requests (Source's does).
//
// The updater keeps its rules over the client: it still requires HTTPS
// (but from the loopback interface) and refuses a redirect to anything
// else, before and after the client's own CheckRedirect, which it calls
// too. It keeps its own deadlines, for the headers of a response and for a
// body that stops arriving, and ignores Client.Timeout, which would end the
// download of a large archive. It takes a copy of client: changing client
// later changes nothing. The Transport and Jar must be safe for concurrent
// use.
//
// The default client goes through the system's proxy (package netproxy);
// a client of the app's replaces that, so a transport built from
// netproxy.Transport().Clone() keeps it. Requests carry the User-Agent
// mygo-updater: a transport that rewrites it with bytes outside ASCII gets
// 400 from GitHub's store of release assets.
func SetHTTPClient(client *http.Client) { updatehttp.SetHTTPClient(client) }

//go:build !js

package updater

import (
	"net/http"

	"github.com/egoist/mygo/updatefeed"
)

// SetHTTPClient makes the updater fetch the feed of mygo.config.ts and the
// files it names through client instead of its own, as
// updatefeed.SetHTTPClient, which it calls: see there for the rules the
// updater keeps over the client.
func SetHTTPClient(client *http.Client) { updatefeed.SetHTTPClient(client) }

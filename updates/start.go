//go:build mygo_updates && !js

package updates

import "github.com/egoist/mygo/internal/updatehook"

import "github.com/egoist/mygo/internal/updatehttp"

// mygo build builds an app with updates with the tag mygo_updates, which
// has its start judge the first start of an update (judgeUpdatedStart):
// other apps do not carry it.
func init() {
	f := judgeUpdatedStart
	updatehook.UpdatedStart.Store(&f)
}

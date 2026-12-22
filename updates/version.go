package updates

import "github.com/egoist/mygo/internal/update/version"

// CompareVersions orders release versions as Check does:
// numbers numerically, a pre-release before its release, ignoring an optional
// leading "v" and "+..." build metadata. It returns -1, 0, or 1 when a is
// older than, the same as, or newer than b.
func CompareVersions(a, b string) int { return version.Compare(a, b) }

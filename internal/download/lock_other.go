//go:build !((darwin && !ios) || dragonfly || freebsd || (linux && !android) || netbsd || openbsd || windows)

package download

import "os"

// Lock takes no lock where MyGo has no lock to take: processes there each
// download a file, and Cached keeps the one renamed into place first.
func Lock(path string, wait func()) (unlock func(), err error) { return func() {}, nil }

// TryLock opens the file path, which it creates, and takes no lock, as
// Lock: it never finds the lock held.
func TryLock(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
}

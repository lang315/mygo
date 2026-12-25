//go:build linux

// Package appimage tells the AppImage an app runs from, which package
// mygo relaunches and package updates replaces.
package appimage

import (
	"os"
	"path/filepath"
	"strings"
)

// Path returns the AppImage the app of executable exe runs from, which its
// runtime sets APPIMAGE to, or "". The runtime sets it for every process
// the app starts too, so it counts only when exe is in APPDIR, where the
// runtime mounted the AppImage: an app installed otherwise and started by
// an AppImage, as a terminal, must not take that AppImage for its own.
func Path(exe string) string {
	p, dir := os.Getenv("APPIMAGE"), os.Getenv("APPDIR")
	if !filepath.IsAbs(p) || !filepath.IsAbs(dir) {
		return ""
	}
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	rel, err := filepath.Rel(dir, exe)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return p
}

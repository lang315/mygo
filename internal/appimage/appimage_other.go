//go:build !linux

package appimage

// Path returns "": AppImages are Linux's.
func Path(exe string) string { return "" }

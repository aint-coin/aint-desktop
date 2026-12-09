//go:build darwin

package webview

import "unsafe"

// setIcon does nothing on macOS. NSWindows carry no icon of their own, and the
// Dock icon comes from the application bundle (built by build-dmg.sh), not from
// the window.
func setIcon(window unsafe.Pointer, data []byte) {}

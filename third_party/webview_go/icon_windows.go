//go:build windows

package webview

/*
#include <windows.h>

// set_window_icon makes one image of an ICO resource the icon of the window for
// the given WM_SETICON slot: ICON_SMALL is the title bar icon, ICON_BIG the
// taskbar button and Alt+Tab entry. Windows keeps using the icon until the
// window is destroyed, so it is deliberately not destroyed here.
static void set_window_icon(void *window, const void *data, DWORD len, int size,
                            int slot) {
  HICON icon = CreateIconFromResourceEx((PBYTE)data, len, TRUE, 0x00030000,
                                        size, size, LR_DEFAULTCOLOR);
  if (icon == NULL) {
    return;
  }
  SendMessageW((HWND)window, WM_SETICON, (WPARAM)slot, (LPARAM)icon);
}
*/
import "C"

import "unsafe"

// WM_SETICON slots, mirroring ICON_SMALL and ICON_BIG from windows.h.
const (
	// iconSmall is the icon Windows draws in the window title bar.
	iconSmall = 0
	// iconBig is the taskbar button and Alt+Tab icon.
	iconBig = 1
)

// windowIconTargets are the two icons Windows keeps for a window, with the edge
// length the shell expects for each at the standard DPI.
var windowIconTargets = []struct {
	slot int
	size int
}{
	{slot: iconSmall, size: 16},
	{slot: iconBig, size: 32},
}

// setIcons applies the images of an ICO resource as the window icon. The Win32
// backend expects a single ICO resource, which already holds every size Windows
// asks for; further entries would simply replace it.
func setIcons(window unsafe.Pointer, images [][]byte) {
	if window == nil {
		return
	}

	for _, data := range images {
		if len(data) == 0 {
			continue
		}

		icoImages, err := parseICO(data)
		if err != nil {
			continue
		}

		for _, target := range windowIconTargets {
			image, ok := iconImageFor(icoImages, target.size)
			if !ok {
				continue
			}
			C.set_window_icon(window, unsafe.Pointer(&image.data[0]),
				C.DWORD(len(image.data)), C.int(image.size), C.int(target.slot))
		}
	}
}

//go:build linux || openbsd || freebsd || netbsd

package webview

/*
#cgo pkg-config: gtk+-3.0

#include <gtk/gtk.h>

// set_window_icon decodes the PNG image in data and makes it the icon of the
// GTK window. GTK exports it as the _NET_WM_ICON window property, which window
// managers and taskbars use for the window list entry, the Alt+Tab switcher and
// (where the platform draws one) the window title bar.
static void set_window_icon(void *window, const void *data, size_t len) {
  GdkPixbufLoader *loader = gdk_pixbuf_loader_new();
  if (loader == NULL) {
    return;
  }

  GError *err = NULL;
  gboolean ok = gdk_pixbuf_loader_write(loader, (const guchar *)data, len, &err);
  if (ok) {
    ok = gdk_pixbuf_loader_close(loader, &err);
  }
  if (err != NULL) {
    g_error_free(err);
  }
  if (ok) {
    // The loader owns the pixbuf; gtk_window_set_icon() takes its own
    // reference, so it stays valid after the loader is freed.
    GdkPixbuf *pixbuf = gdk_pixbuf_loader_get_pixbuf(loader);
    if (pixbuf != NULL) {
      gtk_window_set_icon(GTK_WINDOW(window), pixbuf);
    }
  }

  g_object_unref(loader);
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// setIcon applies a PNG image as the window icon.
func setIcon(window unsafe.Pointer, data []byte) {
	if window == nil || len(data) == 0 {
		return
	}

	C.set_window_icon(window, unsafe.Pointer(&data[0]), C.size_t(len(data)))
	runtime.KeepAlive(data)
}

//go:build linux || openbsd || freebsd || netbsd

package webview

/*
#cgo pkg-config: gtk+-3.0

#include <gtk/gtk.h>

// load_pixbuf decodes the PNG image in data, returning NULL if it is not a
// valid image. The caller owns the reference.
static GdkPixbuf *load_pixbuf(const void *data, size_t len) {
  GdkPixbufLoader *loader = gdk_pixbuf_loader_new();
  if (loader == NULL) {
    return NULL;
  }

  GError *err = NULL;
  gboolean ok = gdk_pixbuf_loader_write(loader, (const guchar *)data, len, &err);
  if (ok) {
    ok = gdk_pixbuf_loader_close(loader, &err);
  }
  if (err != NULL) {
    g_error_free(err);
  }

  GdkPixbuf *pixbuf = NULL;
  if (ok) {
    pixbuf = gdk_pixbuf_loader_get_pixbuf(loader);
    if (pixbuf != NULL) {
      // The loader owns the pixbuf; keep it alive past the unref below.
      g_object_ref(pixbuf);
    }
  }

  g_object_unref(loader);
  return pixbuf;
}

// add_icon appends pixbuf to list, releasing the pixbuf at the end of
// apply_icon_list.
static GList *add_icon(GList *list, GdkPixbuf *pixbuf) {
  if (pixbuf == NULL) {
    return list;
  }
  return g_list_append(list, pixbuf);
}

// apply_icon_list makes list the icon of the GTK window. GTK exports the icons
// as the _NET_WM_ICON window property, which window managers and taskbars use
// for the window list entry, the Alt+Tab switcher and (where the platform draws
// one) the window title bar; with several sizes they pick the one they draw
// instead of scaling a single image.
static void apply_icon_list(void *window, GList *list) {
  if (list == NULL) {
    return;
  }
  gtk_window_set_icon_list(GTK_WINDOW(window), list);
  g_list_free_full(list, g_object_unref);
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// setIcons applies PNG images of several sizes as the window icon.
func setIcons(window unsafe.Pointer, images [][]byte) {
	if window == nil {
		return
	}

	var list *C.GList
	for _, image := range images {
		if len(image) == 0 {
			continue
		}
		pixbuf := C.load_pixbuf(unsafe.Pointer(&image[0]), C.size_t(len(image)))
		list = C.add_icon(list, pixbuf)
		runtime.KeepAlive(image)
	}

	C.apply_icon_list(window, list)
}

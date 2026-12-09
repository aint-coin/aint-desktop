package aint

import (
	"log"
	"runtime"
	"sync/atomic"

	webview "github.com/webview/webview_go"
)

// windowWidth and windowHeight are the initial size of the native web view
// window in logical pixels.
const (
	windowWidth  = 1024
	windowHeight = 720
)

// windowRequests asks the window manager to open a window. The buffer holds a
// single pending open request; windowOpen guarantees there is never more than
// one at a time.
var windowRequests = make(chan struct{}, 1)

// windowOpen reports whether a web view window is currently open. Only one
// window is shown at a time, so further open requests are ignored.
var windowOpen atomic.Bool

// runWindowManager owns the native web view for the lifetime of the app.
//
// Every GTK/WebKit call is made from this single OS thread: GTK requires that
// all calls come from the thread that initialised it, and a goroutine may
// otherwise migrate between OS threads between cgo calls, which aborts the
// process at random. Each request opens a window that runs until the user
// closes it; the next request reuses the same thread.
func runWindowManager(icon Icon) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for range windowRequests {
		showWindow(icon)
		windowOpen.Store(false)
	}
}

// showWindow creates the web view window and blocks until it is closed. It must
// only be called from runWindowManager's goroutine.
func showWindow(icon Icon) {
	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle(appName)
	setWindowIcon(w, icon)
	w.SetSize(windowWidth, windowHeight, webview.HintNone)
	w.Navigate(serverURL)
	w.Run()
}

// setWindowIcon hands the application icon to the native window, so window
// managers and taskbars show it in the window list (the taskbar button on
// Windows, the window list on Linux) and, where the platform draws one, in the
// window title bar. The icon is provided at several sizes so that panels draw
// the exact size they need instead of scaling one image. macOS keeps its Dock
// icon in the application bundle, so windowIcons returns nothing there and the
// window is left alone.
func setWindowIcon(w webview.WebView, icon Icon) {
	images, err := icon.windowIcons()
	if err != nil {
		log.Printf("window icon: %v", err)
		return
	}

	w.SetIcon(images...)
}

// launchWindow opens the Aint Desktop interface. With useWebView it asks the
// window manager goroutine for a native web view window; otherwise the same URL
// is opened in the system's default browser, which is useful on machines
// without a WebKitGTK (Linux) or WebView2 (Windows) runtime.
//
// It does not block: closing the window leaves the application running in the
// system tray, and further calls reopen it.
func launchWindow(useWebView bool) {
	if !useWebView {
		if err := openBrowser(serverURL); err != nil {
			log.Printf("open browser: %v", err)
		}
		return
	}

	if !windowOpen.CompareAndSwap(false, true) {
		return
	}
	windowRequests <- struct{}{}
}

package aint

import (
	"log"

	webview "github.com/webview/webview_go"
)

// windowWidth and windowHeight are the initial size of the native web view
// window in logical pixels.
const (
	windowWidth  = 1024
	windowHeight = 720
)

// launchWindow opens the AINT Desktop interface in a native web view window.
// It blocks until the window is closed, so callers should run it in its own
// goroutine; closing the window leaves the application running in the system
// tray.
//
// When useWebView is false (the --browser flag) the same URL is opened in the
// system's default browser instead, which is useful on machines without a
// WebKitGTK (Linux) or WebView2 (Windows) runtime.
//
// On Linux, WebKitGTK's JavaScriptCore replaces the handler for SIGUSR1 (the
// "Overriding existing handler for signal 10" message on startup); the Go
// runtime uses SIGURG for preemption, so the two do not conflict.
func launchWindow(useWebView bool) {
	if !useWebView {
		if err := openBrowser(serverURL); err != nil {
			log.Printf("open browser: %v", err)
		}
		return
	}

	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle(appName)
	w.SetSize(windowWidth, windowHeight, webview.HintNone)
	w.Navigate(serverURL)
	w.Run()
}

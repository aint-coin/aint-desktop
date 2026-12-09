package aint

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	macaron "gopkg.in/macaron.v1"
)

// serverAddr is the address the local Aint Desktop backend listens on. The web
// view (or the system browser, with --browser) loads serverURL.
const (
	serverAddr = "127.0.0.1:4321"
	serverURL  = "http://" + serverAddr
)

var m *macaron.Macaron

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	m = initMacaron()
}

// routes registers all HTTP routes on the given macaron instance. logo is the
// image the page displays.
func routes(m *macaron.Macaron, logo []byte) {
	m.Get("/", indexView)
	m.Get(logoPath, logoView(logo))
	m.Get("/static/bootstrap.min.css", bootstrapCSSView)
	m.Get("/static/bootstrap.bundle.min.js", bootstrapJSView)
	m.Get("/static/app.js", appJSView)
	m.Get("/node/status", nodeStatusView)
	m.Post("/node/download", nodeDownloadView)
	m.Get("/nodes", nodesStatusView)
	m.Post("/nodes/start", nodesStartView)
	m.Post("/nodes/stop", nodesStopView)
}

// Start runs the Aint Desktop backend, shows the system tray icon and opens the
// window. It blocks until the tray is quit, then shuts the server down and
// returns.
func Start(icon Icon, logo []byte, useWebView bool) {
	routes(m, logo)

	server := &http.Server{
		Addr:    serverAddr,
		Handler: m,
	}

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		log.Printf("[Start] server listen error: %v", err)
	} else {
		go func() {
			log.Printf("listening on %s", server.Addr)
			if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
				log.Printf("[Start] server error: %v", err)
			}
		}()

		// The window manager owns the native web view for the lifetime of the
		// app, so windows can be closed and reopened from the tray.
		if useWebView {
			go runWindowManager(icon)
		}

		// Open the window on startup. Closing it leaves the app running in the
		// system tray.
		launchWindow(useWebView)
	}

	runTray(icon, useWebView, func() {
		// Stop the nodes before the application goes away, so that quitting
		// does not leave three JVMs running in the background.
		nodes.StopAll()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("[Start] server shutdown error: %v", err)
		}
	})
}

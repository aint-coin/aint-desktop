package aint

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	macaron "gopkg.in/macaron.v1"
)

// serverAddr is the address the local AINT Desktop backend listens on. The web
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

// routes registers all HTTP routes on the given macaron instance.
func routes(m *macaron.Macaron) {
	m.Get("/", helloView)
}

// Start runs the AINT Desktop backend and shows the system tray icon. It blocks
// until the tray is quit, then shuts the server down and returns.
func Start(trayIcon TrayIcon, useWebView bool) {
	routes(m)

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

		// The web view blocks until its window is closed and is run next to the
		// tray icon (which owns the main goroutine), so closing the window
		// leaves the application running in the system tray.
		go launchWindow(useWebView)
	}

	runTray(trayIcon, useWebView, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("[Start] server shutdown error: %v", err)
		}
	})
}

package aint

import (
	_ "embed"
	"net/http"

	macaron "gopkg.in/macaron.v1"
)

//go:embed hello.html
var helloHTML []byte

// logoPath is the URL the page loads the application logo from.
const logoPath = "/logo.png"

// initMacaron builds the macaron instance used by the local backend. Classic
// bundles the logger, recovery, static file and template middlewares, so new
// routes can be added without extra setup.
func initMacaron() *macaron.Macaron {
	m := macaron.Classic()

	return m
}

// helloView serves the page the web view (or the browser, with --browser) loads
// on startup.
func helloView(ctx *macaron.Context) {
	ctx.Resp.Header().Set("Content-Type", "text/html; charset=utf-8")
	ctx.Resp.WriteHeader(http.StatusOK)
	ctx.Resp.Write(helloHTML)
}

// logoView serves the application logo the page displays. The image is embedded
// in the binary, so the page needs no network access.
func logoView(logo []byte) macaron.Handler {
	return func(ctx *macaron.Context) {
		if len(logo) == 0 {
			ctx.Resp.WriteHeader(http.StatusNotFound)
			return
		}

		ctx.Resp.Header().Set("Content-Type", "image/png")
		ctx.Resp.WriteHeader(http.StatusOK)
		ctx.Resp.Write(logo)
	}
}

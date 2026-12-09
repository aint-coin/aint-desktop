package aint

import (
	_ "embed"
	"net/http"

	macaron "gopkg.in/macaron.v1"
)

//go:embed hello.html
var helloHTML []byte

// initMacaron builds the macaron instance used by the local backend. Classic
// bundles the logger, recovery, static file and template middlewares, so new
// routes can be added without extra setup.
func initMacaron() *macaron.Macaron {
	m := macaron.Classic()

	return m
}

// helloView serves the hello world page the web view loads on startup.
func helloView(ctx *macaron.Context) {
	ctx.Resp.Header().Set("Content-Type", "text/html; charset=utf-8")
	ctx.Resp.WriteHeader(http.StatusOK)
	ctx.Resp.Write(helloHTML)
}

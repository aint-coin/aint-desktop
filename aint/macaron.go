package aint

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	macaron "gopkg.in/macaron.v1"
)

//go:embed index.html
var indexHTML []byte

// Bootstrap is embedded so the window renders the page without network access.
//
//go:embed static/bootstrap.min.css
var bootstrapCSS []byte

//go:embed static/bootstrap.bundle.min.js
var bootstrapJS []byte

//go:embed static/app.js
var appJS []byte

// logoPath is the URL the page loads the application logo from.
const logoPath = "/logo.png"

// initMacaron builds the macaron instance used by the local backend. Classic
// bundles the logger, recovery, static file and template middlewares, so new
// routes can be added without extra setup.
func initMacaron() *macaron.Macaron {
	m := macaron.Classic()

	return m
}

// indexView serves the page the web view (or the browser, with --browser) shows:
// the logo and the Aint node download.
func indexView(ctx *macaron.Context) {
	writeBody(ctx, "text/html; charset=utf-8", indexHTML)
}

// logoView serves the application logo the page displays.
func logoView(logo []byte) macaron.Handler {
	return func(ctx *macaron.Context) {
		writeBody(ctx, "image/png", logo)
	}
}

// bootstrapCSSView serves the stylesheet the page is built with.
func bootstrapCSSView(ctx *macaron.Context) {
	writeBody(ctx, "text/css; charset=utf-8", bootstrapCSS)
}

// bootstrapJSView serves the Bootstrap script the page loads.
func bootstrapJSView(ctx *macaron.Context) {
	writeBody(ctx, "text/javascript; charset=utf-8", bootstrapJS)
}

// appJSView serves the page's own script.
func appJSView(ctx *macaron.Context) {
	writeBody(ctx, "text/javascript; charset=utf-8", appJS)
}

// nodeStatusView reports whether the node is downloaded and how far a running
// download has got.
func nodeStatusView(ctx *macaron.Context) {
	writeJSON(ctx, http.StatusOK, nodeState.Status())
}

// nodeDownloadView starts downloading the node; the page follows the progress
// through nodeStatusView.
func nodeDownloadView(ctx *macaron.Context) {
	nodeState.Start()
	writeJSON(ctx, http.StatusAccepted, nodeState.Status())
}

// nodesStatusView reports the three nodes.
func nodesStatusView(ctx *macaron.Context) {
	writeJSON(ctx, http.StatusOK, map[string]interface{}{"nodes": nodes.Status()})
}

// nodesStartView and nodesStopView start and stop one node, chosen by the
// request's index parameter.
func nodesStartView(ctx *macaron.Context) { nodeAction(ctx, nodes.Start) }
func nodesStopView(ctx *macaron.Context)  { nodeAction(ctx, nodes.Stop) }

// nodeAction applies action to the node named in the index parameter and answers
// with the state of all three nodes.
func nodeAction(ctx *macaron.Context, action func(int) error) {
	index, err := strconv.Atoi(ctx.Query("index"))
	if err != nil {
		writeJSON(ctx, http.StatusBadRequest, map[string]string{"error": "index must be a number"})
		return
	}

	if err := action(index); err != nil {
		log.Printf("node %d: %v", index, err)
	}

	writeJSON(ctx, http.StatusOK, map[string]interface{}{"nodes": nodes.Status()})
}

// writeBody writes body with the given content type, answering 404 when there is
// nothing to serve.
func writeBody(ctx *macaron.Context, contentType string, body []byte) {
	if len(body) == 0 {
		ctx.Resp.WriteHeader(http.StatusNotFound)
		return
	}

	ctx.Resp.Header().Set("Content-Type", contentType)
	ctx.Resp.WriteHeader(http.StatusOK)
	ctx.Resp.Write(body)
}

// writeJSON writes v as the response body.
func writeJSON(ctx *macaron.Context, status int, v interface{}) {
	ctx.Resp.Header().Set("Content-Type", "application/json")
	ctx.Resp.WriteHeader(status)
	if err := json.NewEncoder(ctx.Resp).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

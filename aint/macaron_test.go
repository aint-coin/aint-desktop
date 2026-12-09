package aint

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	macaron "gopkg.in/macaron.v1"
)

// testServer routes the real handlers on a fresh macaron instance.
func testServer(logo []byte) *macaron.Macaron {
	m := macaron.New()
	routes(m, logo)
	return m
}

// get performs a GET request against m.
func get(t *testing.T, m *macaron.Macaron, path string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// TestIndexView guards the page the window shows: it is built with Bootstrap,
// shows the logo and offers the node download.
func TestIndexView(t *testing.T) {
	rec := get(t, testServer([]byte("\x89PNG logo")), "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "text/html; charset=utf-8"; got != want {
		t.Errorf("content type = %q, want %q", got, want)
	}

	page := rec.Body.String()
	for _, want := range []string{
		`href="/static/bootstrap.min.css"`,
		`src="/static/bootstrap.bundle.min.js"`,
		`src="/static/app.js"`,
		`<img src="` + logoPath + `"`,
		"max-width: 200px",
		"top: 50px",
		"translate-middle-x",
		"min-height: 100vh",
		"bg-white",
		"Download Aint Node",
		`id="nodes"`,
		`id="node-list"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page does not contain %q", want)
		}
	}

	// The downloaded state is shown by the node buttons, not by a message.
	if strings.Contains(page, "Aint Node downloaded") {
		t.Error("the page still shows the \"Aint Node downloaded.\" message")
	}
}

// TestStaticViews guards that the stylesheet and scripts the page links are
// embedded and served, so the window renders without network access.
func TestStaticViews(t *testing.T) {
	m := testServer([]byte("\x89PNG logo"))

	for _, asset := range []struct {
		path        string
		contentType string
		marker      string
	}{
		{path: "/static/bootstrap.min.css", contentType: "text/css; charset=utf-8", marker: "Bootstrap"},
		{path: "/static/bootstrap.bundle.min.js", contentType: "text/javascript; charset=utf-8", marker: "Bootstrap"},
		{path: "/static/app.js", contentType: "text/javascript; charset=utf-8", marker: "refreshNodes"},
	} {
		rec := get(t, m, asset.path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d, want %d", asset.path, rec.Code, http.StatusOK)
			continue
		}
		if got := rec.Header().Get("Content-Type"); got != asset.contentType {
			t.Errorf("%s content type = %q, want %q", asset.path, got, asset.contentType)
		}
		if !strings.Contains(rec.Body.String(), asset.marker) {
			t.Errorf("%s does not contain %q", asset.path, asset.marker)
		}
	}

	// The page's script talks to the node endpoints.
	for _, want := range []string{"/node/status", "/node/download", "/nodes/start", "/nodes/stop"} {
		if !strings.Contains(string(appJS), want) {
			t.Errorf("app.js does not use %s", want)
		}
	}
}

// TestLogoView guards the logo the page displays: the route serves the embedded
// PNG, so the window needs no network access.
func TestLogoView(t *testing.T) {
	logo := []byte("\x89PNG logo")
	rec := get(t, testServer(logo), logoPath)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "image/png"; got != want {
		t.Errorf("content type = %q, want %q", got, want)
	}
	if !bytes.Equal(rec.Body.Bytes(), logo) {
		t.Errorf("body = %q, want the logo bytes", rec.Body.Bytes())
	}
}

// TestLogoViewMissing checks that a binary without the logo reports it instead of
// serving an empty image.
func TestLogoViewMissing(t *testing.T) {
	rec := get(t, testServer(nil), logoPath)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

// TestNodeDownloadRoute drives the two node endpoints: the window asks for the
// node, polls the status while it downloads, and ends up with both files in the
// node directory.
func TestNodeDownloadRoute(t *testing.T) {
	cacheDir := t.TempDir()
	jar, conf := fakeNodeRelease(t, cacheDir)

	previous := nodeState
	nodeState = &nodeManager{}
	t.Cleanup(func() { nodeState = previous })

	m := testServer([]byte("\x89PNG logo"))

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/node/download", nil))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusAccepted)
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var status NodeStatus
		if err := json.Unmarshal(get(t, m, "/node/status").Body.Bytes(), &status); err != nil {
			t.Fatalf("decode status: %v", err)
		}
		if status.Error != "" {
			t.Fatalf("download failed: %s", status.Error)
		}
		if status.Installed {
			for name, want := range map[string][]byte{nodeJarName: jar, nodeConfName: conf} {
				got, err := os.ReadFile(filepath.Join(cacheDir, name))
				if err != nil {
					t.Fatalf("read %s: %v", name, err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("%s = %d bytes, want %d", name, len(got), len(want))
				}
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the node download did not finish")
}

// TestNodesRoutes checks the node endpoints the Start/Stop buttons use.
func TestNodesRoutes(t *testing.T) {
	previous := nodes
	nodes = &nodesController{}
	t.Cleanup(func() { nodes = previous })

	m := testServer([]byte("\x89PNG logo"))

	rec := get(t, m, "/nodes")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var payload struct {
		Nodes []NodeRunnerStatus `json:"nodes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode nodes: %v", err)
	}
	if len(payload.Nodes) != nodeCount {
		t.Fatalf("got %d nodes, want %d", len(payload.Nodes), nodeCount)
	}
	for i, node := range payload.Nodes {
		if node.Index != i+1 {
			t.Errorf("node %d is numbered %d", i+1, node.Index)
		}
	}

	// The index has to be a number.
	rec = httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/nodes/start?index=nope", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

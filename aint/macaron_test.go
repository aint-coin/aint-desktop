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
		`<img src="` + logoPath + `"`,
		"max-width: 200px",
		"padding-top: 50px",
		"bg-white",
		"Download Aint Node",
		"Aint Node downloaded.",
		"/node/status",
		"/node/download",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page does not contain %q", want)
		}
	}
}

// TestBootstrapViews guards that the Bootstrap files the page links are embedded
// and served, so the window renders without network access.
func TestBootstrapViews(t *testing.T) {
	m := testServer([]byte("\x89PNG logo"))

	for _, asset := range []struct {
		path        string
		contentType string
	}{
		{path: "/static/bootstrap.min.css", contentType: "text/css; charset=utf-8"},
		{path: "/static/bootstrap.bundle.min.js", contentType: "text/javascript; charset=utf-8"},
	} {
		rec := get(t, m, asset.path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d, want %d", asset.path, rec.Code, http.StatusOK)
			continue
		}
		if got := rec.Header().Get("Content-Type"); got != asset.contentType {
			t.Errorf("%s content type = %q, want %q", asset.path, got, asset.contentType)
		}
		if !strings.Contains(rec.Body.String(), "Bootstrap") {
			t.Errorf("%s does not look like Bootstrap", asset.path)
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
				got, err := os.ReadFile(filepath.Join(cacheDir, "aint-desktop", "node", name))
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

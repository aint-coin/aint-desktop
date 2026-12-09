package aint

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	macaron "gopkg.in/macaron.v1"
)

// TestHelloView guards the page the window loads: it has to be served as HTML and
// show the logo image.
func TestHelloView(t *testing.T) {
	m := macaron.New()
	routes(m, []byte("\x89PNG logo"))

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "text/html; charset=utf-8"; got != want {
		t.Errorf("content type = %q, want %q", got, want)
	}

	page := rec.Body.String()
	if !strings.Contains(page, `<img src="`+logoPath+`"`) {
		t.Errorf("page does not show %s", logoPath)
	}
	if !strings.Contains(page, "background: #ffffff") {
		t.Error("page background is not white")
	}
	if !strings.Contains(page, "max-width: min(200px, 100%)") {
		t.Error("the logo is not capped at 200px wide")
	}
	if !strings.Contains(page, "align-items: flex-start") {
		t.Error("the logo is not aligned to the top of the window")
	}
	if !strings.Contains(page, "padding: 50px") {
		t.Error("the logo has no 50px margin at the top")
	}
}

// TestLogoView guards the logo the page displays: the route serves the embedded
// PNG, so the window needs no network access.
func TestLogoView(t *testing.T) {
	logo := []byte("\x89PNG logo")
	m := macaron.New()
	routes(m, logo)

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, logoPath, nil))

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
	m := macaron.New()
	routes(m, nil)

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, logoPath, nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

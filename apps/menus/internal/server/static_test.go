package server

import (
	"net/http"
	"strings"
	"testing"
)

// Every URL outside /api/, /assets/ and the probes is a client-side route.
func TestClientRoutesServeIndex(t *testing.T) {
	h := newTestHandler(10)
	for _, path := range []string{"/", "/recipes/new", "/recipes/3", "/recipes/3/edit", "/shopping", "/ingredients", "/login", "/nope/deep"} {
		rec := get(t, h, http.MethodGet, path)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>app</title>") {
			t.Errorf("GET %s = %d %q, want 200 with index.html", path, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s Cache-Control = %q, want no-cache", path, got)
		}
	}
}

func TestStaticFiles(t *testing.T) {
	h := newTestHandler(10)

	rec := get(t, h, http.MethodGet, "/assets/index-a.js")
	if rec.Code != http.StatusOK || rec.Body.String() != "console.log(1)" {
		t.Errorf("asset = %d %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("asset Cache-Control = %q, want immutable", got)
	}

	if rec := get(t, h, http.MethodGet, "/favicon.svg"); rec.Body.String() != "<svg/>" {
		t.Errorf("favicon body = %q", rec.Body.String())
	}

	// The manifest (T14) must be served with its own media type, or browsers ignore it.
	rec = get(t, h, http.MethodGet, "/manifest.webmanifest")
	if rec.Code != http.StatusOK {
		t.Errorf("manifest status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/manifest+json" {
		t.Errorf("manifest Content-Type = %q, want application/manifest+json", got)
	}

	// A missing asset must not become the HTML page: a <script> would receive HTML.
	if rec := get(t, h, http.MethodGet, "/assets/missing.js"); rec.Code != http.StatusNotFound {
		t.Errorf("missing asset = %d, want 404", rec.Code)
	}
}

func TestStaticRejectsUnsafeMethods(t *testing.T) {
	rec := get(t, newTestHandler(10), http.MethodPost, "/shopping")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /shopping = %d, want 405", rec.Code)
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestMux_ServesUI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("the ui"), 0o600); err != nil {
		t.Fatal(err)
	}
	mux := newMux("server-secret", nil, dir, "browser-key")

	if rec := get(t, mux, "/"); rec.Code != http.StatusOK || rec.Body.String() != "the ui" {
		t.Fatalf("GET / = %d %q", rec.Code, rec.Body)
	}
	config := get(t, mux, "/config.js").Body.String()
	if !strings.Contains(config, `"googleMapsApiKey":"browser-key"`) {
		t.Fatalf("browser key missing from config: %s", config)
	}
	if strings.Contains(config, "server-secret") {
		t.Fatal("config exposes the server key")
	}
	if rec := get(t, mux, "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rec.Code)
	}
}

func TestMux_RedirectsWithoutBrowserKey(t *testing.T) {
	if rec := get(t, newMux("server-secret", nil, t.TempDir(), ""), "/"); rec.Code != http.StatusSeeOther {
		t.Fatalf("GET / = %d, want 303", rec.Code)
	}
}

// Whitebox test
func TestHome(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(Home)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusSeeOther {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusMovedPermanently)
	}

	body := strings.TrimSpace(rr.Body.String())
	if len(body) < 1 {
		t.Error("handler returned unexpected body")
	}
}

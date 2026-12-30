package router_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Roll1Tavern/users/internal/router"
)

func serve(method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	router.New().ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON body %q: %v", rec.Body.String(), err)
	}
	return body
}

func TestHealthReturnsOKStatus(t *testing.T) {
	rec := serve(http.MethodGet, "/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if body := decode(t, rec); body["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", body["status"])
	}
}

func TestUnknownRouteReturnsProblemDetails(t *testing.T) {
	rec := serve(http.MethodGet, "/does-not-exist")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("expected application/problem+json, got %q", ct)
	}
	if body := decode(t, rec); body["title"] != "Not Found" || body["status"] != float64(404) {
		t.Errorf("unexpected body: %#v", body)
	}
}

func TestWrongMethodReturnsProblemDetails(t *testing.T) {
	rec := serve(http.MethodPost, "/health")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("expected application/problem+json, got %q", ct)
	}
	if body := decode(t, rec); body["title"] != "Method Not Allowed" {
		t.Errorf("unexpected body: %#v", body)
	}
}

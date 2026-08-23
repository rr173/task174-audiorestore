package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestHealthReportsRequestMetrics(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	api := New(service.New(s))

	first := httptest.NewRecorder()
	api.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first health status=%d", first.Code)
	}

	missing := httptest.NewRecorder()
	api.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status=%d", missing.Code)
	}

	second := httptest.NewRecorder()
	api.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	var body struct {
		RequestCount int `json:"request_count"`
		ErrorCount   int `json:"error_count"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.RequestCount != 2 || body.ErrorCount != 1 {
		t.Fatalf("metrics=%+v body=%s", body, second.Body.String())
	}
}

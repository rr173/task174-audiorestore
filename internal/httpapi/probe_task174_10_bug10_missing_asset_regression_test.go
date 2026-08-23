package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"task174-audiorestore/internal/httpapi"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestMissingAssetReturnsNotFound(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	api := httpapi.New(service.New(db))
	rr := httptest.NewRecorder()
	api.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/assets/does-not-exist", nil))
	if rr.Code != http.StatusNotFound { t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String()) }
}

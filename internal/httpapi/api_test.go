package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task174-audiorestore/internal/model"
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

// TestGetAssetMissingReturns404 锁定：读取不存在的音频资产必须返回
// 资源不存在错误与 HTTP 404，而非因空指针导致服务崩溃。
func TestGetAssetMissingReturns404(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	api := New(service.New(s))

	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/assets/ast-does-not-exist", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("缺失资产应返回 404，得到 %d；body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析错误体失败：%v；body=%s", err, rec.Body.String())
	}
	if !model.IsNotFound(model.ErrNotFound) {
		t.Fatal("ErrNotFound 须可被识别为资源缺失")
	}
	if resp.Error == "" {
		t.Fatalf("错误体不应为空；body=%s", rec.Body.String())
	}
}

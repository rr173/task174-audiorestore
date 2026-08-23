// Package httpapi 提供 JSON HTTP 接口，路由统一以 /api 开头。
// 页面数据必须来自后端实际计算结果。
package httpapi

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"task174-audiorestore/internal/metrics"
	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
)

// API 是 HTTP 处理器，组合编排服务。
type API struct {
	svc     *service.Service
	mux     *http.ServeMux
	metrics *metrics.Metrics
}

// New 构造 API 并注册全部路由。
func New(svc *service.Service) *API {
	a := &API{svc: svc, mux: http.NewServeMux(), metrics: metrics.New()}
	a.routes()
	return a
}

// ServeHTTP 实现 http.Handler。
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mw := &statusWriter{ResponseWriter: w}
	a.mux.ServeHTTP(mw, r)
	if mw.status >= http.StatusBadRequest {
		a.metrics.Inc(fmt.Errorf("http status %d", mw.status))
	} else {
		a.metrics.Inc(nil)
	}
}

// statusWriter 记录最终响应码，让请求指标覆盖成功与错误边界。
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

// routes 注册所有 /api 端点。
func (a *API) routes() {
	// 资产
	a.mux.HandleFunc("POST /api/assets", a.handleCreateAsset)
	a.mux.HandleFunc("GET /api/assets", a.handleListAssets)
	a.mux.HandleFunc("GET /api/assets/{id}", a.handleGetAsset)
	a.mux.HandleFunc("POST /api/assets/{id}/promote", a.handlePromoteAsset)
	a.mux.HandleFunc("POST /api/assets/{id}/begin-repair", a.handleBeginRepair)
	a.mux.HandleFunc("POST /api/assets/{id}/archive", a.handleArchiveAsset)
	// 区段与瑕疵
	a.mux.HandleFunc("POST /api/assets/{id}/segments", a.handleIngestSegments)
	a.mux.HandleFunc("GET /api/assets/{id}/segments", a.handleListSegments)
	a.mux.HandleFunc("POST /api/assets/{id}/flaws", a.handleRecordFlaw)
	a.mux.HandleFunc("GET /api/assets/{id}/flaws", a.handleListFlaws)
	// 候选
	a.mux.HandleFunc("POST /api/assets/{id}/candidates/generate", a.handleGenerateCandidates)
	a.mux.HandleFunc("GET /api/assets/{id}/candidates", a.handleListCandidates)
	a.mux.HandleFunc("POST /api/candidates/{id}/approve", a.handleApproveCandidate)
	a.mux.HandleFunc("POST /api/candidates/{id}/reject", a.handleRejectCandidate)
	// 保护区
	a.mux.HandleFunc("POST /api/assets/{id}/protections", a.handleProtectRegion)
	a.mux.HandleFunc("GET /api/assets/{id}/protections", a.handleListProtections)
	// 方案
	a.mux.HandleFunc("POST /api/assets/{id}/plans", a.handleCreatePlan)
	a.mux.HandleFunc("GET /api/assets/{id}/plans", a.handleListPlans)
	a.mux.HandleFunc("GET /api/plans/{id}", a.handleGetPlan)
	a.mux.HandleFunc("POST /api/plans/{id}/signoff", a.handleSignOffPlan)
	a.mux.HandleFunc("POST /api/plans/{id}/deliver", a.handleDeliverPlan)
	a.mux.HandleFunc("POST /api/plans/{id}/revise", a.handleRevisePlan)
	a.mux.HandleFunc("GET /api/plans/{id}/export", a.handleExportPlan)
	a.mux.HandleFunc("GET /api/plans/{id}/replay", a.handleReplayPlan)
	// 概览
	a.mux.HandleFunc("GET /api/overview", a.handleOverview)
	a.mux.HandleFunc("GET /api/health", a.handleHealth)
	// 页面
	a.mux.HandleFunc("GET /", a.handleIndex)
}

// ===== 辅助 =====

func (a *API) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (a *API) writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case model.IsNotFound(err):
		status = http.StatusNotFound
	case model.IsConflict(err):
		status = http.StatusConflict
	case model.IsInvalid(err) || isValidation(err):
		status = http.StatusBadRequest
	case isProtected(err), isAnchor(err), isOutOfBoundary(err), isBadTransition(err),
		isDuplicate(err), isOverlap(err), isFrozen(err):
		status = http.StatusConflict
	}
	log.Printf("http error: %v", err)
	a.writeJSON(w, status, map[string]any{"error": err.Error()})
}

func (a *API) pathValue(r *http.Request, key string) string {
	v := r.PathValue(key)
	return strings.TrimSpace(v)
}

func (a *API) decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func isValidation(err error) bool {
	var ve *model.ValidationError
	return asErr(err, &ve)
}

func asErr[T error](err error, target *T) bool {
	for err != nil {
		if v, ok := err.(T); ok {
			*target = v
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func isProtected(err error) bool { return isKind(err, model.ErrProtectedRegion) }
func isAnchor(err error) bool    { return isKind(err, model.ErrAnchorOutOfRange) }

func isOutOfBoundary(err error) bool { return isKind(err, model.ErrOutOfBoundary) }
func isBadTransition(err error) bool { return isKind(err, model.ErrBadTransition) }
func isDuplicate(err error) bool     { return isKind(err, model.ErrDuplicate) }
func isOverlap(err error) bool       { return isKind(err, model.ErrOverlap) }
func isFrozen(err error) bool        { return isKind(err, model.ErrDeliveredFrozen) }

func isKind(err error, kind error) bool {
	for err != nil {
		if err == kind {
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

// now 提供当前时间（供响应时间戳）。
func now() time.Time { return time.Now().UTC() }

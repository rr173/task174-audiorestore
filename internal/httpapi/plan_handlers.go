package httpapi

import (
	"net/http"

	"task174-audiorestore/internal/model"
)

// ===== 方案 =====

func (a *API) handleCreatePlan(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePlanRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	p, err := a.svc.CreatePlan(r.Context(), a.pathValue(r, "id"), req.ApprovedBy)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, p)
}

func (a *API) handleListPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := a.svc.ListPlans(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, plans)
}

func (a *API) handleGetPlan(w http.ResponseWriter, r *http.Request) {
	p, err := a.svc.GetPlan(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, p)
}

func (a *API) handleSignOffPlan(w http.ResponseWriter, r *http.Request) {
	var req model.SignOffRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	p, err := a.svc.SignOffPlan(r.Context(), a.pathValue(r, "id"), req.ApprovedBy)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, p)
}

func (a *API) handleDeliverPlan(w http.ResponseWriter, r *http.Request) {
	var req model.SignOffRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	p, err := a.svc.DeliverPlan(r.Context(), a.pathValue(r, "id"), req.ApprovedBy)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, p)
}

func (a *API) handleRevisePlan(w http.ResponseWriter, r *http.Request) {
	var req model.ReviseRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	p, err := a.svc.RevisePlan(r.Context(), a.pathValue(r, "id"), req.ApprovedBy, req.Reason)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, p)
}

func (a *API) handleExportPlan(w http.ResponseWriter, r *http.Request) {
	out, err := a.svc.ExportPlan(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(out))
}

func (a *API) handleReplayPlan(w http.ResponseWriter, r *http.Request) {
	st, err := a.svc.ValidateReplay(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, st)
}

// ===== 概览与健康 =====

func (a *API) handleOverview(w http.ResponseWriter, r *http.Request) {
	o, err := a.svc.Overview(r.Context())
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, o)
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	total, errors, uptime := a.metrics.Snapshot()
	a.writeJSON(w, http.StatusOK, map[string]any{
		"status":        "ok",
		"time":          now(),
		"request_count": total,
		"error_count":   errors,
		"uptime_ms":     uptime.Milliseconds(),
	})
}

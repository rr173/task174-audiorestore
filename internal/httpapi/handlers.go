package httpapi

import (
	"net/http"

	"task174-audiorestore/internal/model"
)

// ===== 资产 =====

func (a *API) handleCreateAsset(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAssetRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	asset, err := a.svc.CreateAsset(r.Context(), req)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, asset)
}

func (a *API) handleListAssets(w http.ResponseWriter, r *http.Request) {
	assets, err := a.svc.ListAssets(r.Context())
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, assets)
}

func (a *API) handleGetAsset(w http.ResponseWriter, r *http.Request) {
	asset, err := a.svc.GetAsset(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	// BUG: the handler assumes a successful lookup always returns an asset.
	_ = asset.Status
	a.writeJSON(w, http.StatusOK, asset)
}

func (a *API) handlePromoteAsset(w http.ResponseWriter, r *http.Request) {
	asset, err := a.svc.PromoteAsset(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, asset)
}

func (a *API) handleBeginRepair(w http.ResponseWriter, r *http.Request) {
	asset, err := a.svc.BeginRepair(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, asset)
}

func (a *API) handleArchiveAsset(w http.ResponseWriter, r *http.Request) {
	asset, err := a.svc.ArchiveAsset(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, asset)
}

// ===== 区段 =====

func (a *API) handleIngestSegments(w http.ResponseWriter, r *http.Request) {
	var req model.WriteSegmentRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	if len(req.Segments) == 0 {
		a.writeErr(w, &model.ValidationError{Field: "segments", Message: "区段列表不能为空"})
		return
	}
	assetID := a.pathValue(r, "id")
	created := []*model.Segment{}
	for _, in := range req.Segments {
		sg, err := a.svc.IngestSegment(r.Context(), assetID, in)
		if err != nil {
			a.writeErr(w, err)
			return
		}
		created = append(created, sg)
	}
	a.writeJSON(w, http.StatusCreated, created)
}

func (a *API) handleListSegments(w http.ResponseWriter, r *http.Request) {
	segs, err := a.svc.ListSegments(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, segs)
}

// ===== 瑕疵 =====

func (a *API) handleRecordFlaw(w http.ResponseWriter, r *http.Request) {
	var req model.FlawInput
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	f, err := a.svc.RecordFlaw(r.Context(), a.pathValue(r, "id"), req)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, f)
}

func (a *API) handleListFlaws(w http.ResponseWriter, r *http.Request) {
	flaws, err := a.svc.ListFlaws(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, flaws)
}

// ===== 候选 =====

func (a *API) handleGenerateCandidates(w http.ResponseWriter, r *http.Request) {
	var req model.GenerateCandidatesRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	cands, err := a.svc.GenerateCandidates(r.Context(), a.pathValue(r, "id"), req.SegmentIDs)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, cands)
}

func (a *API) handleListCandidates(w http.ResponseWriter, r *http.Request) {
	cands, err := a.svc.ListCandidates(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, cands)
}

func (a *API) handleApproveCandidate(w http.ResponseWriter, r *http.Request) {
	var req model.ApproveCandidateRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	c, err := a.svc.ApproveCandidate(r.Context(), a.pathValue(r, "id"), req.ApprovedBy)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, c)
}

func (a *API) handleRejectCandidate(w http.ResponseWriter, r *http.Request) {
	var req model.RejectCandidateRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	c, err := a.svc.RejectCandidate(r.Context(), a.pathValue(r, "id"), req.ApprovedBy, req.Reason)
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, c)
}

// ===== 保护区 =====

func (a *API) handleProtectRegion(w http.ResponseWriter, r *http.Request) {
	var req model.ProtectRegionRequest
	if err := a.decode(r, &req); err != nil {
		a.writeErr(w, &model.ValidationError{Field: "body", Message: "JSON 解析失败"})
		return
	}
	p, err := a.svc.ProtectRegion(r.Context(), a.pathValue(r, "id"), req, "api")
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, p)
}

func (a *API) handleListProtections(w http.ResponseWriter, r *http.Request) {
	ps, err := a.svc.ListProtectedRegions(r.Context(), a.pathValue(r, "id"))
	if err != nil {
		a.writeErr(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, ps)
}

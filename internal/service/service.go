// Package service 是 HTTP 层与领域模块之间的编排层。
// 它组合资产、检测、候选、约束、方案各模块，提供跨模块的
// 业务用例，并负责重启恢复（Recover）。
package service

import (
	"context"
	"fmt"

	"task174-audiorestore/internal/asset"
	"task174-audiorestore/internal/candidate"
	"task174-audiorestore/internal/constraint"
	"task174-audiorestore/internal/detect"
	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/plan"
	"task174-audiorestore/internal/store"
)

// Service 是应用编排服务。
type Service struct {
	store      store.Storer
	asset      *asset.Service
	detect     *detect.Service
	candidate  *candidate.Service
	constraint *constraint.Service
	plan       *plan.Service
}

// New 构造编排服务。
func New(st store.Storer) *Service {
	return &Service{
		store:      st,
		asset:      asset.New(),
		detect:     detect.New(),
		candidate:  candidate.New(),
		constraint: constraint.New(),
		plan:       plan.New(),
	}
}

// Store 暴露底层存储（供 demo 与测试使用）。
func (s *Service) Store() store.Storer { return s.store }

// ===== 资产 =====

func (s *Service) CreateAsset(ctx context.Context, req model.CreateAssetRequest) (*model.AudioAsset, error) {
	return s.asset.Create(ctx, s.store, req)
}

func (s *Service) GetAsset(ctx context.Context, id string) (*model.AudioAsset, error) {
	return s.store.GetAsset(ctx, id)
}

func (s *Service) ListAssets(ctx context.Context) ([]*model.AudioAsset, error) {
	return s.store.ListAssets(ctx)
}

func (s *Service) PromoteAsset(ctx context.Context, id string) (*model.AudioAsset, error) {
	return s.asset.Promote(ctx, s.store, id)
}

func (s *Service) BeginRepair(ctx context.Context, id string) (*model.AudioAsset, error) {
	return s.asset.BeginRepair(ctx, s.store, id)
}

func (s *Service) ArchiveAsset(ctx context.Context, id string) (*model.AudioAsset, error) {
	return s.asset.Archive(ctx, s.store, id)
}

// ===== 区段与检测 =====

func (s *Service) IngestSegment(ctx context.Context, assetID string,
	in model.SegmentSummary) (*model.Segment, error) {
	return s.detect.IngestSegment(ctx, s.store, assetID, in)
}

func (s *Service) ListSegments(ctx context.Context, assetID string) ([]*model.Segment, error) {
	return s.store.ListSegments(ctx, assetID)
}

func (s *Service) RecordFlaw(ctx context.Context, assetID string,
	in model.FlawInput) (*model.Flaw, error) {
	return s.detect.Record(ctx, s.store, assetID, in)
}

func (s *Service) ListFlaws(ctx context.Context, assetID string) ([]*model.Flaw, error) {
	return s.detect.List(ctx, s.store, assetID)
}

// ===== 候选 =====

func (s *Service) GenerateCandidates(ctx context.Context, assetID string,
	segIDs []string) ([]*model.RepairCandidate, error) {
	if len(segIDs) == 0 {
		return nil, &model.ValidationError{Field: "segment_ids", Message: "必须指定至少一个区段"}
	}
	return s.candidate.Generate(ctx, s.store, assetID, segIDs)
}

// ReEvaluateCandidates 在约束变化（如新增保护区）后重评资产候选。
func (s *Service) ReEvaluateCandidates(ctx context.Context, assetID string) (int, error) {
	return s.candidate.ReEvaluateForAsset(ctx, s.store, assetID)
}

func (s *Service) ListCandidates(ctx context.Context, assetID string) ([]*model.RepairCandidate, error) {
	return s.candidate.List(ctx, s.store, assetID)
}

func (s *Service) GetCandidate(ctx context.Context, id string) (*model.RepairCandidate, error) {
	return s.store.GetCandidate(ctx, id)
}

func (s *Service) ApproveCandidate(ctx context.Context, id, approvedBy string) (*model.RepairCandidate, error) {
	return s.candidate.Approve(ctx, s.store, id, approvedBy)
}

func (s *Service) RejectCandidate(ctx context.Context, id, approvedBy, reason string) (*model.RepairCandidate, error) {
	return s.candidate.Reject(ctx, s.store, id, approvedBy, reason)
}

// ===== 保护区 =====

func (s *Service) ProtectRegion(ctx context.Context, assetID string,
	in model.ProtectRegionRequest, createdBy string) (*model.ProtectedRegion, error) {
	if in.StartMS < 0 || in.EndMS <= in.StartMS {
		return nil, &model.ValidationError{Field: "start_ms/end_ms", Message: "保护区时间非法"}
	}
	asset, err := s.store.GetAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if in.EndMS > asset.DurationMS {
		return nil, &model.ValidationError{Field: "end_ms", Message: "保护区越出资产时长"}
	}
	p := &model.ProtectedRegion{
		ID:        newRegionID(),
		AssetID:   assetID,
		StartMS:   in.StartMS,
		EndMS:     in.EndMS,
		Label:     in.Label,
		CreatedBy: createdBy,
		CreatedAt: model.TimeNow(),
	}
	if err := s.store.InsertProtectedRegion(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) ListProtectedRegions(ctx context.Context, assetID string) ([]*model.ProtectedRegion, error) {
	return s.store.ListProtectedRegions(ctx, assetID)
}

// ===== 方案 =====

func (s *Service) CreatePlan(ctx context.Context, assetID, approvedBy string) (*model.RepairPlan, error) {
	return s.plan.Create(ctx, s.store, assetID, approvedBy)
}

func (s *Service) GetPlan(ctx context.Context, id string) (*model.RepairPlan, error) {
	return s.plan.Get(ctx, s.store, id)
}

func (s *Service) ListPlans(ctx context.Context, assetID string) ([]*model.RepairPlan, error) {
	return s.plan.List(ctx, s.store, assetID)
}

func (s *Service) SignOffPlan(ctx context.Context, id, approvedBy string) (*model.RepairPlan, error) {
	return s.plan.SignOff(ctx, s.store, id, approvedBy)
}

func (s *Service) DeliverPlan(ctx context.Context, id, approvedBy string) (*model.RepairPlan, error) {
	return s.plan.Deliver(ctx, s.store, id, approvedBy)
}

func (s *Service) RevisePlan(ctx context.Context, id, approvedBy, reason string) (*model.RepairPlan, error) {
	return s.plan.Revise(ctx, s.store, id, approvedBy, reason)
}

func (s *Service) ExportPlan(ctx context.Context, id string) (string, error) {
	return s.plan.Export(ctx, s.store, id)
}

// ===== 概览 =====

// Overview 汇总资产的关键指标（供控制台展示）。
type Overview struct {
	AssetCount         int `json:"asset_count"`
	SegmentCount       int `json:"segment_count"`
	FlawCount          int `json:"flaw_count"`
	CandidateCount     int `json:"candidate_count"`
	ApprovedCount      int `json:"approved_count"`
	PlanCount          int `json:"plan_count"`
	DeliveredPlanCount int `json:"delivered_plan_count"`
}

func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	assets, err := s.store.ListAssets(ctx)
	if err != nil {
		return nil, err
	}
	o := &Overview{AssetCount: len(assets)}
	for _, a := range assets {
		segs, err := s.store.ListSegments(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		o.SegmentCount += len(segs)
		flaws, err := s.store.ListFlaws(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		o.FlawCount += len(flaws)
		cands, err := s.store.ListCandidates(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		o.CandidateCount += len(cands)
		for _, c := range cands {
			if c.Status == model.CandidateApproved {
				o.ApprovedCount++
			}
		}
		plans, err := s.store.ListPlans(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		o.PlanCount += len(plans)
		for _, p := range plans {
			if p.Status == model.PlanDelivered {
				o.DeliveredPlanCount++
			}
		}
	}
	return o, nil
}

func newRegionID() string {
	return fmt.Sprintf("prt-%d", model.TimeNow().UnixNano())
}

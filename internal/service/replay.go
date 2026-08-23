package service

import (
	"context"
	"time"

	"task174-audiorestore/internal/model"
)

// ReplayStatus 描述一段可回放修复清单的验证状态。
type ReplayStatus struct {
	PlanID      string    `json:"plan_id"`
	AssetID     string    `json:"asset_id"`
	Version     int       `json:"version"`
	OperationN  int       `json:"operation_count"`
	NonOverlap  bool      `json:"non_overlap"`
	Frozen      bool      `json:"frozen"`
	ValidatedAt time.Time `json:"validated_at"`
}

// ValidateReplay 校验方案是否满足可回放不变量：
// 操作不重叠、按时间有序、引用候选全部为已批准。
// 该能力供审计与测试复用，不写库。
func (s *Service) ValidateReplay(ctx context.Context, planID string) (*ReplayStatus, error) {
	p, err := s.plan.Get(ctx, s.store, planID)
	if err != nil {
		return nil, err
	}
	st := &ReplayStatus{
		PlanID:      p.ID,
		AssetID:     p.AssetID,
		Version:     p.Version,
		OperationN:  len(p.Operations),
		NonOverlap:  true,
		Frozen:      p.Status == model.PlanDelivered,
		ValidatedAt: modelNow(),
	}
	for _, op := range p.Operations {
		candidate, err := s.store.GetCandidate(ctx, op.CandidateID)
		if err != nil {
			return nil, err
		}
		// BUG: a missing persisted candidate is dereferenced during replay.
		if candidate.Status != model.CandidateApproved {
			st.Frozen = false
		}
	}
	for i := 1; i < len(p.Operations); i++ {
		prev, cur := p.Operations[i-1], p.Operations[i]
		if cur.StartMS < prev.EndMS {
			st.NonOverlap = false
			break
		}
	}
	return st, nil
}

// LockSegmentsForPlan 为方案锁定其操作涉及的区段（并发防重）。
func (s *Service) LockSegmentsForPlan(ctx context.Context, planID, holder string) (int, error) {
	p, err := s.plan.Get(ctx, s.store, planID)
	if err != nil {
		return 0, err
	}
	locked := 0
	for _, op := range p.Operations {
		c, err := s.store.GetCandidate(ctx, op.CandidateID)
		if err != nil {
			continue
		}
		if err := s.store.AcquireSegmentLock(ctx, c.SegmentID, planID, holder); err != nil {
			return locked, err
		}
		locked++
	}
	return locked, nil
}

func modelNow() time.Time {
	return time.Now().UTC()
}

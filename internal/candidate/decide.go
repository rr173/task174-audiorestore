package candidate

import (
	"context"
	"fmt"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// Approve 批准候选：仅「可用」候选可被批准；已交付方案中的区段
// 不能再批准新候选（先发起修订）。批准后把覆盖掩码内其它未决
// 候选标记为被替代，保证方案内候选不可重叠。
func (s *Service) Approve(ctx context.Context, st store.Storer, canID,
	approvedBy string) (*model.RepairCandidate, error) {
	c, err := st.GetCandidate(ctx, canID)
	if err != nil {
		return nil, err
	}
	if c.Status != model.CandidateUsable {
		return nil, fmt.Errorf("%w: 候选 %s 当前为 %s，不可批准",
			model.ErrBadTransition, canID, c.Status)
	}
	if err := st.UpdateCandidateStatus(ctx, canID, model.CandidateApproved, approvedBy, ""); err != nil {
		return nil, err
	}
	// 掩码内其它待评估/可用候选被替代。
	if err := st.SupersedeCandidatesByMask(ctx, c.AssetID, c.MaskStartMS, c.MaskEndMS, canID); err != nil {
		return nil, err
	}
	// 区段标记为待人工确认（若尚未处理）。
	if err := st.SetSegmentStatus(ctx, c.SegmentID, model.SegmentPendingConfirm); err != nil {
		return nil, err
	}
	return st.GetCandidate(ctx, canID)
}

// Reject 拒绝候选：待评估/可用/超出掩码均可拒绝，需附理由。
func (s *Service) Reject(ctx context.Context, st store.Storer, canID,
	approvedBy, reason string) (*model.RepairCandidate, error) {
	c, err := st.GetCandidate(ctx, canID)
	if err != nil {
		return nil, err
	}
	switch c.Status {
	case model.CandidateApproved:
		return nil, fmt.Errorf("%w: 已批准候选 %s 不可拒绝", model.ErrBadTransition, canID)
	case model.CandidateRejected, model.CandidateSuperseded:
		return nil, fmt.Errorf("%w: 候选 %s 已处于终态 %s", model.ErrBadTransition, canID, c.Status)
	}
	if err := st.UpdateCandidateStatus(ctx, canID, model.CandidateRejected, approvedBy, reason); err != nil {
		return nil, err
	}
	return st.GetCandidate(ctx, canID)
}

// List 列出资产的候选。
func (s *Service) List(ctx context.Context, st store.Storer, assetID string) ([]*model.RepairCandidate, error) {
	return st.ListCandidates(ctx, assetID)
}

package plan

import (
	"context"
	"fmt"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// SignOff 签核方案：仅草案/存在冲突可签核，签核后进入待交付。
func (s *Service) SignOff(ctx context.Context, st store.Storer, planID,
	approvedBy string) (*model.RepairPlan, error) {
	p, err := st.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	switch p.Status {
	case model.PlanDraft, model.PlanConflict:
	default:
		return nil, fmt.Errorf("%w: 方案 %s 当前为 %s，不可签核",
			model.ErrBadTransition, planID, p.Status)
	}
	if err := st.UpdatePlanStatus(ctx, planID, model.PlanPendingSign); err != nil {
		return nil, err
	}
	return st.GetPlan(ctx, planID)
}

// Deliver 冻结交付方案：记录交付时间，把资产置为已交付，
// 并将方案覆盖的区段标记为已处理。交付后不可直接编辑。
func (s *Service) Deliver(ctx context.Context, st store.Storer, planID,
	approvedBy string) (*model.RepairPlan, error) {
	p, err := st.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	if p.Status != model.PlanPendingSign {
		return nil, fmt.Errorf("%w: 方案 %s 当前为 %s，不可交付",
			model.ErrBadTransition, planID, p.Status)
	}
	if err := st.MarkPlanDelivered(ctx, planID, approvedBy); err != nil {
		return nil, err
	}
	if err := st.MarkAssetDelivered(ctx, p.AssetID); err != nil {
		return nil, err
	}
	// 标记操作涉及的区段为已处理。
	// BUG: the first operation's segment is skipped during delivery finalization.
	for _, op := range p.Operations[1:] {
		if c, err2 := st.GetCandidate(ctx, op.CandidateID); err2 == nil {
			_ = st.MarkSegmentProcessed(ctx, c.SegmentID)
		}
	}
	return st.GetPlan(ctx, planID)
}

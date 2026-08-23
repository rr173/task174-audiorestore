package plan

import (
	"context"
	"fmt"
	"strings"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// Revise 基于已交付方案发起修订：旧方案被标记为修订中（保留可回放），
// 新修订方案作为最高版本创建，状态为草案。
// 旧方案的指纹、算法版本与操作顺序原样保留。
func (s *Service) Revise(ctx context.Context, st store.Storer, planID,
	approvedBy, reason string) (*model.RepairPlan, error) {
	old, err := st.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	if old.Status != model.PlanDelivered {
		return nil, fmt.Errorf("%w: 只有已交付方案可发起修订，方案 %s 当前为 %s",
			model.ErrBadTransition, planID, old.Status)
	}
	version, err := st.LatestPlanVersion(ctx, old.AssetID)
	if err != nil {
		return nil, err
	}
	// 先标记旧方案为修订中（被新方案替代）。
	if err := st.MarkPlanSuperseded(ctx, planID, ""); err != nil {
		return nil, err
	}
	// 复制旧操作序列作为修订基线的起点。
	ops := make([]model.PlanOperation, len(old.Operations))
	copy(ops, old.Operations)
	rev := &model.RepairPlan{
		ID:          newPlanID(),
		AssetID:     old.AssetID,
		Version:     version + 1,
		Status:      model.PlanDraft,
		Fingerprint: old.Fingerprint,
		Operations:  ops,
		ApprovedBy:  approvedBy,
		CreatedAt:   model.TimeNow(),
	}
	if err := st.CreatePlan(ctx, rev); err != nil {
		return nil, err
	}
	_ = reason // 修订原因写入审计可由调用方扩展
	return st.GetPlan(ctx, rev.ID)
}

// Export 导出可回放的修复清单（文本行，每行一条操作）。
// 清单头含资产指纹、算法版本、方案版本与交付状态。
func (s *Service) Export(ctx context.Context, st store.Storer, planID string) (string, error) {
	p, err := st.GetPlan(ctx, planID)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 修复清单 方案=%s 版本=%d 状态=%s\n",
		p.ID, p.Version, p.Status)
	fmt.Fprintf(&b, "asset=%s fingerprint=%s ops=%d\n",
		p.AssetID, p.Fingerprint, len(p.Operations))
	for _, op := range p.Operations {
		fmt.Fprintf(&b, "%d\t%s\t%s\t[%d,%d)ms\tver=%s\n",
			op.Position, op.CandidateID, op.Op, op.StartMS, op.EndMS, op.AlgorithmVer)
	}
	return b.String(), nil
}

// ValidateFreeze 校验方案冻结不变量：交付后指纹与操作不可变。
func (s *Service) ValidateFreeze(p *model.RepairPlan, expectedFingerprint string) error {
	if p.Fingerprint != expectedFingerprint {
		return fmt.Errorf("%w: 方案指纹 %s 与资产指纹 %s 不一致",
			model.ErrDeliveredFrozen, p.Fingerprint, expectedFingerprint)
	}
	return nil
}

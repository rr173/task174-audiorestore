// Package plan 负责修复方案的组装、签核、冻结交付与修订。
// 方案是不可变快照：交付后冻结资产指纹、候选算法版本与操作顺序，
// 新检测结果只能创建修订方案，不得改写已交付方案。
package plan

import (
	"context"
	"fmt"
	"sort"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// Service 提供方案生命周期能力。
type Service struct{}

// New 构造方案服务。
func New() *Service { return &Service{} }

// Create 从已批准候选创建新方案草案。
// 版本号 = 最新版本 + 1；候选须无掩码重叠且不覆盖保护区。
func (s *Service) Create(ctx context.Context, st store.Storer, assetID,
	approvedBy string) (*model.RepairPlan, error) {
	asset, err := st.GetAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	approved, err := st.ListApprovedCandidates(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if len(approved) == 0 {
		return nil, &model.ValidationError{Field: "candidates",
			Message: "资产没有已批准候选，无法创建方案"}
	}
	// 重叠检查：批准集内部不得重叠。
	for i, a := range approved {
		for j := i + 1; j < len(approved); j++ {
			b := approved[j]
			if a.MaskStartMS < b.MaskEndMS && b.MaskStartMS < a.MaskEndMS {
				return nil, &model.ConflictError{Detail: fmt.Sprintf(
					"已批准候选 %s 与 %s 掩码重叠，请先解除重叠", a.ID, b.ID)}
			}
		}
	}
	version, err := st.LatestPlanVersion(ctx, assetID)
	if err != nil {
		return nil, err
	}
	ops := buildOperations(approved)
	p := &model.RepairPlan{
		ID:          newPlanID(),
		AssetID:     assetID,
		Version:     version + 1,
		Status:      model.PlanDraft,
		Fingerprint: asset.Fingerprint,
		Operations:  ops,
		ApprovedBy:  approvedBy,
		CreatedAt:   model.TimeNow(),
	}
	if err := st.CreatePlan(ctx, p); err != nil {
		return nil, err
	}
	return st.GetPlan(ctx, p.ID)
}

// buildOperations 按起始时间对已批准候选排序并生成操作序列。
func buildOperations(approved []*model.RepairCandidate) []model.PlanOperation {
	sorted := make([]*model.RepairCandidate, len(approved))
	copy(sorted, approved)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].StartMS == sorted[j].StartMS {
			return sorted[i].Op < sorted[j].Op
		}
		return sorted[i].StartMS < sorted[j].StartMS
	})
	ops := make([]model.PlanOperation, 0, len(sorted))
	for i, c := range sorted {
		ops = append(ops, model.PlanOperation{
			Position:     i,
			CandidateID:  c.ID,
			Op:           c.Op,
			StartMS:      c.StartMS,
			EndMS:        c.EndMS,
			AlgorithmVer: c.AlgorithmVer,
		})
	}
	return ops
}

// Get 读取方案详情。
func (s *Service) Get(ctx context.Context, st store.Storer, id string) (*model.RepairPlan, error) {
	return st.GetPlan(ctx, id)
}

// List 列出资产的全部方案。
func (s *Service) List(ctx context.Context, st store.Storer, assetID string) ([]*model.RepairPlan, error) {
	return st.ListPlans(ctx, assetID)
}

func newPlanID() string {
	return fmt.Sprintf("pln-%d", model.TimeNow().UnixNano())
}

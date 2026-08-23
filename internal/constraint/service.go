// Package constraint 负责修复方案的硬约束校验：
// 掩码不得覆盖保护区、候选不得重叠、响度锚点不得超限、
// 已交付方案不可直接编辑（冻结）。约束失败返回可读领域错误。
package constraint

import (
	"fmt"
	"math"

	"task174-audiorestore/internal/model"
)

// Service 提供约束校验能力。
type Service struct{}

// New 构造约束服务。
func New() *Service { return &Service{} }

// AnchorBudget 描述一个候选对响度锚点的期望影响。
type AnchorBudget struct {
	StartMS  int64   `json:"start_ms"`
	EndMS    int64   `json:"end_ms"`
	BeforeDB float64 `json:"before_db"`
	AfterDB  float64 `json:"after_db"`
}

// CheckOverlap 检查候选集内是否存在掩码重叠（重叠即冲突）。
// 已批准候选为锚点，新增候选不可与其重叠。
func (s *Service) CheckOverlap(existing []*model.RepairCandidate,
	incoming *model.RepairCandidate) error {
	for _, e := range existing {
		if e.ID == incoming.ID {
			continue
		}
		if overlap(e.MaskStartMS, e.MaskEndMS, incoming.MaskStartMS, incoming.MaskEndMS) {
			return &model.ConflictError{
				Detail: fmt.Sprintf("候选 %s 掩码 [%d,%d) 与 %s [%d,%d) 重叠",
					incoming.ID, incoming.MaskStartMS, incoming.MaskEndMS,
					e.ID, e.MaskStartMS, e.MaskEndMS)}
		}
	}
	return nil
}

// CheckProtected 校验候选掩码是否覆盖保护区。
func (s *Service) CheckProtected(prot []*model.ProtectedRegion,
	incoming *model.RepairCandidate) error {
	for _, p := range prot {
		if overlap(incoming.MaskStartMS, incoming.MaskEndMS, p.StartMS, p.EndMS) {
			return &ProtectedRegionError{
				Region:  p.Label,
				MaskS:   incoming.MaskStartMS,
				MaskE:   incoming.MaskEndMS,
			}
		}
	}
	return nil
}

// CheckAnchor 校验候选响度变化不超过锚点容差。
func (s *Service) CheckAnchor(incoming *model.RepairCandidate, toleranceDB float64) error {
	if incoming.Op == model.OpKeepOriginal {
		return nil // 保留原样不改变响度
	}
	if math.Abs(incoming.LoudnessDB-incoming.AnchorDB) > toleranceDB {
		return &AnchorError{
			AnchorDB: incoming.AnchorDB,
			Loudness: incoming.LoudnessDB,
			Tolerance: toleranceDB,
		}
	}
	return nil
}

// CheckBoundary 校验候选区间越出资产时长。
func (s *Service) CheckBoundary(asset *model.AudioAsset, incoming *model.RepairCandidate) error {
	if incoming.EndMS > asset.DurationMS || incoming.StartMS < 0 {
		return fmt.Errorf("%w: 候选 [%d,%d)ms 越出资产 %s 时长 %dms",
			model.ErrOutOfBoundary, incoming.StartMS, incoming.EndMS, asset.ID, asset.DurationMS)
	}
	return nil
}

func overlap(a1, a2, b1, b2 int64) bool {
	return a1 < b2 && b1 < a2
}

// ProtectedRegionError 携带保护区冲突细节。
type ProtectedRegionError struct {
	Region string
	MaskS  int64
	MaskE  int64
}

func (e *ProtectedRegionError) Error() string {
	return fmt.Sprintf("%s: 候选掩码 [%d,%d) 覆盖保护区 %q",
		model.ErrProtectedRegion, e.MaskS, e.MaskE, e.Region)
}
func (e *ProtectedRegionError) Unwrap() error { return model.ErrProtectedRegion }

// AnchorError 携带锚点超限细节。
type AnchorError struct {
	AnchorDB float64
	Loudness float64
	Tolerance float64
}

func (e *AnchorError) Error() string {
	return fmt.Sprintf("%s: 候选响度 %.1fdB 相对锚点 %.1fdB 变化 %.1fdB 超过容差 %.1fdB",
		model.ErrAnchorOutOfRange, e.Loudness, e.AnchorDB,
		math.Abs(e.Loudness-e.AnchorDB), e.Tolerance)
}
func (e *AnchorError) Unwrap() error { return model.ErrAnchorOutOfRange }

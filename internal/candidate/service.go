// Package candidate 负责生成可解释的局部修复候选、计算其影响掩码，
// 并评估候选是否越界、落入保护区或改变响度锚点超限。
// 候选是修复方案的原子构件：方案只引用被批准的候选。
package candidate

import (
	"context"
	"fmt"
	"math"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// 算法版本：候选冻结时记录，升级后旧候选保留可追溯性。
const AlgorithmVersion = "restore-2026.08"

// AnchorToleranceDB 是批准候选允许的响度锚点变化上限（分贝）。
const AnchorToleranceDB = 2.0

// MaskExpansionMS 是候选操作影响掩码相对区段的扩展量。
const MaskExpansionMS = 15

// Service 生成并评估修复候选。
type Service struct{}

// New 构造候选服务。
func New() *Service { return &Service{} }

// GenerateForSegment 对单个区段生成全部候选操作：
// 去爆音（瑕疵为爆音时）、插值（掉带）、降噪（窄带噪声）、保留原样。
func (s *Service) GenerateForSegment(ctx context.Context, st store.Storer,
	assetID, segID string) ([]*model.RepairCandidate, error) {
	seg, err := st.GetSegment(ctx, assetID, segID)
	if err != nil {
		return nil, err
	}
	flaws, err := st.GetSegmentFlaws(ctx, segID)
	if err != nil {
		return nil, err
	}
	if len(flaws) == 0 {
		// 无瑕疵区段只生成「保留原样」候选。
		return s.emit(ctx, st, seg, model.OpKeepOriginal, seg.StartMS, seg.EndMS)
	}
	out := []*model.RepairCandidate{}
	kinds := map[model.FlawKind]bool{}
	for _, f := range flaws {
		kinds[f.Kind] = true
	}
	// 依据瑕疵类型决定可用的修复操作。
	if kinds[model.FlawPop] {
		c, err := s.emit(ctx, st, seg, model.OpDeclick, seg.StartMS, seg.EndMS)
		if err != nil {
			return nil, err
		}
		out = append(out, c...)
	}
	if kinds[model.FlawDropout] {
		c, err := s.emit(ctx, st, seg, model.OpInterpolate, seg.StartMS, seg.EndMS)
		if err != nil {
			return nil, err
		}
		out = append(out, c...)
	}
	if kinds[model.FlawNarrowbandNoise] {
		c, err := s.emit(ctx, st, seg, model.OpDenoise, seg.StartMS, seg.EndMS)
		if err != nil {
			return nil, err
		}
		out = append(out, c...)
	}
	// 始终提供保留原样作为对照。
	keep, err := s.emit(ctx, st, seg, model.OpKeepOriginal, seg.StartMS, seg.EndMS)
	if err != nil {
		return nil, err
	}
	out = append(out, keep...)
	return out, nil
}

// emit 构造候选并持久化，返回新候选切片。
// 响度锚点取区段 RMS（正常响度参考）；修复操作的目标响度
// 依操作类型微调但保持在容差内，锚点检查主要用于拦截
// 会显著抬升响度的激进候选。
func (s *Service) emit(ctx context.Context, st store.Storer, seg *model.Segment,
	op model.RepairOp, startMS, endMS int64) ([]*model.RepairCandidate, error) {
	asset, err := st.GetAsset(ctx, seg.AssetID)
	if err != nil {
		return nil, err
	}
	c := &model.RepairCandidate{
		ID:           newCanID(),
		AssetID:      seg.AssetID,
		SegmentID:    seg.ID,
		Op:           op,
		StartMS:      startMS,
		EndMS:        endMS,
		MaskStartMS:  startMS - MaskExpansionMS,
		MaskEndMS:    endMS + MaskExpansionMS,
		AnchorDB:     seg.RMSDB,
		LoudnessDB:   targetLoudness(op, seg.RMSDB),
		AlgorithmVer: AlgorithmVersion,
		Status:       model.CandidatePending,
		CreatedAt:    model.TimeNow(),
		UpdatedAt:    model.TimeNow(),
	}
	// 影响掩码不得越界：起点不早于 0，终点不晚于资产时长，
	// 超出资产尾部的范围必须被裁剪到时长之内。
	if c.MaskStartMS < 0 {
		c.MaskStartMS = 0
	}
	if c.MaskEndMS > asset.DurationMS {
		c.MaskEndMS = asset.DurationMS
	}
	if err := st.InsertCandidate(ctx, c); err != nil {
		return nil, err
	}
	return []*model.RepairCandidate{c}, nil
}

// targetLoudness 估算修复操作后的目标响度。
func targetLoudness(op model.RepairOp, rmsDB float64) float64 {
	switch op {
	case model.OpDenoise:
		return rmsDB - 0.5 // 降噪略微压低整体响度
	case model.OpDeclick:
		return rmsDB + 0.2 // 去除冲击后有效响度略升
	default:
		return rmsDB // 插值与保留原样不改变响度
	}
}

// Evaluate 评估候选是否可用：掩码不得覆盖保护区，锚点变化不得超限。
// 通过则置为「可用」，否则置为「超出掩码」。
func (s *Service) Evaluate(ctx context.Context, st store.Storer, c *model.RepairCandidate) error {
	if c.Status != model.CandidatePending && c.Status != model.CandidateUsable {
		return nil // 已决候选不再重评
	}
	// 保护区检查：任何重叠即拒绝。
	prot, err := st.OverlappingProtectedRegion(ctx, c.AssetID, c.MaskStartMS, c.MaskEndMS)
	if err != nil {
		return err
	}
	if prot != nil {
		return st.UpdateCandidateStatus(ctx, c.ID, model.CandidateOverMask, "", "")
	}
	// 响度锚点检查：去爆音/降噪不得把锚点拉高超过容差。
	if (c.Op == model.OpDeclick || c.Op == model.OpDenoise) &&
		math.Abs(c.LoudnessDB-c.AnchorDB) > AnchorToleranceDB {
		return st.UpdateCandidateStatus(ctx, c.ID, model.CandidateOverMask, "", "")
	}
	return st.UpdateCandidateStatus(ctx, c.ID, model.CandidateUsable, "", "")
}

// Generate 批量生成并评估候选，返回本次新增的候选。
func (s *Service) Generate(ctx context.Context, st store.Storer,
	assetID string, segIDs []string) ([]*model.RepairCandidate, error) {
	out := []*model.RepairCandidate{}
	for _, segID := range segIDs {
		created, err := s.GenerateForSegment(ctx, st, assetID, segID)
		if err != nil {
			return nil, err
		}
		for _, c := range created {
			if err := s.Evaluate(ctx, st, c); err != nil {
				return nil, err
			}
		}
		out = append(out, created...)
	}
	return out, nil
}

// ReEvaluateForAsset 对资产的全部待评估/可用候选重新评估。
// 适用于保护区新增等约束变化后的重算：覆盖保护区的候选被标记为
// 超出掩码，其余保持可用。已决候选（批准/拒绝/替代）不受影响。
func (s *Service) ReEvaluateForAsset(ctx context.Context, st store.Storer,
	assetID string) (int, error) {
	cands, err := st.ListCandidates(ctx, assetID)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, c := range cands {
		if c.Status != model.CandidatePending && c.Status != model.CandidateUsable {
			continue
		}
		before := c.Status
		if err := s.Evaluate(ctx, st, c); err != nil {
			return changed, err
		}
		after, err := st.GetCandidate(ctx, c.ID)
		if err != nil {
			return changed, err
		}
		if after.Status != before {
			changed++
		}
	}
	return changed, nil
}

func newCanID() string {
	return fmt.Sprintf("can-%d", model.TimeNow().UnixNano())
}

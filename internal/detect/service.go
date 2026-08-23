// Package detect 负责瑕疵证据的归档与区段标注。
// 检测器产生三类证据：爆音（瞬时冲击）、磁带掉带（静默缺口）、
// 窄带噪声（固定频率持续干扰）。证据不可变，只可追加。
package detect

import (
	"context"
	"fmt"
	"math"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// DetectorVersion 记录当前检测算法版本，方案冻结时写入候选。
const DetectorVersion = "detect-2026.08"

// Service 归档瑕疵证据并维护区段状态。
type Service struct{}

// New 构造检测服务。
func New() *Service { return &Service{} }

// Record 写入一条瑕疵证据，并把所在区段标记为存在瑕疵。
// 证据必须落在资产时长内且引用真实区段。
func (s *Service) Record(ctx context.Context, st store.Storer, assetID string,
	in model.FlawInput) (*model.Flaw, error) {
	// NaN 与任何数比较均返回 false，会绕过下方的范围校验，必须在比较前显式拒绝，
	// 否则非法置信度会被静默接受并写入瑕疵证据。
	if math.IsNaN(in.Confidence) {
		return nil, &model.ValidationError{Field: "confidence", Message: "置信度不能为 NaN"}
	}
	if in.Confidence < 0 || in.Confidence > 1 {
		return nil, &model.ValidationError{Field: "confidence", Message: "置信度须在 [0,1]"}
	}
	seg, err := st.GetSegment(ctx, assetID, in.SegmentID)
	if err != nil {
		return nil, err
	}
	if in.StartMS < 0 || in.EndMS <= in.StartMS {
		return nil, &model.ValidationError{Field: "start_ms/end_ms", Message: "瑕疵时间非法"}
	}
	if in.EndMS > seg.EndMS {
		return nil, &model.ValidationError{Field: "end_ms", Message: "瑕疵越出区段边界"}
	}
	f := &model.Flaw{
		ID:          newFlawID(),
		AssetID:     assetID,
		SegmentID:   in.SegmentID,
		Kind:        in.Kind,
		StartMS:     in.StartMS,
		EndMS:       in.EndMS,
		Confidence:  in.Confidence,
		DetectorVer: DetectorVersion,
		CreatedAt:   model.TimeNow(),
	}
	if err := st.InsertFlaw(ctx, f); err != nil {
		return nil, err
	}
	if seg.Status != model.SegmentProcessed {
		if err := st.MarkSegmentFlawed(ctx, in.SegmentID); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// List 列出资产的瑕疵证据。
func (s *Service) List(ctx context.Context, st store.Storer, assetID string) ([]*model.Flaw, error) {
	return st.ListFlaws(ctx, assetID)
}

// Classify 依据频谱摘要推断瑕疵类型（供示例与测试复用）。
func Classify(peakDB, rmsDB float64, widthMS int64) model.FlawKind {
	switch {
	case peakDB-rmsDB > 24 && widthMS < 40:
		return model.FlawPop
	case peakDB < -60 && widthMS >= 60:
		return model.FlawDropout
	case rmsDB > -30 && math.Abs(peakDB-rmsDB) < 6 && widthMS >= 200:
		return model.FlawNarrowbandNoise
	default:
		return model.FlawDropout
	}
}

func newFlawID() string {
	return fmt.Sprintf("flw-%d", model.TimeNow().UnixNano())
}

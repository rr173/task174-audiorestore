package detect

import (
	"context"
	"fmt"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// IngestSegment 幂等写入一条区段摘要：同资产同边界只保留首次记录。
// 重复上传同一摘要不会生成第二个候选——建表时以 UNIQUE 约束保证。
func (s *Service) IngestSegment(ctx context.Context, st store.Storer,
	assetID string, in model.SegmentSummary) (*model.Segment, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	asset, err := st.GetAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if in.EndMS > asset.DurationMS {
		return nil, &model.ValidationError{Field: "end_ms",
			Message: fmt.Sprintf("区段终点 %dms 越出资产时长 %dms", in.EndMS, asset.DurationMS)}
	}
	sg := &model.Segment{
		ID:        newSegID(),
		AssetID:   assetID,
		StartMS:   in.StartMS,
		EndMS:     in.EndMS,
		PeakDB:    in.PeakDB,
		RMSDB:     in.RMSDB,
		Status:    model.SegmentUndetected,
		CreatedAt: model.TimeNow(),
	}
	if err := st.InsertSegment(ctx, sg); err != nil {
		return nil, err
	}
	return sg, nil
}

// ListSegments 列出资产的全部区段。
func (s *Service) ListSegments(ctx context.Context, st store.Storer,
	assetID string) ([]*model.Segment, error) {
	return st.ListSegments(ctx, assetID)
}

func newSegID() string {
	return fmt.Sprintf("seg-%d", model.TimeNow().UnixNano())
}

package store

import (
	"context"
	"path/filepath"
	"testing"

	"task174-audiorestore/internal/model"
)

// TestInsertSegmentStableID 锁定区段身份稳定性：相同音频资产的同一时间
// 区段重复上传时必须返回首次写入的区段 ID 与首次创建时间，不能因为
// 重复写入生成新的身份。引用旧 ID 的瑕疵证据、候选与方案操作不应
// 因重写而孤立。
func TestInsertSegmentStableID(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "seg.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()
	ctx := context.Background()

	// 建一个资产以满足区段外键。
	a := &model.AudioAsset{
		ID: "ast-stable", Title: "stable",
		Fingerprint: "stable-fingerprint-0123456789abcdef",
		DurationMS: 60_000, SampleRate: 48_000,
		Status: model.AssetPending,
	}
	if err := s.CreateAsset(ctx, a); err != nil {
		t.Fatalf("创建资产失败：%v", err)
	}

	first := &model.Segment{
		ID: "seg-first", AssetID: a.ID,
		StartMS: 0, EndMS: 10_000, PeakDB: -8, RMSDB: -35,
		Status: model.SegmentUndetected,
	}
	if err := s.InsertSegment(ctx, first); err != nil {
		t.Fatalf("首次写入失败：%v", err)
	}
	firstID := first.ID
	firstPeak := first.PeakDB
	firstCreated := first.CreatedAt

	// 重复上传同一资产同一时间区段（即便摘要数值略变），身份必须稳定。
	second := &model.Segment{
		ID: "seg-dup", AssetID: a.ID,
		StartMS: 0, EndMS: 10_000, PeakDB: -6, RMSDB: -30,
		Status: model.SegmentUndetected,
	}
	if err := s.InsertSegment(ctx, second); err != nil {
		t.Fatalf("重复写入失败：%v", err)
	}
	if second.ID != firstID {
		t.Fatalf("重复上传生成新身份：first=%s second=%s", firstID, second.ID)
	}
	if second.CreatedAt != firstCreated {
		t.Fatalf("重复上传刷新创建时间：first=%s second=%s",
			firstCreated, second.CreatedAt)
	}
	// 首次写入的频谱摘要不被覆盖。
	if second.PeakDB != firstPeak {
		t.Fatalf("首次摘要被覆盖：first=%v second=%v", firstPeak, second.PeakDB)
	}

	// 旧身份仍可直接读取，引用未孤立。
	got, err := s.GetSegment(ctx, a.ID, firstID)
	if err != nil {
		t.Fatalf("引用稳定区段 ID 读取失败：%v", err)
	}
	if got.ID != firstID {
		t.Fatalf("GetSegment 返回身份不一致：%s", got.ID)
	}

	// 区段表中只能有一条记录。
	segs, err := s.ListSegments(ctx, a.ID)
	if err != nil {
		t.Fatalf("列出区段失败：%v", err)
	}
	if len(segs) != 1 {
		t.Fatalf("期望 1 条区段，得到 %d", len(segs))
	}
}

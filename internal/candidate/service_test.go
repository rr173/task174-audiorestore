package candidate

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// TestMaskClippedToAssetDuration 验证修复候选的影响掩码不得超出音频资产时长：
// 当区段靠近资产尾部时，掩码终点必须被裁剪到资产时长之内，
// 而不是无限制地向后扩展。
func TestMaskClippedToAssetDuration(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	ctx := context.Background()

	const durationMS = 10_000
	asset := &model.AudioAsset{
		ID:          "ast-tail",
		Title:       "tail-segment",
		Fingerprint: "0123456789abcdef-tail",
		DurationMS:  durationMS,
		SampleRate:  48_000,
		Status:      model.AssetPending,
	}
	if err := st.CreateAsset(ctx, asset); err != nil {
		t.Fatalf("create asset: %v", err)
	}
	// 区段紧贴资产尾部：[9000, 10000)，掩码本应扩展到 10015ms，
	// 超出资产时长 1000ms，必须被裁剪回 10000ms。
	seg := &model.Segment{
		ID:      "seg-tail",
		AssetID: asset.ID,
		StartMS: 9_000,
		EndMS:   10_000,
		PeakDB:  -8,
		RMSDB:   -35,
	}
	if err := st.InsertSegment(ctx, seg); err != nil {
		t.Fatalf("insert segment: %v", err)
	}
	svc := New()
	cands, err := svc.GenerateForSegment(ctx, st, asset.ID, seg.ID)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(cands) == 0 {
		t.Fatal("未生成候选")
	}
	for _, c := range cands {
		if c.MaskEndMS > durationMS {
			t.Fatalf("掩码终点 %dms 越出资产时长 %dms（未裁剪资产尾部）",
				c.MaskEndMS, durationMS)
		}
		if c.MaskEndMS != durationMS {
			t.Fatalf("紧贴资产尾部的候选掩码终点应为 %dms，实际 %dms",
				durationMS, c.MaskEndMS)
		}
		if c.MaskStartMS < 0 {
			t.Fatalf("掩码起点 %dms 早于 0", c.MaskStartMS)
		}
	}
}

// TestMaskNotClippedWhenWithinBounds 验证区段远离资产尾部时，
// 掩码按扩展量正常计算，不被错误裁剪。
func TestMaskNotClippedWhenWithinBounds(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	ctx := context.Background()

	const durationMS = 60_000
	asset := &model.AudioAsset{
		ID:          "ast-mid",
		Title:       "mid-segment",
		Fingerprint: "0123456789abcdef-mid",
		DurationMS:  durationMS,
		SampleRate:  48_000,
		Status:      model.AssetPending,
	}
	if err := st.CreateAsset(ctx, asset); err != nil {
		t.Fatalf("create asset: %v", err)
	}
	seg := &model.Segment{
		ID:      "seg-mid",
		AssetID: asset.ID,
		StartMS: 1_000,
		EndMS:   5_000,
		PeakDB:  -8,
		RMSDB:   -35,
	}
	if err := st.InsertSegment(ctx, seg); err != nil {
		t.Fatalf("insert segment: %v", err)
	}
	svc := New()
	cands, err := svc.GenerateForSegment(ctx, st, asset.ID, seg.ID)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, c := range cands {
		wantEnd := seg.EndMS + MaskExpansionMS
		if c.MaskEndMS != wantEnd {
			t.Fatalf("界内候选掩码终点应为 %dms，实际 %dms", wantEnd, c.MaskEndMS)
		}
		wantStart := seg.StartMS - MaskExpansionMS
		if c.MaskStartMS != wantStart {
			t.Fatalf("界内候选掩码起点应为 %dms，实际 %dms", wantStart, c.MaskStartMS)
		}
	}
}

// TestMaskClippedAtAssetHead 验证区段贴近资产起点时，
// 掩码起点被裁剪到 0（不早于资产起点）。
func TestMaskClippedAtAssetHead(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	ctx := context.Background()

	const durationMS = 10_000
	asset := &model.AudioAsset{
		ID:          "ast-head",
		Title:       "head-segment",
		Fingerprint: "0123456789abcdef-head",
		DurationMS:  durationMS,
		SampleRate:  48_000,
		Status:      model.AssetPending,
	}
	if err := st.CreateAsset(ctx, asset); err != nil {
		t.Fatalf("create asset: %v", err)
	}
	// 区段紧贴资产起点：[0, 500)，掩码起点本应为 -15ms，须裁剪到 0。
	seg := &model.Segment{
		ID:      "seg-head",
		AssetID: asset.ID,
		StartMS: 0,
		EndMS:   500,
		PeakDB:  -8,
		RMSDB:   -35,
	}
	if err := st.InsertSegment(ctx, seg); err != nil {
		t.Fatalf("insert segment: %v", err)
	}
	svc := New()
	cands, err := svc.GenerateForSegment(ctx, st, asset.ID, seg.ID)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, c := range cands {
		if c.MaskStartMS != 0 {
			t.Fatalf("紧贴资产起点的候选掩码起点应为 0ms，实际 %dms", c.MaskStartMS)
		}
		if c.MaskEndMS > durationMS {
			t.Fatalf("掩码终点 %dms 越出资产时长 %dms", c.MaskEndMS, durationMS)
		}
	}
}

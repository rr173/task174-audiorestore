package constraint

import (
	"testing"

	"task174-audiorestore/internal/model"
)

func TestCheckOverlapDetectsCollision(t *testing.T) {
	existing := []*model.RepairCandidate{
		{ID: "a", MaskStartMS: 1000, MaskEndMS: 2000},
	}
	incoming := &model.RepairCandidate{ID: "b", MaskStartMS: 1500, MaskEndMS: 2500}
	svc := New()
	if err := svc.CheckOverlap(existing, incoming); err == nil {
		t.Fatal("重叠候选应报冲突")
	}
	ok := &model.RepairCandidate{ID: "c", MaskStartMS: 2000, MaskEndMS: 3000}
	if err := svc.CheckOverlap(existing, ok); err != nil {
		t.Fatalf("相邻不重叠候选不应冲突：%v", err)
	}
}

func TestCheckProtected(t *testing.T) {
	prot := []*model.ProtectedRegion{
		{Label: "人声", StartMS: 500, EndMS: 800},
	}
	incoming := &model.RepairCandidate{ID: "x", MaskStartMS: 600, MaskEndMS: 900}
	if err := New().CheckProtected(prot, incoming); err == nil {
		t.Fatal("覆盖保护区应被拒绝")
	}
	outside := &model.RepairCandidate{ID: "y", MaskStartMS: 100, MaskEndMS: 400}
	if err := New().CheckProtected(prot, outside); err != nil {
		t.Fatalf("不覆盖保护区不应被拒绝：%v", err)
	}
}

func TestCheckAnchor(t *testing.T) {
	keep := &model.RepairCandidate{Op: model.OpKeepOriginal, AnchorDB: -20, LoudnessDB: -19}
	if err := New().CheckAnchor(keep, 2.0); err != nil {
		t.Fatalf("保留原样不应触发锚点校验：%v", err)
	}
	boost := &model.RepairCandidate{Op: model.OpDenoise, AnchorDB: -30, LoudnessDB: -24}
	if err := New().CheckAnchor(boost, 2.0); err == nil {
		t.Fatal("响度抬升超过容差应被拒绝")
	}
}

func TestCheckBoundary(t *testing.T) {
	asset := &model.AudioAsset{ID: "a1", DurationMS: 30_000}
	ok := &model.RepairCandidate{StartMS: 0, EndMS: 29_000}
	if err := New().CheckBoundary(asset, ok); err != nil {
		t.Fatalf("界内候选不应越界：%v", err)
	}
	bad := &model.RepairCandidate{StartMS: 25_000, EndMS: 35_000}
	if err := New().CheckBoundary(asset, bad); err == nil {
		t.Fatal("越界候选应报错")
	}
}

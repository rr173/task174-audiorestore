package demo

import (
	"context"
	"path/filepath"
	"testing"

	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

// TestSeedEndToEnd 验证端到端场景：登记资产→区段→瑕疵→候选→
// 批准→建方案→签核→交付→修订→回放校验全链路通过。
func TestSeedEndToEnd(t *testing.T) {
	db := filepath.Join(t.TempDir(), "demo.db")
	s, err := store.Open(db)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()
	svc := service.New(s)
	res, err := Seed(context.Background(), svc)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if !res.Passed {
		t.Fatalf("demo 未通过")
	}
	if res.ApprovedCount < 2 {
		t.Fatalf("批准候选过少：%d", res.ApprovedCount)
	}
	if res.RevisedPlanID == "" {
		t.Fatalf("修订方案未创建")
	}
	// 重启恢复：关闭重开同一 DB，资产与方案应立即可查。
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := store.Open(db)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	svc2 := service.New(s2)
	asset, err := svc2.GetAsset(context.Background(), res.AssetID)
	if err != nil {
		t.Fatalf("重启后资产不可查：%v", err)
	}
	if asset.Status == "" {
		t.Fatal("重启后资产状态为空")
	}
	plan, err := svc2.GetPlan(context.Background(), res.PlanID)
	if err != nil {
		t.Fatalf("重启后方案不可查：%v", err)
	}
	if len(plan.Operations) == 0 {
		t.Fatal("重启后方案操作序列为空")
	}
}

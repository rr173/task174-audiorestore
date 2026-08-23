package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/store"
)

// seedStalePlan 建立一个引用了不存在候选的回放清单，
// 用于复现「清单引用失效候选」的崩溃场景：方案存在但候选已删。
func seedStalePlan(t *testing.T, s *store.Store) string {
	t.Helper()
	ctx := context.Background()
	asset := &model.AudioAsset{
		ID:          "ast-stale",
		Title:       "stale-replay",
		Fingerprint: "0123456789abcdef-stale",
		DurationMS:   60_000,
		SampleRate:   48_000,
		Status:       model.AssetReviewable,
	}
	if err := s.CreateAsset(ctx, asset); err != nil {
		t.Fatalf("create asset: %v", err)
	}
	// 操作引用的候选 can-missing 从未写入，回放校验时必然取不到。
	p := &model.RepairPlan{
		ID:          "pln-stale",
		AssetID:     asset.ID,
		Version:     1,
		Status:      model.PlanDelivered,
		Fingerprint: asset.Fingerprint,
		Operations: []model.PlanOperation{{
			Position:     0,
			CandidateID:  "can-missing",
			Op:           model.OpDeclick,
			StartMS:      0,
			EndMS:        10_000,
			AlgorithmVer: "restore-2026.08",
		}},
		ApprovedBy: "demo",
	}
	if err := s.CreatePlan(ctx, p); err != nil {
		t.Fatalf("create stale plan: %v", err)
	}
	return p.ID
}

// TestValidateReplayRejectsStaleCandidateReference 断言回放清单引用
// 不存在的候选时返回明确的失效引用错误，且不触发空指针崩溃。
func TestValidateReplayRejectsStaleCandidateReference(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "replay.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()
	svc := New(s)
	planID := seedStalePlan(t, s)

	st, err := svc.ValidateReplay(context.Background(), planID)
	if err == nil {
		t.Fatalf("引用失效候选应报错，得到 %+v", st)
	}
	if !errors.Is(err, model.ErrStaleReference) {
		t.Fatalf("期望失效引用错误（ErrStaleReference），得到 %v", err)
	}
	if !strings.Contains(err.Error(), "can-missing") {
		t.Fatalf("错误应指明缺失的候选标识，得到 %v", err)
	}
}

// TestGetCandidateMissingReturnsNotFound 断言存储层不再把缺失候选
// 当作空成功返回，而是给出明确的资源不存在错误。
func TestGetCandidateMissingReturnsNotFound(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()
	c, err := s.GetCandidate(context.Background(), "does-not-exist")
	if err == nil {
		t.Fatalf("缺失候选应返回错误，得到候选 %+v", c)
	}
	if !model.IsNotFound(err) {
		t.Fatalf("期望资源不存在错误，得到 %v", err)
	}
	if c != nil {
		t.Fatalf("缺失候选应返回 nil 指针，得到 %+v", c)
	}
}

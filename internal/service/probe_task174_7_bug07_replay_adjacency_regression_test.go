package service_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestReplayAcceptsAdjacentOperations(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "replay", Fingerprint: "replay1234567890", DurationMS: 1000, SampleRate: 48000}); if err != nil { t.Fatal(err) }
	p := &model.RepairPlan{ID: "plan-replay", AssetID: asset.ID, Version: 1, Status: model.PlanDelivered, Fingerprint: asset.Fingerprint, Operations: []model.PlanOperation{{Position: 0, CandidateID: "a", Op: model.OpKeepOriginal, StartMS: 0, EndMS: 100}, {Position: 1, CandidateID: "b", Op: model.OpKeepOriginal, StartMS: 100, EndMS: 200}}}
	if err := db.CreatePlan(ctx, p); err != nil { t.Fatal(err) }
	status, err := svc.ValidateReplay(ctx, p.ID)
	if err != nil { t.Fatal(err) }
	if !status.NonOverlap { t.Fatal("adjacent operations incorrectly reported as overlapping") }
}

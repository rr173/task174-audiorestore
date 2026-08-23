package service_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestReplayRejectsMissingCandidateReference(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "missing-candidate", Fingerprint: "missing123456789", DurationMS: 1000, SampleRate: 48000}); if err != nil { t.Fatal(err) }
	p := &model.RepairPlan{ID: "plan-missing", AssetID: asset.ID, Version: 1, Status: model.PlanDelivered, Fingerprint: asset.Fingerprint, Operations: []model.PlanOperation{{Position: 0, CandidateID: "does-not-exist", Op: model.OpKeepOriginal, StartMS: 0, EndMS: 100}}}
	if err := db.CreatePlan(ctx, p); err != nil { t.Fatal(err) }
	if _, err := svc.ValidateReplay(ctx, p.ID); err == nil { t.Fatal("missing candidate reference was accepted") }
}

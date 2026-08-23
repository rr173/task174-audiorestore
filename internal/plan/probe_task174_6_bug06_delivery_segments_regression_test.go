package plan_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestDeliveryMarksEveryOperationSegmentProcessed(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "deliver", Fingerprint: "deliver123456789", DurationMS: 1000, SampleRate: 48000}); if err != nil { t.Fatal(err) }
	seg1, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 0, EndMS: 100, PeakDB: -10, RMSDB: -20}); if err != nil { t.Fatal(err) }
	seg2, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 200, EndMS: 300, PeakDB: -10, RMSDB: -20}); if err != nil { t.Fatal(err) }
	for _, c := range []*model.RepairCandidate{
		{ID: "can-deliver-a", AssetID: asset.ID, SegmentID: seg1.ID, Op: model.OpKeepOriginal, StartMS: 0, EndMS: 100, MaskStartMS: 0, MaskEndMS: 100, AnchorDB: -20, LoudnessDB: -20, AlgorithmVer: "test", Status: model.CandidateApproved},
		{ID: "can-deliver-b", AssetID: asset.ID, SegmentID: seg2.ID, Op: model.OpKeepOriginal, StartMS: 200, EndMS: 300, MaskStartMS: 200, MaskEndMS: 300, AnchorDB: -20, LoudnessDB: -20, AlgorithmVer: "test", Status: model.CandidateApproved},
	} { if err := db.InsertCandidate(ctx, c); err != nil { t.Fatal(err) } }
	p := &model.RepairPlan{ID: "plan-deliver", AssetID: asset.ID, Version: 1, Status: model.PlanPendingSign, Fingerprint: asset.Fingerprint, Operations: []model.PlanOperation{{Position: 0, CandidateID: "can-deliver-a", Op: model.OpKeepOriginal, StartMS: 0, EndMS: 100}, {Position: 1, CandidateID: "can-deliver-b", Op: model.OpKeepOriginal, StartMS: 200, EndMS: 300}}}
	if err := db.CreatePlan(ctx, p); err != nil { t.Fatal(err) }
	if _, err := svc.DeliverPlan(ctx, p.ID, "tester"); err != nil { t.Fatal(err) }
	got1, err := db.GetSegment(ctx, asset.ID, seg1.ID); if err != nil { t.Fatal(err) }
	got2, err := db.GetSegment(ctx, asset.ID, seg2.ID); if err != nil { t.Fatal(err) }
	if got1.Status != model.SegmentProcessed || got2.Status != model.SegmentProcessed { t.Fatalf("statuses=%s,%s", got1.Status, got2.Status) }
}

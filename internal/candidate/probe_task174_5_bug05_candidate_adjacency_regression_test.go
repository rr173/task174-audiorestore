package candidate_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestApprovingCandidateDoesNotSupersedeAdjacentMask(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "adjacent", Fingerprint: "adjacent12345678", DurationMS: 1000, SampleRate: 48000})
	if err != nil { t.Fatal(err) }
	seg1, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 0, EndMS: 100, PeakDB: -10, RMSDB: -20}); if err != nil { t.Fatal(err) }
	seg2, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 100, EndMS: 200, PeakDB: -10, RMSDB: -20}); if err != nil { t.Fatal(err) }
	for _, c := range []*model.RepairCandidate{
		{ID: "can-a", AssetID: asset.ID, SegmentID: seg1.ID, Op: model.OpKeepOriginal, StartMS: 0, EndMS: 100, MaskStartMS: 0, MaskEndMS: 100, AnchorDB: -20, LoudnessDB: -20, AlgorithmVer: "test", Status: model.CandidateUsable},
		{ID: "can-b", AssetID: asset.ID, SegmentID: seg2.ID, Op: model.OpKeepOriginal, StartMS: 100, EndMS: 200, MaskStartMS: 100, MaskEndMS: 200, AnchorDB: -20, LoudnessDB: -20, AlgorithmVer: "test", Status: model.CandidateUsable},
	} { if err := db.InsertCandidate(ctx, c); err != nil { t.Fatal(err) } }
	if _, err := svc.ApproveCandidate(ctx, "can-a", "tester"); err != nil { t.Fatal(err) }
	second, err := db.GetCandidate(ctx, "can-b"); if err != nil { t.Fatal(err) }
	if second.Status != model.CandidateUsable { t.Fatalf("adjacent candidate status=%s", second.Status) }
}

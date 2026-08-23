package candidate_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestCandidateMaskNeverExceedsAssetDuration(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "mask", Fingerprint: "mask123456789012", DurationMS: 1000, SampleRate: 48000})
	if err != nil { t.Fatal(err) }
	seg, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 900, EndMS: 1000, PeakDB: -20, RMSDB: -30})
	if err != nil { t.Fatal(err) }
	cands, err := svc.GenerateCandidates(ctx, asset.ID, []string{seg.ID})
	if err != nil { t.Fatal(err) }
	for _, c := range cands {
		if c.MaskEndMS > asset.DurationMS { t.Fatalf("candidate %s mask end=%d duration=%d", c.ID, c.MaskEndMS, asset.DurationMS) }
	}
}

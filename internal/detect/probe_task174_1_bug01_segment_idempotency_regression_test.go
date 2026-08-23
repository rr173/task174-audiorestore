package detect_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/detect"
	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestDuplicateSegmentUploadKeepsStableIdentity(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "idempotent", Fingerprint: "1234567890abcdef", DurationMS: 1000, SampleRate: 48000})
	if err != nil { t.Fatal(err) }
	first, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 100, EndMS: 300, PeakDB: -2, RMSDB: -20})
	if err != nil { t.Fatal(err) }
	second, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 100, EndMS: 300, PeakDB: -2, RMSDB: -20})
	if err != nil { t.Fatal(err) }
	if first.ID != second.ID { t.Fatalf("duplicate changed segment ID: first=%s second=%s", first.ID, second.ID) }
	segments, err := detect.New().ListSegments(ctx, db, asset.ID)
	if err != nil { t.Fatal(err) }
	if len(segments) != 1 { t.Fatalf("segment count=%d", len(segments)) }
}

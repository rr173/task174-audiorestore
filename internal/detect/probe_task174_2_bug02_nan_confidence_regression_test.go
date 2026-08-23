package detect_test

import (
	"context"
	"math"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestNaNFlawConfidenceIsRejected(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "nan", Fingerprint: "abcdef1234567890", DurationMS: 1000, SampleRate: 48000})
	if err != nil { t.Fatal(err) }
	seg, err := svc.IngestSegment(ctx, asset.ID, model.SegmentSummary{StartMS: 0, EndMS: 500, PeakDB: -1, RMSDB: -20})
	if err != nil { t.Fatal(err) }
	_, err = svc.RecordFlaw(ctx, asset.ID, model.FlawInput{SegmentID: seg.ID, Kind: model.FlawPop, StartMS: 100, EndMS: 120, Confidence: math.NaN()})
	if err == nil { t.Fatal("NaN confidence was accepted") }
}

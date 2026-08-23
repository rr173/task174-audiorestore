package store_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestAdjacentProtectionDoesNotOverlap(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "boundary", Fingerprint: "boundary12345678", DurationMS: 1000, SampleRate: 48000})
	if err != nil { t.Fatal(err) }
	if _, err := svc.ProtectRegion(ctx, asset.ID, model.ProtectRegionRequest{StartMS: 100, EndMS: 200, Label: "voice"}, "tester"); err != nil { t.Fatal(err) }
	prot, err := db.OverlappingProtectedRegion(ctx, asset.ID, 0, 100)
	if err != nil { t.Fatal(err) }
	if prot != nil { t.Fatalf("adjacent region reported as overlap: %+v", prot) }
}

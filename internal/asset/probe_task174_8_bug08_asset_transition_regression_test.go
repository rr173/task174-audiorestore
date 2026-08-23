package asset_test

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func TestPendingAssetCannotBeginRepair(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	asset, err := svc.CreateAsset(ctx, model.CreateAssetRequest{Title: "pending", Fingerprint: "pending123456789", DurationMS: 1000, SampleRate: 48000}); if err != nil { t.Fatal(err) }
	if _, err := svc.BeginRepair(ctx, asset.ID); err == nil { t.Fatal("pending asset entered repair") }
}

package store

import (
	"context"

	"task174-audiorestore/internal/model"
)

// Storer 是 store 对业务包暴露的只读/写入接口面。
// 各业务包只依赖自己需要的子集，降低耦合。
type Storer interface {
	// 资产
	CreateAsset(ctx context.Context, a *model.AudioAsset) error
	GetAsset(ctx context.Context, id string) (*model.AudioAsset, error)
	UpdateAssetStatus(ctx context.Context, id string, status model.AssetStatus) error
	MarkAssetDelivered(ctx context.Context, id string) error
	ListAssets(ctx context.Context) ([]*model.AudioAsset, error)

	// 区段
	InsertSegment(ctx context.Context, sg *model.Segment) error
	ListSegments(ctx context.Context, assetID string) ([]*model.Segment, error)
	GetSegment(ctx context.Context, assetID, segID string) (*model.Segment, error)
	MarkSegmentFlawed(ctx context.Context, segID string) error
	MarkSegmentProtected(ctx context.Context, segID string) error
	MarkSegmentProcessed(ctx context.Context, segID string) error
	SetSegmentStatus(ctx context.Context, segID string, status model.SegmentStatus) error

	// 瑕疵
	InsertFlaw(ctx context.Context, f *model.Flaw) error
	ListFlaws(ctx context.Context, assetID string) ([]*model.Flaw, error)
	CountFlawsBySegment(ctx context.Context, assetID string) (map[string]int, error)
	GetSegmentFlaws(ctx context.Context, segID string) ([]*model.Flaw, error)

	// 候选
	InsertCandidate(ctx context.Context, c *model.RepairCandidate) error
	GetCandidate(ctx context.Context, id string) (*model.RepairCandidate, error)
	ListCandidates(ctx context.Context, assetID string) ([]*model.RepairCandidate, error)
	ListCandidatesBySegment(ctx context.Context, segID string) ([]*model.RepairCandidate, error)
	ListApprovedCandidates(ctx context.Context, assetID string) ([]*model.RepairCandidate, error)
	UpdateCandidateStatus(ctx context.Context, id string, status model.CandidateStatus, approvedBy, rejectReason string) error
	SupersedeCandidatesByMask(ctx context.Context, assetID string, startMS, endMS int64, excludeID string) error

	// 保护区
	InsertProtectedRegion(ctx context.Context, p *model.ProtectedRegion) error
	ListProtectedRegions(ctx context.Context, assetID string) ([]*model.ProtectedRegion, error)
	OverlappingProtectedRegion(ctx context.Context, assetID string, startMS, endMS int64) (*model.ProtectedRegion, error)
	ListOverlappingCandidates(ctx context.Context, assetID string, startMS, endMS int64) ([]*model.RepairCandidate, error)

	// 方案
	CreatePlan(ctx context.Context, p *model.RepairPlan) error
	GetPlan(ctx context.Context, id string) (*model.RepairPlan, error)
	UpdatePlanStatus(ctx context.Context, id string, status model.PlanStatus) error
	MarkPlanDelivered(ctx context.Context, id, approvedBy string) error
	MarkPlanSuperseded(ctx context.Context, id, byPlanID string) error
	LatestPlanVersion(ctx context.Context, assetID string) (int, error)
	ListPlans(ctx context.Context, assetID string) ([]*model.RepairPlan, error)

	// 区段锁
	AcquireSegmentLock(ctx context.Context, segID, planID, holder string) error
	ReleaseSegmentLock(ctx context.Context, segID, planID, holder string) error
	ReleasePlanLocks(ctx context.Context, planID string) error
	ListLockedSegments(ctx context.Context, planID string) ([]string, error)
}

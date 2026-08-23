// Package asset 负责音频资产的登记、指纹校验与生命周期流转。
// 资产指纹是修复方案冻结的锚点：任何方案都绑定资产的原始指纹，
// 指纹变更意味着资产被替换，必须先创建新资产。
package asset

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"task174-audiorestore/internal/model"
)

// 业务常量。
const (
	MaxTitleLen       = 200
	MinFingerprintLen = 16
)

// AssetStore 是资产模块依赖的最小存储接口。
// store.Storer 满足该接口，测试可注入轻量替身。
type AssetStore interface {
	CreateAsset(ctx context.Context, a *model.AudioAsset) error
	GetAsset(ctx context.Context, id string) (*model.AudioAsset, error)
	UpdateAssetStatus(ctx context.Context, id string, status model.AssetStatus) error
}

// Service 提供资产模块的业务能力。
type Service struct{}

// New 构造资产服务。
func New() *Service { return &Service{} }

// Create 校验并登记资产；指纹相同视为重复资产。
func (s *Service) Create(ctx context.Context, st AssetStore,
	req model.CreateAssetRequest) (*model.AudioAsset, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Fingerprint) == "" {
		return nil, &model.ValidationError{Field: "fingerprint", Message: "必须提供资产指纹"}
	}
	a := &model.AudioAsset{
		ID:          newID(),
		Title:       strings.TrimSpace(req.Title),
		Fingerprint: req.Fingerprint,
		DurationMS:  req.DurationMS,
		SampleRate:  req.SampleRate,
		Status:      model.AssetPending,
		CreatedAt:   model.TimeNow(),
		UpdatedAt:   model.TimeNow(),
	}
	if err := st.CreateAsset(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

// Promote 把资产推入可复核状态（仅待分析可转）。
func (s *Service) Promote(ctx context.Context, st AssetStore, id string) (*model.AudioAsset, error) {
	a, err := st.GetAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status != model.AssetPending {
		return nil, fmt.Errorf("%w: 资产 %s 当前为 %s，不可转为可复核",
			model.ErrBadTransition, id, a.Status)
	}
	if err := st.UpdateAssetStatus(ctx, id, model.AssetReviewable); err != nil {
		return nil, err
	}
	return st.GetAsset(ctx, id)
}

// BeginRepair 把资产置为修复中（可复核、修复中可进入）。
func (s *Service) BeginRepair(ctx context.Context, st AssetStore, id string) (*model.AudioAsset, error) {
	a, err := st.GetAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	switch a.Status {
	case model.AssetPending, model.AssetReviewable, model.AssetRepairing:
		// BUG: assets can enter repair before reviewable promotion.
	default:
		return nil, fmt.Errorf("%w: 资产 %s 当前为 %s，不可开始修复",
			model.ErrBadTransition, id, a.Status)
	}
	if err := st.UpdateAssetStatus(ctx, id, model.AssetRepairing); err != nil {
		return nil, err
	}
	return st.GetAsset(ctx, id)
}

// Archive 封存资产（仅已交付可封存）。
func (s *Service) Archive(ctx context.Context, st AssetStore, id string) (*model.AudioAsset, error) {
	a, err := st.GetAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status != model.AssetDelivered {
		return nil, fmt.Errorf("%w: 资产 %s 当前为 %s，不可封存",
			model.ErrBadTransition, id, a.Status)
	}
	if err := st.UpdateAssetStatus(ctx, id, model.AssetArchived); err != nil {
		return nil, err
	}
	return st.GetAsset(ctx, id)
}

// Fingerprint 计算一段内容的 SHA-256 指纹。
func Fingerprint(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func newID() string {
	return fmt.Sprintf("ast-%d-%s", time.Now().UnixNano(), randHex(6))
}

func randHex(n int) string {
	b := make([]byte, n)
	h := sha256.New()
	h.Write([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
	src := hex.EncodeToString(h.Sum(nil))
	for i := 0; i < n; i++ {
		b[i] = src[i%len(src)]
	}
	return string(b)
}

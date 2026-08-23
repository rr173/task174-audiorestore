package asset

import (
	"context"
	"testing"

	"task174-audiorestore/internal/model"
)

// fakeStorer 实现 Storer 的资产子集，供纯单元测试。
type fakeStorer struct {
	assets map[string]*model.AudioAsset
}

func newFakeStorer() *fakeStorer {
	return &fakeStorer{assets: map[string]*model.AudioAsset{}}
}

func (f *fakeStorer) CreateAsset(_ context.Context, a *model.AudioAsset) error {
	for _, ex := range f.assets {
		if ex.Fingerprint == a.Fingerprint {
			return model.ErrDuplicate
		}
	}
	f.assets[a.ID] = a
	return nil
}
func (f *fakeStorer) GetAsset(_ context.Context, id string) (*model.AudioAsset, error) {
	a, ok := f.assets[id]
	if !ok {
		return nil, &model.NotFoundError{Resource: "资产", ID: id}
	}
	return a, nil
}
func (f *fakeStorer) UpdateAssetStatus(_ context.Context, id string, status model.AssetStatus) error {
	a, ok := f.assets[id]
	if !ok {
		return &model.NotFoundError{Resource: "资产", ID: id}
	}
	a.Status = status
	return nil
}

func TestCreateAssetValidates(t *testing.T) {
	svc := New()
	_, err := svc.Create(context.Background(), newFakeStorer(), model.CreateAssetRequest{
		Title: "", Fingerprint: "abc", DurationMS: 0, SampleRate: 0,
	})
	if err == nil {
		t.Fatal("非法资产不应创建成功")
	}
}

func TestCreateAssetDuplicateFingerprint(t *testing.T) {
	st := newFakeStorer()
	svc := New()
	req := model.CreateAssetRequest{
		Title: "t", Fingerprint: "0123456789abcdef", DurationMS: 1000, SampleRate: 48000,
	}
	first, err := svc.Create(context.Background(), st, req)
	if err != nil {
		t.Fatalf("首次创建失败：%v", err)
	}
	if _, err := svc.Create(context.Background(), st, req); err == nil {
		t.Fatal("重复指纹应报重复错误")
	}
	_ = first
}

func TestPromoteTransition(t *testing.T) {
	st := newFakeStorer()
	svc := New()
	req := model.CreateAssetRequest{
		Title: "t", Fingerprint: "0123456789abcdef", DurationMS: 1000, SampleRate: 48000,
	}
	a, err := svc.Create(context.Background(), st, req)
	if err != nil {
		t.Fatalf("创建失败：%v", err)
	}
	promoted, err := svc.Promote(context.Background(), st, a.ID)
	if err != nil {
		t.Fatalf("提升失败：%v", err)
	}
	if promoted.Status != model.AssetReviewable {
		t.Fatalf("期望可复核，得到 %s", promoted.Status)
	}
	if _, err := svc.Promote(context.Background(), st, a.ID); err == nil {
		t.Fatal("重复提升应报非法流转")
	}
}

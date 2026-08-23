package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task174-audiorestore/internal/model"
)

const assetCols = "id,title,fingerprint,duration_ms,sample_rate,status,created_at,updated_at,delivered_at"

func scanAsset(row interface{ Scan(...any) error }) (*model.AudioAsset, error) {
	var a model.AudioAsset
	var created, updated string
	var delivered sql.NullString
	if err := row.Scan(&a.ID, &a.Title, &a.Fingerprint, &a.DurationMS, &a.SampleRate,
		&a.Status, &created, &updated, &delivered); err != nil {
		return nil, err
	}
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	if delivered.Valid {
		t := parseTime(delivered.String)
		a.DeliveredAt = &t
	}
	return &a, nil
}

// CreateAsset 登记资产；指纹重复时返回重复错误。
func (s *Store) CreateAsset(ctx context.Context, a *model.AudioAsset) error {
	now := model.TimeNow().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `INSERT INTO assets
		(id,title,fingerprint,duration_ms,sample_rate,status,created_at,updated_at,delivered_at)
		VALUES(?,?,?,?,?,?,?,?,NULL)`,
		a.ID, a.Title, a.Fingerprint, a.DurationMS, a.SampleRate,
		string(a.Status), now, now)
	if isUniqueViolation(err) {
		return fmt.Errorf("%w: 资产指纹 %q 已存在", model.ErrDuplicate, a.Fingerprint)
	}
	return err
}

// GetAsset 按 ID 读取资产；资产缺失返回资源不存在错误，
// 调用方据此映射为 HTTP 404，而非因空指针导致服务崩溃。
func (s *Store) GetAsset(ctx context.Context, id string) (*model.AudioAsset, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+assetCols+` FROM assets WHERE id=?`, id)
	a, err := scanAsset(row)
	if err == sql.ErrNoRows {
		return nil, &model.NotFoundError{Resource: "资产", ID: id}
	}
	return a, err
}

// UpdateAssetStatus 事务化更新资产状态并刷新 updated_at。
func (s *Store) UpdateAssetStatus(ctx context.Context, id string, status model.AssetStatus) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE assets SET status=?, updated_at=? WHERE id=?`,
		string(status), model.TimeNow().UTC().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return &model.NotFoundError{Resource: "资产", ID: id}
	}
	return nil
}

// MarkAssetDelivered 记录交付时间。
func (s *Store) MarkAssetDelivered(ctx context.Context, id string) error {
	now := model.TimeNow().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`UPDATE assets SET status=?, delivered_at=?, updated_at=? WHERE id=?`,
		string(model.AssetDelivered), now, now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return &model.NotFoundError{Resource: "资产", ID: id}
	}
	return nil
}

// ListAssets 列出资产，按创建时间倒序。
func (s *Store) ListAssets(ctx context.Context) ([]*model.AudioAsset, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+assetCols+` FROM assets ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.AudioAsset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "UNIQUE") || contains(msg, "unique constraint")
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

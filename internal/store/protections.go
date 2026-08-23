package store

import (
	"context"
	"database/sql"

	"task174-audiorestore/internal/model"
)

// InsertProtectedRegion 设置人工保护区。
func (s *Store) InsertProtectedRegion(ctx context.Context, p *model.ProtectedRegion) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO protected_regions
		(id,asset_id,start_ms,end_ms,label,created_by,created_at)
		VALUES(?,?,?,?,?,?,?)`,
		p.ID, p.AssetID, p.StartMS, p.EndMS, p.Label, p.CreatedBy,
		model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00"))
	return err
}

// ListProtectedRegions 列出资产的保护区。
func (s *Store) ListProtectedRegions(ctx context.Context, assetID string) ([]*model.ProtectedRegion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,asset_id,start_ms,end_ms,label,created_by,created_at
		FROM protected_regions WHERE asset_id=? ORDER BY start_ms`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.ProtectedRegion{}
	for rows.Next() {
		var p model.ProtectedRegion
		var created string
		if err := rows.Scan(&p.ID, &p.AssetID, &p.StartMS, &p.EndMS,
			&p.Label, &p.CreatedBy, &created); err != nil {
			return nil, err
		}
		p.CreatedAt = parseTime(created)
		out = append(out, &p)
	}
	return out, rows.Err()
}

// OverlappingProtectedRegion 返回与 [start,end) 重叠的首个保护区。
// 半开区间下相邻（首尾相接）不视为重叠：仅当 start_ms<end 且 end_ms>start 才命中，
// 与 constraint.overlap 及 ListOverlappingCandidates 的判定保持一致。
func (s *Store) OverlappingProtectedRegion(ctx context.Context, assetID string,
	startMS, endMS int64) (*model.ProtectedRegion, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,asset_id,start_ms,end_ms,label,created_by,created_at
		FROM protected_regions
		WHERE asset_id=? AND start_ms<? AND end_ms>? LIMIT 1`,
		assetID, endMS, startMS)
	var p model.ProtectedRegion
	var created string
	if err := row.Scan(&p.ID, &p.AssetID, &p.StartMS, &p.EndMS,
		&p.Label, &p.CreatedBy, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	p.CreatedAt = parseTime(created)
	return &p, nil
}

// ListOverlappingCandidates 返回与 [start,end) 重叠的候选。
func (s *Store) ListOverlappingCandidates(ctx context.Context, assetID string,
	startMS, endMS int64) ([]*model.RepairCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+candidateCols+` FROM candidates
		WHERE asset_id=? AND mask_start_ms<? AND mask_end_ms>?`,
		assetID, endMS, startMS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.RepairCandidate{}
	for rows.Next() {
		c, err := scanCandidate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

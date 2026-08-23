package store

import (
	"context"

	"task174-audiorestore/internal/model"
)

const flawCols = "id,asset_id,segment_id,kind,start_ms,end_ms,confidence,detector_version,created_at"

func scanFlaw(row interface{ Scan(...any) error }) (*model.Flaw, error) {
	var f model.Flaw
	var kind, created string
	if err := row.Scan(&f.ID, &f.AssetID, &f.SegmentID, &kind,
		&f.StartMS, &f.EndMS, &f.Confidence, &f.DetectorVer, &created); err != nil {
		return nil, err
	}
	f.Kind = model.FlawKind(kind)
	f.CreatedAt = parseTime(created)
	return &f, nil
}

// InsertFlaw 归档一条瑕疵证据。
func (s *Store) InsertFlaw(ctx context.Context, f *model.Flaw) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO flaws
		(id,asset_id,segment_id,kind,start_ms,end_ms,confidence,detector_version,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`,
		f.ID, f.AssetID, f.SegmentID, string(f.Kind), f.StartMS, f.EndMS,
		f.Confidence, f.DetectorVer, model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00"))
	return err
}

// ListFlaws 列出资产全部瑕疵证据，按时间排序。
func (s *Store) ListFlaws(ctx context.Context, assetID string) ([]*model.Flaw, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+flawCols+` FROM flaws
		WHERE asset_id=? ORDER BY start_ms`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Flaw{}
	for rows.Next() {
		f, err := scanFlaw(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// CountFlawsBySegment 统计每个区段的瑕疵数。
func (s *Store) CountFlawsBySegment(ctx context.Context, assetID string) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT segment_id, COUNT(*) FROM flaws WHERE asset_id=? GROUP BY segment_id`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var segID string
		var n int
		if err := rows.Scan(&segID, &n); err != nil {
			return nil, err
		}
		out[segID] = n
	}
	return out, rows.Err()
}

// GetSegmentFlaws 读取单个区段的瑕疵证据列表。
func (s *Store) GetSegmentFlaws(ctx context.Context, segID string) ([]*model.Flaw, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+flawCols+` FROM flaws
		WHERE segment_id=? ORDER BY start_ms`, segID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Flaw{}
	for rows.Next() {
		f, err := scanFlaw(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

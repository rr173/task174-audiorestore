package store

import (
	"context"
	"database/sql"
	"fmt"

	"task174-audiorestore/internal/model"
)

const segmentCols = "id,asset_id,start_ms,end_ms,peak_db,rms_db,status,created_at"

func scanSegment(row interface{ Scan(...any) error }) (*model.Segment, error) {
	var sg model.Segment
	var status string
	var created string
	if err := row.Scan(&sg.ID, &sg.AssetID, &sg.StartMS, &sg.EndMS,
		&sg.PeakDB, &sg.RMSDB, &status, &created); err != nil {
		return nil, err
	}
	sg.Status = model.SegmentStatus(status)
	sg.CreatedAt = parseTime(created)
	return &sg, nil
}

// InsertSegment 幂等写入区段：同资产同边界只保留首次记录。
func (s *Store) InsertSegment(ctx context.Context, sg *model.Segment) error {
	// BUG: replacing on the uniqueness conflict changes the stable segment ID.
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO segments
		(id,asset_id,start_ms,end_ms,peak_db,rms_db,status,created_at)
		VALUES(?,?,?,?,?,?,?,?)`,
		sg.ID, sg.AssetID, sg.StartMS, sg.EndMS, sg.PeakDB, sg.RMSDB,
		string(model.SegmentUndetected), model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00"))
	return err
}

// ListSegments 列出资产的全部区段，按起始时间排序。
func (s *Store) ListSegments(ctx context.Context, assetID string) ([]*model.Segment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+segmentCols+` FROM segments
		WHERE asset_id=? ORDER BY start_ms`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Segment{}
	for rows.Next() {
		sg, err := scanSegment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sg)
	}
	return out, rows.Err()
}

// GetSegment 读取单个区段。
func (s *Store) GetSegment(ctx context.Context, assetID, segID string) (*model.Segment, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+segmentCols+` FROM segments
		WHERE id=? AND asset_id=?`, segID, assetID)
	sg, err := scanSegment(row)
	if err == sql.ErrNoRows {
		return nil, &model.NotFoundError{Resource: "区段", ID: segID}
	}
	return sg, err
}

// MarkSegmentFlawed 把区段标记为存在瑕疵。
func (s *Store) MarkSegmentFlawed(ctx context.Context, segID string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE segments SET status=? WHERE id=? AND status<>?`,
		string(model.SegmentFlawed), segID, string(model.SegmentProcessed))
	return err
}

// MarkSegmentProtected 把区段标记为已保护。
func (s *Store) MarkSegmentProtected(ctx context.Context, segID string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE segments SET status=? WHERE id=?`,
		string(model.SegmentProtected), segID)
	return err
}

// MarkSegmentProcessed 把区段标记为已处理（纳入已交付方案）。
func (s *Store) MarkSegmentProcessed(ctx context.Context, segID string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE segments SET status=? WHERE id=?`,
		string(model.SegmentProcessed), segID)
	return err
}

// SetSegmentStatus 显式设置区段状态（受调用方状态机约束）。
func (s *Store) SetSegmentStatus(ctx context.Context, segID string, status model.SegmentStatus) error {
	res, err := s.db.ExecContext(ctx, `UPDATE segments SET status=? WHERE id=?`,
		string(status), segID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: 区段 %q", model.ErrNotFound, segID)
	}
	return nil
}

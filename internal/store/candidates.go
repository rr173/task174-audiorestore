package store

import (
	"context"
	"database/sql"
	"fmt"

	"task174-audiorestore/internal/model"
)

const candidateCols = "id,asset_id,segment_id,op,start_ms,end_ms,mask_start_ms,mask_end_ms," +
	"anchor_db,loudness_db,algorithm_version,status,approved_by,reject_reason,created_at,updated_at"

func scanCandidate(row interface{ Scan(...any) error }) (*model.RepairCandidate, error) {
	var c model.RepairCandidate
	var op, status, created, updated string
	var approvedBy, rejectReason sql.NullString
	if err := row.Scan(&c.ID, &c.AssetID, &c.SegmentID, &op,
		&c.StartMS, &c.EndMS, &c.MaskStartMS, &c.MaskEndMS,
		&c.AnchorDB, &c.LoudnessDB, &c.AlgorithmVer, &status,
		&approvedBy, &rejectReason, &created, &updated); err != nil {
		return nil, err
	}
	c.Op = model.RepairOp(op)
	c.Status = model.CandidateStatus(status)
	if approvedBy.Valid {
		c.ApprovedBy = approvedBy.String
	}
	if rejectReason.Valid {
		c.RejectReason = rejectReason.String
	}
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

// InsertCandidate 写入修复候选。
func (s *Store) InsertCandidate(ctx context.Context, c *model.RepairCandidate) error {
	now := model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00")
	_, err := s.db.ExecContext(ctx, `INSERT INTO candidates
		(id,asset_id,segment_id,op,start_ms,end_ms,mask_start_ms,mask_end_ms,
		 anchor_db,loudness_db,algorithm_version,status,approved_by,reject_reason,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,NULL,NULL,?,?)`,
		c.ID, c.AssetID, c.SegmentID, string(c.Op), c.StartMS, c.EndMS,
		c.MaskStartMS, c.MaskEndMS, c.AnchorDB, c.LoudnessDB,
		c.AlgorithmVer, string(c.Status), now, now)
	return err
}

// GetCandidate 读取候选；缺失时返回资源不存在错误，
// 使引用其结果的调用方能区分「不存在」与「读取出错」，
// 避免把空指针当作成功返回而触发下游空指针崩溃。
func (s *Store) GetCandidate(ctx context.Context, id string) (*model.RepairCandidate, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+candidateCols+` FROM candidates WHERE id=?`, id)
	c, err := scanCandidate(row)
	if err == sql.ErrNoRows {
		return nil, &model.NotFoundError{Resource: "修复候选", ID: id}
	}
	return c, err
}

// ListCandidates 列出资产的全部候选。
func (s *Store) ListCandidates(ctx context.Context, assetID string) ([]*model.RepairCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+candidateCols+` FROM candidates
		WHERE asset_id=? ORDER BY start_ms, op`, assetID)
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

// ListCandidatesBySegment 列出区段的候选。
func (s *Store) ListCandidatesBySegment(ctx context.Context, segID string) ([]*model.RepairCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+candidateCols+` FROM candidates
		WHERE segment_id=? ORDER BY created_at`, segID)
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

// ListApprovedCandidates 列出资产的全部已批准候选（供建方案）。
func (s *Store) ListApprovedCandidates(ctx context.Context, assetID string) ([]*model.RepairCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+candidateCols+` FROM candidates
		WHERE asset_id=? AND status=? ORDER BY start_ms`, assetID, string(model.CandidateApproved))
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

// UpdateCandidateStatus 更新候选状态与签核字段。
func (s *Store) UpdateCandidateStatus(ctx context.Context, id string,
	status model.CandidateStatus, approvedBy, rejectReason string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE candidates
		SET status=?, approved_by=?, reject_reason=?, updated_at=?
		WHERE id=?`,
		string(status), nullable(approvedBy), nullable(rejectReason),
		model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: 修复候选 %q", model.ErrNotFound, id)
	}
	return nil
}

// SupersedeCandidatesByMask 把覆盖给定时间范围的候选标记为被替代。
func (s *Store) SupersedeCandidatesByMask(ctx context.Context, assetID string,
	startMS, endMS int64, excludeID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE candidates
		SET status=?, updated_at=?
		WHERE asset_id=? AND mask_start_ms<? AND mask_end_ms>?
		  AND status IN (?,?) AND id<>?`,
		string(model.CandidateSuperseded),
		model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00"),
		assetID, endMS, startMS,
		string(model.CandidatePending), string(model.CandidateUsable), excludeID)
	return err
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task174-audiorestore/internal/model"
)

// AcquireSegmentLock 尝试为区段加锁（原子、去重）。
// 已存在且持有人不同则返回冲突错误；同持有人重复加锁幂等成功。
func (s *Store) AcquireSegmentLock(ctx context.Context, segID, planID, holder string) error {
	var existing string
	err := s.db.QueryRowContext(ctx,
		`SELECT plan_id FROM plan_locks WHERE segment_id=?`, segID).Scan(&existing)
	if err == nil && existing == planID {
		return nil // 同方案重复加锁，幂等
	}
	if err == nil {
		return &model.ConflictError{Detail: fmt.Sprintf("区段 %s 已被方案 %s 锁定", segID, existing)}
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO plan_locks (segment_id,plan_id,holder,acquired_at)
		VALUES(?,?,?,?)`,
		segID, planID, holder, model.TimeNow().UTC().Format(time.RFC3339))
	return err
}

// ReleaseSegmentLock 释放区段锁；持有人不匹配时返回冲突。
func (s *Store) ReleaseSegmentLock(ctx context.Context, segID, planID, holder string) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM plan_locks WHERE segment_id=? AND plan_id=? AND holder=?`,
		segID, planID, holder)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return &model.ConflictError{Detail: fmt.Sprintf("区段 %s 锁释放失败（持有人不匹配）", segID)}
	}
	return nil
}

// ReleasePlanLocks 释放方案持有的全部区段锁。
func (s *Store) ReleasePlanLocks(ctx context.Context, planID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM plan_locks WHERE plan_id=?`, planID)
	return err
}

// ListLockedSegments 列出方案已锁定的区段。
func (s *Store) ListLockedSegments(ctx context.Context, planID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT segment_id FROM plan_locks WHERE plan_id=? ORDER BY segment_id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// WithTx 在事务内执行 fn；fn 返回错误时回滚。
func (s *Store) WithTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

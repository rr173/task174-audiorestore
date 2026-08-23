package store

import (
	"context"
	"database/sql"
	"fmt"

	"task174-audiorestore/internal/model"
)

// CreatePlan 事务化创建方案；同资产同版本冲突时返回版本冲突。
func (s *Store) CreatePlan(ctx context.Context, p *model.RepairPlan) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO plans
		(id,asset_id,version,status,fingerprint,approved_by,created_at,delivered_at,superseded_by)
		VALUES(?,?,?,?,?,?,?,NULL,NULL)`,
		p.ID, p.AssetID, p.Version, string(p.Status), p.Fingerprint, p.ApprovedBy,
		model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00")); err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: 资产 %s 已有版本 %d", model.ErrConflict, p.AssetID, p.Version)
		}
		return err
	}
	for _, op := range p.Operations {
		if _, err := tx.ExecContext(ctx, `INSERT INTO plan_operations
			(plan_id,position,candidate_id,op,start_ms,end_ms,algorithm_version)
			VALUES(?,?,?,?,?,?,?)`,
			p.ID, op.Position, op.CandidateID, string(op.Op),
			op.StartMS, op.EndMS, op.AlgorithmVer); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetPlan 读取方案（含操作序列）。
func (s *Store) GetPlan(ctx context.Context, id string) (*model.RepairPlan, error) {
	var p model.RepairPlan
	var status, created string
	var approvedBy, deliveredAt, supersededBy sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id,asset_id,version,status,fingerprint,approved_by,created_at,delivered_at,superseded_by
		FROM plans WHERE id=?`, id).Scan(&p.ID, &p.AssetID, &p.Version, &status,
		&p.Fingerprint, &approvedBy, &created, &deliveredAt, &supersededBy)
	if err == sql.ErrNoRows {
		return nil, &model.NotFoundError{Resource: "修复方案", ID: id}
	}
	if err != nil {
		return nil, err
	}
	p.Status = model.PlanStatus(status)
	p.CreatedAt = parseTime(created)
	if approvedBy.Valid {
		p.ApprovedBy = approvedBy.String
	}
	if deliveredAt.Valid {
		t := parseTime(deliveredAt.String)
		p.DeliveredAt = &t
	}
	if supersededBy.Valid {
		p.SupersededBy = supersededBy.String
	}
	ops, err := s.planOperations(ctx, id)
	if err != nil {
		return nil, err
	}
	p.Operations = ops
	return &p, nil
}

func (s *Store) planOperations(ctx context.Context, planID string) ([]model.PlanOperation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT position,candidate_id,op,start_ms,end_ms,algorithm_version
		FROM plan_operations WHERE plan_id=? ORDER BY position`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.PlanOperation{}
	for rows.Next() {
		var op model.PlanOperation
		var opKind string
		if err := rows.Scan(&op.Position, &op.CandidateID, &opKind,
			&op.StartMS, &op.EndMS, &op.AlgorithmVer); err != nil {
			return nil, err
		}
		op.Op = model.RepairOp(opKind)
		out = append(out, op)
	}
	return out, rows.Err()
}

// UpdatePlanStatus 更新方案状态。
func (s *Store) UpdatePlanStatus(ctx context.Context, id string, status model.PlanStatus) error {
	res, err := s.db.ExecContext(ctx, `UPDATE plans SET status=? WHERE id=?`,
		string(status), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return &model.NotFoundError{Resource: "修复方案", ID: id}
	}
	return nil
}

// MarkPlanDelivered 方案交付冻结：记录交付时间。
func (s *Store) MarkPlanDelivered(ctx context.Context, id, approvedBy string) error {
	now := model.TimeNow().UTC().Format("2006-01-02T15:04:05Z07:00")
	res, err := s.db.ExecContext(ctx, `UPDATE plans
		SET status=?, approved_by=?, delivered_at=? WHERE id=?`,
		string(model.PlanDelivered), approvedBy, now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return &model.NotFoundError{Resource: "修复方案", ID: id}
	}
	return nil
}

// MarkPlanSuperseded 把旧方案标记为被新方案替代。
func (s *Store) MarkPlanSuperseded(ctx context.Context, id, byPlanID string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE plans
		SET status=?, superseded_by=? WHERE id=? AND status=?`,
		string(model.PlanRevising), byPlanID, id, string(model.PlanDelivered))
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: 方案 %s 不可被替代（非已交付）", model.ErrBadTransition, id)
	}
	return nil
}

// LatestPlanVersion 返回资产的最新方案版本号；无方案返回 0。
func (s *Store) LatestPlanVersion(ctx context.Context, assetID string) (int, error) {
	var v int
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(version),0) FROM plans WHERE asset_id=?`, assetID).Scan(&v)
	return v, err
}

// ListPlans 列出资产的方案（不含操作序列）。
func (s *Store) ListPlans(ctx context.Context, assetID string) ([]*model.RepairPlan, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,asset_id,version,status,fingerprint,approved_by,created_at,delivered_at,superseded_by
		FROM plans WHERE asset_id=? ORDER BY version DESC`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.RepairPlan{}
	for rows.Next() {
		var p model.RepairPlan
		var status, created string
		var approvedBy, deliveredAt, supersededBy sql.NullString
		if err := rows.Scan(&p.ID, &p.AssetID, &p.Version, &status, &p.Fingerprint,
			&approvedBy, &created, &deliveredAt, &supersededBy); err != nil {
			return nil, err
		}
		p.Status = model.PlanStatus(status)
		p.CreatedAt = parseTime(created)
		if approvedBy.Valid {
			p.ApprovedBy = approvedBy.String
		}
		if deliveredAt.Valid {
			t := parseTime(deliveredAt.String)
			p.DeliveredAt = &t
		}
		if supersededBy.Valid {
			p.SupersededBy = supersededBy.String
		}
		out = append(out, &p)
	}
	return out, rows.Err()
}

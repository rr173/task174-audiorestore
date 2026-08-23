package store

import (
	"context"
	"fmt"
	"os"
)

func mkdirAll(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

// migrate 顺序执行建表语句，幂等（IF NOT EXISTS）。
func (s *Store) migrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS assets (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			fingerprint TEXT NOT NULL UNIQUE,
			duration_ms INTEGER NOT NULL,
			sample_rate INTEGER NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			delivered_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS segments (
			id TEXT PRIMARY KEY,
			asset_id TEXT NOT NULL REFERENCES assets(id),
			start_ms INTEGER NOT NULL,
			end_ms INTEGER NOT NULL,
			peak_db REAL NOT NULL,
			rms_db REAL NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE(asset_id, start_ms, end_ms)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_segments_asset ON segments(asset_id, start_ms)`,
		`CREATE TABLE IF NOT EXISTS flaws (
			id TEXT PRIMARY KEY,
			asset_id TEXT NOT NULL,
			segment_id TEXT NOT NULL,
			kind TEXT NOT NULL,
			start_ms INTEGER NOT NULL,
			end_ms INTEGER NOT NULL,
			confidence REAL NOT NULL,
			detector_version TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_flaws_segment ON flaws(segment_id)`,
		`CREATE TABLE IF NOT EXISTS candidates (
			id TEXT PRIMARY KEY,
			asset_id TEXT NOT NULL,
			segment_id TEXT NOT NULL,
			op TEXT NOT NULL,
			start_ms INTEGER NOT NULL,
			end_ms INTEGER NOT NULL,
			mask_start_ms INTEGER NOT NULL,
			mask_end_ms INTEGER NOT NULL,
			anchor_db REAL NOT NULL,
			loudness_db REAL NOT NULL,
			algorithm_version TEXT NOT NULL,
			status TEXT NOT NULL,
			approved_by TEXT,
			reject_reason TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_candidates_segment ON candidates(segment_id)`,
		`CREATE INDEX IF NOT EXISTS idx_candidates_asset ON candidates(asset_id)`,
		`CREATE TABLE IF NOT EXISTS protected_regions (
			id TEXT PRIMARY KEY,
			asset_id TEXT NOT NULL,
			start_ms INTEGER NOT NULL,
			end_ms INTEGER NOT NULL,
			label TEXT NOT NULL,
			created_by TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS plans (
			id TEXT PRIMARY KEY,
			asset_id TEXT NOT NULL,
			version INTEGER NOT NULL,
			status TEXT NOT NULL,
			fingerprint TEXT NOT NULL,
			approved_by TEXT,
			created_at TEXT NOT NULL,
			delivered_at TEXT,
			superseded_by TEXT
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_plans_asset_version ON plans(asset_id, version)`,
		`CREATE TABLE IF NOT EXISTS plan_operations (
			plan_id TEXT NOT NULL REFERENCES plans(id),
			position INTEGER NOT NULL,
			candidate_id TEXT NOT NULL,
			op TEXT NOT NULL,
			start_ms INTEGER NOT NULL,
			end_ms INTEGER NOT NULL,
			algorithm_version TEXT NOT NULL,
			PRIMARY KEY(plan_id, position)
		)`,
		`CREATE TABLE IF NOT EXISTS plan_locks (
			segment_id TEXT PRIMARY KEY,
			plan_id TEXT NOT NULL,
			holder TEXT NOT NULL,
			acquired_at TEXT NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("建表失败: %w\n语句: %s", err, stmt)
		}
	}
	return nil
}

// Package store 提供 SQLite 持久化：建表迁移、幂等写入、
// 事务化状态流转与方案快照读取。驱动使用 modernc.org/sqlite，
// 纯 Go 实现，无 CGO 依赖。
package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Store 封装 SQLite 数据库连接与语句缓存。
type Store struct {
	db *sql.DB
}

// Open 打开（或创建）SQLite 数据库并执行建表迁移。
func Open(path string) (*Store, error) {
	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "." && dir != "" {
			if err := ensureDir(dir); err != nil {
				return nil, fmt.Errorf("创建数据库目录: %w", err)
			}
		}
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("打开数据库: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite 单写者，串行化事务
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 关闭数据库。
func (s *Store) Close() error { return s.db.Close() }

// DB 暴露底层连接，供事务与统计查询使用。
func (s *Store) DB() *sql.DB { return s.db }

func ensureDir(dir string) error {
	return mkdirAll(dir)
}

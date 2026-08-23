// Package store 提供 SQLite 持久化层：建表迁移与各实体的仓储 CRUD。
//
// 使用纯 Go 驱动 modernc.org/sqlite，CGO 无关，离线可构建。
// 所有时间以 RFC3339 字符串存储；JSON 数组以文本列存储。
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB 封装 database/sql 连接与仓储聚合。
type DB struct {
	*sql.DB
}

// Open 打开（不存在则创建）SQLite 数据库并执行迁移。
func Open(path string) (*DB, error) {
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite 单写者模型下，关闭连接池并发可避免 database is locked。
	sqlDB.SetMaxOpenConns(2)
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	db := &DB{DB: sqlDB}
	if err := db.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

// newID 生成 16 字符小写十六进制随机 ID。
func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}
	return hex.EncodeToString(b)
}

// migrate 建表（幂等，使用 IF NOT EXISTS）。
func (db *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS batches (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			site TEXT NOT NULL,
			status TEXT NOT NULL,
			version INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sherds (
			id TEXT PRIMARY KEY,
			batch_id TEXT NOT NULL,
			label TEXT NOT NULL,
			photo_hash TEXT NOT NULL UNIQUE,
			edge_points TEXT NOT NULL DEFAULT '[]',
			edge_length REAL NOT NULL DEFAULT 0,
			glaze_color TEXT NOT NULL DEFAULT '',
			glaze_thickness REAL NOT NULL DEFAULT 0,
			glaze_texture TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			group_id TEXT,
			version INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sherd_break_marks (
			sherd_id TEXT NOT NULL,
			kind TEXT NOT NULL,
			position REAL NOT NULL,
			width REAL NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sherds_batch ON sherds(batch_id)`,
		`CREATE INDEX IF NOT EXISTS idx_break_marks_sherd ON sherd_break_marks(sherd_id)`,
		`CREATE TABLE IF NOT EXISTS candidate_edges (
			id TEXT PRIMARY KEY,
			batch_id TEXT NOT NULL,
			sherd_a TEXT NOT NULL,
			sherd_b TEXT NOT NULL,
			edge_compat REAL NOT NULL,
			glaze_continuity REAL NOT NULL,
			break_match REAL NOT NULL,
			score REAL NOT NULL,
			computed_at TEXT NOT NULL,
			UNIQUE(batch_id, sherd_a, sherd_b)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_edges_batch ON candidate_edges(batch_id)`,
		`CREATE TABLE IF NOT EXISTS hypotheses (
			id TEXT PRIMARY KEY,
			batch_id TEXT NOT NULL,
			name TEXT NOT NULL,
			status TEXT NOT NULL,
			version INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_hypotheses_batch ON hypotheses(batch_id)`,
		`CREATE TABLE IF NOT EXISTS hypothesis_members (
			hypothesis_id TEXT NOT NULL,
			sherd_id TEXT NOT NULL,
			ord INTEGER NOT NULL,
			PRIMARY KEY(hypothesis_id, sherd_id)
		)`,
		`CREATE TABLE IF NOT EXISTS evidence (
			id TEXT PRIMARY KEY,
			hypothesis_id TEXT NOT NULL,
			kind TEXT NOT NULL,
			description TEXT NOT NULL,
			supports INTEGER NOT NULL,
			sherd_refs TEXT NOT NULL DEFAULT '[]',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_evidence_hyp ON evidence(hypothesis_id)`,
		`CREATE TABLE IF NOT EXISTS conflicts (
			id TEXT PRIMARY KEY,
			batch_id TEXT NOT NULL,
			hypothesis_a TEXT NOT NULL,
			hypothesis_b TEXT NOT NULL,
			kind TEXT NOT NULL,
			resolved INTEGER NOT NULL DEFAULT 0,
			resolution TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_conflicts_batch ON conflicts(batch_id)`,
		`CREATE TABLE IF NOT EXISTS research_versions (
			id TEXT PRIMARY KEY,
			batch_id TEXT NOT NULL,
			status TEXT NOT NULL,
			version_no INTEGER NOT NULL,
			snapshot TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(batch_id, version_no)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_versions_batch ON research_versions(batch_id)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("exec migration: %w", err)
		}
	}
	return nil
}
